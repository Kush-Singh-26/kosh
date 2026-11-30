package content

import (
	"context"
	"html/template"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Kush-Singh-26/kosh/builder/async"
	fspkg "github.com/Kush-Singh-26/kosh/builder/fs"
	"github.com/Kush-Singh-26/kosh/builder/models"
	"github.com/Kush-Singh-26/kosh/builder/models/searchpkg"
	"github.com/Kush-Singh-26/kosh/builder/navigation"
	"github.com/Kush-Singh-26/kosh/builder/scheduler"
	"github.com/Kush-Singh-26/kosh/builder/ui"
	"github.com/Kush-Singh-26/kosh/builder/utils/timeutil"
)

const (
	navReadyBuffer       = 1
	renderChanMultiplier = 2
	indexedItemsCap      = 50
	collectedFilesBuffer = 1024
)

// Process processes a set of files with a buffered channel.
func (service *contentService) Process(opts ProcessOptions) (*Result, error) {
	fileChan := make(chan models.ScannedResource, len(opts.Files))
	for _, file := range opts.Files {
		fileChan <- file
	}
	close(fileChan)
	opts.FileChan = fileChan
	return service.ProcessStreaming(opts)
}

func (service *contentService) startCardPool(ctx context.Context, numWorkers int) *async.WorkerPool[socialCardTask] {
	pool := async.NewWorkerPool(ctx, numWorkers, func(task socialCardTask) error {
		service.generateSocialCard(task)
		return nil
	}).WithScheduler(service.ctx.Scheduler, scheduler.TaskSocialCard)
	pool.Start()
	return pool
}

func (service *contentService) startSearchPool(ctx context.Context, numWorkers int) *async.WorkerPool[searchTask] {
	pool := async.NewWorkerPool(ctx, numWorkers, func(task searchTask) error {
		docFreqs, docLen, stemMap, posIndex := tokenizeSearchData(task.record, task.plainText)

		task.indexed.WordFreqs = docFreqs
		task.indexed.DocLen = docLen
		task.indexed.StemMap = stemMap
		task.indexed.PositionalIndex = posIndex

		if task.cached != nil {
			task.cached.WordFreqs = docFreqs
			task.cached.DocLen = docLen
			task.cached.StemMap = stemMap
			task.cached.PositionalIndex = posIndex
		}

		if task.SearchIngestor != nil {
			task.SearchIngestor.Add(*task.indexed)
		}
		return nil
	}).WithScheduler(service.ctx.Scheduler, scheduler.TaskSearch)
	pool.Start()
	return pool
}

func startNavCollector(ctx context.Context, logger *slog.Logger, prepare func([]models.ScannedResource) navInfo) (chan models.ScannedResource, chan navInfo, *sync.WaitGroup) {
	collectedFilesChan := make(chan models.ScannedResource, collectedFilesBuffer)
	navReady := make(chan navInfo, navReadyBuffer)
	var allFiles []models.ScannedResource
	var collectWg sync.WaitGroup

	collectWg.Add(1)
	async.FireAndForgetWithCleanup(async.FireAndForgetCleanupOptions{
		Ctx:       ctx,
		Logger:    logger,
		Operation: "collect scan results",
		Fn: func() error {
			for file := range collectedFilesChan {
				allFiles = append(allFiles, file)
			}
			navReady <- prepare(allFiles)
			return nil
		},
		Cleanup: collectWg.Done,
	})

	return collectedFilesChan, navReady, &collectWg
}

type renderTaskCollector struct {
	renderChan      chan renderTask
	renderTasks     []renderTask
	renderTasksMu   sync.Mutex
	renderTasksDone chan struct{}
}

func startRenderTaskCollector(ctx context.Context, logger *slog.Logger, numWorkers int) *renderTaskCollector {
	collector := &renderTaskCollector{
		renderChan:      make(chan renderTask, numWorkers*renderChanMultiplier),
		renderTasksDone: make(chan struct{}),
	}
	async.FireAndForgetWithCleanup(async.FireAndForgetCleanupOptions{
		Ctx:       ctx,
		Logger:    logger,
		Operation: "collect render tasks",
		Fn: func() error {
			for renTask := range collector.renderChan {
				collector.renderTasksMu.Lock()
				collector.renderTasks = append(collector.renderTasks, renTask)
				collector.renderTasksMu.Unlock()
			}
			return nil
		},
		Cleanup: func() { close(collector.renderTasksDone) },
	})
	return collector
}

func waitForRenderTasks(collector *renderTaskCollector) []renderTask {
	<-collector.renderTasksDone
	collector.renderTasksMu.Lock()
	defer collector.renderTasksMu.Unlock()
	return append([]renderTask(nil), collector.renderTasks...)
}

func finalizePostProcessing(processCtx *contentProcessContext) {
	timeutil.SortItems(processCtx.allItems)
	timeutil.SortItems(processCtx.pinnedItems)
	for _, termMap := range processCtx.taxonomyMap {
		for _, posts := range termMap {
			timeutil.SortItems(posts)
		}
	}
}

func (service *contentService) newcontentProcessContext(totalFiles int) *contentProcessContext {
	return &contentProcessContext{
		allItems:         make([]models.ContentMetadata, 0, totalFiles),
		pinnedItems:      make([]models.ContentMetadata, 0, totalFiles/4),
		taxonomyMap:      make(map[string]map[string][]models.ContentMetadata),
		newSearchRecords: make(map[string]*models.SearchRecord),
		newDependencies:  make(map[string]*models.Dependencies),
		indexedItems:     make([]searchpkg.IndexedContent, 0, totalFiles),
		newItemsMeta:     make([]*models.ContentMeta, 0, totalFiles),
	}
}

func (service *contentService) setupStreamingContext(ctx context.Context, numWorkers int) (*async.WorkerPool[socialCardTask], *async.WorkerPool[searchTask]) {
	cardPool := service.startCardPool(ctx, numWorkers)
	searchPool := service.startSearchPool(ctx, numWorkers)
	return cardPool, searchPool
}

func (service *contentService) getLogger() *slog.Logger {
	if service.logger != nil {
		return service.logger
	}
	return slog.Default()
}

// ProcessStreaming processes posts using streaming parse and render phases.
func (service *contentService) ProcessStreaming(opts ProcessOptions) (*Result, error) {
	ctx := opts.Ctx
	numWorkers := models.GetDefaultWorkerCount()

	cardPool, searchPool := service.setupStreamingContext(ctx, numWorkers)
	denseIDCounter := &atomic.Uint32{}
	defer func() {
		if err := cardPool.Stop(); err != nil {
			service.logger.Error("Failed to stop card pool", "error", err)
		}
	}()
	defer func() {
		if err := searchPool.Stop(); err != nil {
			service.logger.Error("Failed to stop search pool", "error", err)
		}
	}()

	processCtx := service.newcontentProcessContext(len(opts.Files))
	logger := service.getLogger()

	// Cached page HTML embeds D2 placeholder hashes derived from the D2
	// config signature. If the config changed since the cache was written,
	// every page must re-parse; otherwise warm builds would hydrate stale
	// diagram SVGs. Computed once per build; persisted in finalizeBuild.
	currentD2Sig := service.cfg.D2.ConfigSignature()
	d2SigMismatch := true
	if service.cache != nil {
		if stored, err := service.cache.GetD2Sig(); err == nil && stored == currentD2Sig {
			d2SigMismatch = false
		}
	}
	if d2SigMismatch {
		service.pendingD2Sig = currentD2Sig
	} else {
		service.pendingD2Sig = ""
	}

	collectedFilesChan, navReady, collectWg := startNavCollector(ctx, logger, service.prepareNavigationInfo)
	renderCollector := startRenderTaskCollector(ctx, logger, numWorkers)

	workerCtx := WorkerContext{
		Ctx: ctx, ProcessContext: processCtx, CardPool: cardPool, SearchPool: searchPool,
		SearchIngestor:     opts.SearchIngestor,
		RenderChan:         renderCollector.renderChan,
		ShouldForce:        opts.ShouldForce,
		ForceSocialRebuild: opts.ForceSocialRebuild,
		ForceRerender:      opts.ForceRerender,
		D2SigMismatch:      d2SigMismatch,
		DenseIDCounter:     denseIDCounter,
	}

	err := service.runStreamingParsePhase(numWorkers, opts.FileChan, collectedFilesChan, workerCtx)
	close(collectedFilesChan)
	collectWg.Wait()

	close(renderCollector.renderChan)
	renderTasks := waitForRenderTasks(renderCollector)

	renderedMath, renderedD2, renderedMermaid := service.renderSSRGlobal(ctx, renderTasks)
	var nav navInfo
	select {
	case nav = <-navReady:
	case <-ctx.Done():
		// The nav collector skips its send when ctx is already canceled,
		// so waiting on navReady alone deadlocks a failed build.
		return nil, ctx.Err()
	}
	service.runStreamingRenderPhase(ctx, numWorkers, nav, renderTasks, renderedMath, renderedD2, renderedMermaid)

	if err != nil {
		return nil, err
	}

	service.finalizeBuild(processCtx)
	finalizePostProcessing(processCtx)

	service.rerenderHomePage(processCtx.allItems, processCtx.pinnedItems)

	var showcasePD models.PageData
	PopulateShowcaseHTML(&showcasePD, renderedMath, renderedD2, renderedMermaid)

	return &Result{
		allItems: processCtx.allItems, PinnedItems: processCtx.pinnedItems, TaxonomyMap: processCtx.taxonomyMap,
		indexedItems: processCtx.indexedItems, anyItemChanged: processCtx.anyItemChanged.Load(), Has404: false,
		ShowcaseMath: showcasePD.ShowcaseMath, ShowcaseD2: showcasePD.ShowcaseD2, ShowcaseMermaid: showcasePD.ShowcaseMermaid,
	}, nil
}

// GetMetadataContext retrieves the full site metadata context from the post cache.
func (service *contentService) GetMetadataContext(_ context.Context) (*Context, error) {
	if service.cache == nil {
		return &Context{}, nil
	}

	metas, err := service.loadAllCachedMetas()
	if err != nil {
		return nil, err
	}

	allItems, pinnedItems, taxonomyMap := service.aggregateMetadata(metas)

	timeutil.SortItems(allItems)
	timeutil.SortItems(pinnedItems)
	for _, termMap := range taxonomyMap {
		for _, posts := range termMap {
			timeutil.SortItems(posts)
		}
	}

	return &Context{
		AllItems:    allItems,
		PinnedItems: pinnedItems,
		TaxonomyMap: taxonomyMap,
	}, nil
}

func (service *contentService) loadAllCachedMetas() ([]*models.ContentMeta, error) {
	ids, err := service.cache.ListAllItems()
	if err != nil {
		return nil, err
	}
	metaMap, err := service.cache.GetItemsByIDs(ids)
	if err != nil {
		return nil, err
	}
	metas := make([]*models.ContentMeta, 0, len(metaMap))
	for _, m := range metaMap {
		metas = append(metas, m)
	}
	return metas, nil
}

func (service *contentService) aggregateMetadata(metas []*models.ContentMeta) ([]models.ContentMetadata, []models.ContentMetadata, map[string]map[string][]models.ContentMetadata) {
	allItems := make([]models.ContentMetadata, 0, len(metas))
	pinnedItems := make([]models.ContentMetadata, 0)
	taxonomyMap := make(map[string]map[string][]models.ContentMetadata)

	for _, meta := range metas {
		if (meta.IsDraft && !service.cfg.ShouldIncludeDrafts) || meta.IsHidden {
			continue
		}
		if strings.HasSuffix(meta.Path, "_index.md") {
			continue
		}
		item := models.ContentMetadata{
			Path:  meta.Path,
			Title: meta.Title, Link: meta.Link, Description: meta.Description,
			IsPinned: meta.IsPinned, Weight: meta.Weight,
			ReadingTime: meta.ReadingTime, DateObj: meta.Date,
			IsDraft:    meta.IsDraft,
			Taxonomies: meta.Taxonomies,
			Section:    meta.Section,
		}

		allItems = append(allItems, item)
		if item.IsPinned {
			pinnedItems = append(pinnedItems, item)
		}

		for taxKey, terms := range item.Taxonomies {
			if taxonomyMap[taxKey] == nil {
				taxonomyMap[taxKey] = make(map[string][]models.ContentMetadata)
			}
			for _, term := range terms {
				normTerm := strings.ToLower(strings.TrimSpace(term))
				taxonomyMap[taxKey][normTerm] = append(taxonomyMap[taxKey][normTerm], item)
			}
		}
	}
	return allItems, pinnedItems, taxonomyMap
}

func (service *contentService) runStreamingParsePhase(numWorkers int, fileChan <-chan models.ScannedResource, collector chan<- models.ScannedResource, workerCtx WorkerContext) error {
	service.logger.Info("Processing posts (streaming mode)")
	timer := timeutil.StartPhase("Process posts (stream)")
	defer timer.Stop()

	locals := make([]*workerLocalState, numWorkers)
	expectedPerWorker := (len(fileChan) / numWorkers) + 1
	for i := range locals {
		locals[i] = &workerLocalState{
			allItems:         make([]models.ContentMetadata, 0, expectedPerWorker),
			pinnedItems:      make([]models.ContentMetadata, 0, expectedPerWorker/4),
			indexedItems:     make([]searchpkg.IndexedContent, 0, expectedPerWorker),
			searchTasks:      make([]deferredSearchTask, 0, expectedPerWorker),
			newItemsMeta:     make([]*models.ContentMeta, 0, expectedPerWorker),
			newSearchRecords: make(map[string]*models.SearchRecord),
			newDependencies:  make(map[string]*models.Dependencies),
		}
	}
	var workerIdx atomic.Int32

	parsePool := async.NewWorkerPool(workerCtx.Ctx, numWorkers, func(file models.ScannedResource) error {
		idx := int(workerIdx.Add(1)-1) % numWorkers
		locals[idx].mu.Lock()
		defer locals[idx].mu.Unlock()
		service.parseWorkerTaskLocal(file, workerCtx, locals[idx])
		return nil
	}).WithScheduler(service.ctx.Scheduler, scheduler.TaskMarkdown)

	parsePool.Start()
	for file := range fileChan {
		if collector != nil {
			collector <- file
		}
		parsePool.Submit(file)
	}
	err := parsePool.Stop()

	service.mergeWorkerStates(locals, workerCtx)

	return err
}

func (service *contentService) setupNavPages(nav navInfo, link string) (prev, next *models.NavPage) {
	if position, ok := nav.postPos[link]; ok {
		allItems := nav.allItems
		if position > 0 {
			prev = &models.NavPage{Title: allItems[position-1].Title, Link: allItems[position-1].Link}
		}
		if position < len(allItems)-1 {
			next = &models.NavPage{Title: allItems[position+1].Title, Link: allItems[position+1].Link}
		}
	}
	return
}

func (service *contentService) getPageLayout(renderTaskInstance renderTask) string {
	layoutVal := strings.ToLower(renderTaskInstance.file.Layout)
	if layoutVal == "" {
		if l, ok := renderTaskInstance.parseResult.Metadata["layout"].(string); ok {
			layoutVal = strings.ToLower(l)
		}
	}
	if layoutVal == "" && strings.HasSuffix(renderTaskInstance.file.RelPath, "_index.md") {
		layoutVal = "index"
	}
	return layoutVal
}

func (service *contentService) runStreamingRenderPhase(ctx context.Context, numWorkers int, nav navInfo, tasks []renderTask, renderedMath map[string]string, renderedD2 map[string]models.SSRThemePair, renderedMermaid map[string]string) {
	processed := atomic.Int32{}
	totalFiles := len(tasks)

	renderPool := async.NewWorkerPool(ctx, numWorkers, func(renderTaskInstance renderTask) error {
		return service.renderSingleTask(renderTaskInstance, renderedMath, renderedD2, renderedMermaid, nav, &processed, totalFiles)
	}).WithScheduler(service.ctx.Scheduler, scheduler.TaskMarkdown)

	renderPool.Start()
	for _, renderTaskInstance := range tasks {
		renderPool.Submit(renderTaskInstance)
	}
	if err := renderPool.Stop(); err != nil {
		service.logger.Error("Failed to stop render pool", "error", err)
	}
}

func (service *contentService) renderSingleTask(renderTaskInstance renderTask, renderedMath map[string]string, renderedD2 map[string]models.SSRThemePair, renderedMermaid map[string]string, nav navInfo, processed *atomic.Int32, totalFiles int) error {
	item := renderTaskInstance.parseResult.Item
	htmlContent := renderTaskInstance.htmlContent
	relPrefix := fspkg.GetRelativePrefix(renderTaskInstance.htmlRelativePath)
	htmlContent = rewriteStaticAssetPaths(htmlContent, relPrefix)

	layoutVal := service.getPageLayout(renderTaskInstance)
	pageContext := models.ContextSection
	if layoutVal == "home" {
		pageContext = models.ContextHome
	}
	if layoutVal == "index" {
		if renderTaskInstance.parseResult.Metadata == nil {
			renderTaskInstance.parseResult.Metadata = make(map[string]any)
		}
		if _, ok := renderTaskInstance.parseResult.Metadata["layout"]; !ok {
			if _, ok := renderTaskInstance.parseResult.Metadata["Layout"]; !ok {
				renderTaskInstance.parseResult.Metadata["layout"] = "index"
			}
		}
	}

	seoTitle, _, _, socialHash := service.resolveSocialCardData(renderTaskInstance.parseResult)

	_, _, cardImageURL := navigation.CardPaths(service.cfg.BaseURL, service.cfg.OutputDir, renderTaskInstance.htmlRelativePath, socialHash)
	prev, next := service.setupNavPages(nav, renderTaskInstance.file.Link)
	sectionIndexURL := navigation.ResolveSectionIndex(renderTaskInstance.htmlRelativePath)

	tabTitle := seoTitle + " | " + service.cfg.Title
	if pageContext == models.ContextHome {
		tabTitle = service.cfg.Title
	}

	pageData := models.PageData{
		Title: item.Title, Description: item.Description, Content: template.HTML(htmlContent),
		Meta: renderTaskInstance.parseResult.Metadata, BaseURL: service.cfg.BaseURL, BuildVersion: service.cfg.BuildVersion,
		TabTitle: tabTitle, Permalink: renderTaskInstance.file.Link, Image: cardImageURL,
		SocialHash: socialHash,
		TOC:        renderTaskInstance.parseResult.TOC, Config: service.cfg, ReadingTime: item.ReadingTime,
		Taxonomies: nav.taxonomies, ItemTaxonomies: item.Taxonomies,
		PrevPage: prev, NextPage: next, RelativePrefix: relPrefix,
		HasImages: renderTaskInstance.parseResult.HasImages, Context: pageContext,
		ContentPrefix:   service.cfg.ContentPrefix,
		SectionIndexURL: sectionIndexURL,
		SiteData:        service.cfg.SiteData,
		JSONLD:          service.generateJSONLD(item, cardImageURL),
		Section:         item.Section,
		DateObj:         item.DateObj,
		RelPath:         item.Path,
		IsCleanBuild:    service.ctx.IsCleanBuild,
		HasMath:         len(renderedMath) > 0,
		HasD2:           len(renderedD2) > 0,
		HasMermaid:      len(renderedMermaid) > 0,
		SSRMath:         renderedMath,
		SSRD2:           renderedD2,
		SSRMermaid:      renderedMermaid,
		NavigationTree:  nav.navigationTree,
	}
	PopulateShowcaseHTML(&pageData, renderedMath, renderedD2, renderedMermaid)
	if err := service.renderer.RenderPage(renderTaskInstance.destinationPath, pageData); err != nil {
		return err
	}

	if service.cfg.Features.UseRawMarkdown {
		service.handleRawMarkdown(renderTaskInstance.destinationPath, renderTaskInstance.source)
	}

	if service.reporter != nil {
		curr := int(processed.Add(1))
		service.reporter.UpdateProgress(ui.PhasePosts, curr, totalFiles, renderTaskInstance.relativePath)
	}
	return nil
}
