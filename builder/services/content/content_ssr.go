package content

import (
	"context"
	"html/template"
	"runtime"
	"strings"
	"sync"

	"github.com/Kush-Singh-26/kosh/builder/models"
	mdParser "github.com/Kush-Singh-26/kosh/builder/parser"
	"github.com/Kush-Singh-26/kosh/builder/renderer/native"
)

const (
	showcaseLaTeX = `\text{Attention}(Q, K, V) = \text{softmax}\!\left(\frac{QK^\top}{\sqrt{d_k}}\right)V`

	showcaseD2Code = `direction: right

content -> parser: ".md files"
parser -> renderer: AST
renderer -> workers: page tasks
workers -> output: HTML + assets
`

	showcaseMermaidCode = `flowchart LR
  source[Markdown] --> build[Build]
  build --> svg[Inline SVG]
  svg --> page[Static HTML]
`
)

// PopulateShowcaseHTML sets the ShowcaseMath, ShowcaseD2, and ShowcaseMermaid
// fields on PageData from the rendered SSR maps, falling back to placeholders
// for late-pass replacement.
func PopulateShowcaseHTML(data *models.PageData, renderedMath map[string]string, renderedD2 map[string]models.SSRThemePair, renderedMermaid map[string]string) {
	mathHash := native.HashContent("mathml-block", showcaseLaTeX)
	d2Hash := native.HashContent("d2", showcaseD2Code)
	mermaidHash := native.HashContent("mermaid", showcaseMermaidCode)

	if renderedMath != nil {
		if html, ok := renderedMath[mathHash]; ok && html != "" {
			data.ShowcaseMath = template.HTML(html)
		}
	}
	if data.ShowcaseMath == "" {
		data.ShowcaseMath = template.HTML("<!--KOSH_MATH:" + mathHash + "-->")
	}

	if renderedD2 != nil {
		if pair, ok := renderedD2[d2Hash]; ok && pair.Light != "" {
			data.ShowcaseD2 = template.HTML(mdParser.D2FigureHTML(pair))
		}
	}
	if data.ShowcaseD2 == "" {
		data.ShowcaseD2 = template.HTML("<!--KOSH_D2:" + d2Hash + "-->")
	}

	if renderedMermaid != nil {
		if svg, ok := renderedMermaid[mermaidHash]; ok && svg != "" {
			data.ShowcaseMermaid = template.HTML(mdParser.MermaidFigureHTML(svg))
		}
	}
	if data.ShowcaseMermaid == "" {
		data.ShowcaseMermaid = template.HTML("<!--KOSH_MERMAID:" + mermaidHash + "-->")
	}
}

func (service *contentService) processCachedMath(html string, expressions []models.MathExpression) (string, bool) {
	if service.diagramAdapter == nil || len(expressions) == 0 {
		return html, true
	}

	renderedMath := make(map[string]string)
	missingCount := 0
	for _, expr := range expressions {
		key := "math:" + expr.Hash
		if val, ok := service.diagramAdapter.Get(key); ok {
			if renderedStr, ok := val.(string); ok {
				renderedMath[expr.Hash] = renderedStr
			}
		} else {
			missingCount++
		}
	}

	if missingCount > 0 {
		return html, false
	}

	if len(renderedMath) > 0 {
		return mdParser.ReplaceMathExpressions(html, expressions, renderedMath), true
	}
	return html, true
}

func (service *contentService) processCachedD2(html string, expressions []models.D2Expression) (string, bool) {
	if service.diagramAdapter == nil || len(expressions) == 0 {
		return html, true
	}

	renderedD2 := make(map[string]models.SSRThemePair)
	missingCount := 0
	for _, expr := range expressions {
		key := "d2:" + expr.Hash
		if val, ok := service.diagramAdapter.Get(key); ok {
			if pair, ok := val.(models.SSRThemePair); ok {
				renderedD2[expr.Hash] = pair
			}
		} else {
			missingCount++
		}
	}

	if missingCount > 0 {
		return html, false
	}

	if len(renderedD2) > 0 {
		return mdParser.ReplaceD2Expressions(html, expressions, renderedD2), true
	}
	return html, true
}

func (service *contentService) renderSSRGlobal(ctx context.Context, tasks []renderTask) (map[string]string, map[string]models.SSRThemePair, map[string]string) {
	if len(tasks) == 0 {
		return nil, nil, nil
	}

	allMath, allD2, allMermaid := collectExpressions(tasks)

	// Inject showcase examples so the docs landing page gets real SSR output.
	injectShowcaseExamples(allMath, allD2, allMermaid)

	if len(allMath) == 0 && len(allD2) == 0 && len(allMermaid) == 0 {
		return nil, nil, nil
	}

	var (
		renderedMath    map[string]string
		renderedD2      map[string]models.SSRThemePair
		renderedMermaid map[string]string
		mathErr         error
		d2Err           error
		mermaidErr      error
	)

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		renderedMath, mathErr = service.renderMathWithCache(ctx, allMath)
		if mathErr != nil {
			service.logger.Warn("Global Math render failed", "error", mathErr)
		}
	}()

	go func() {
		defer wg.Done()
		renderedD2, d2Err = service.renderD2WithCache(ctx, allD2)
		if d2Err != nil {
			service.logger.Warn("Global D2 render failed", "error", d2Err)
		}
	}()

	go func() {
		defer wg.Done()
		renderedMermaid, mermaidErr = service.renderMermaidWithCache(ctx, allMermaid)
		if mermaidErr != nil {
			service.logger.Warn("Global Mermaid render failed", "error", mermaidErr)
		}
	}()

	wg.Wait()

	if len(renderedMath) == 0 && len(renderedD2) == 0 && len(renderedMermaid) == 0 {
		return nil, nil, nil
	}

	service.replaceExpressionsInTasks(tasks, renderedMath, renderedD2, renderedMermaid)
	return renderedMath, renderedD2, renderedMermaid
}

// collectExpressions gathers all Math, D2, and Mermaid expressions from tasks.
func collectExpressions(tasks []renderTask) (math map[string]models.MathExpression, d2 map[string]models.D2Expression, mermaid map[string]models.MermaidExpression) {
	math = make(map[string]models.MathExpression)
	d2 = make(map[string]models.D2Expression)
	mermaid = make(map[string]models.MermaidExpression)

	for _, task := range tasks {
		hasMath := mdParser.HasMathPlaceholders(task.htmlContent)
		hasD2 := mdParser.HasD2Placeholders(task.htmlContent)
		hasMermaid := mdParser.HasMermaidPlaceholders(task.htmlContent)

		if !hasMath || !hasD2 || !hasMermaid {
			for _, entry := range task.parseResult.TOC {
				if !hasMath && mdParser.HasMathPlaceholders(entry.Text) {
					hasMath = true
				}
				if !hasD2 && mdParser.HasD2Placeholders(entry.Text) {
					hasD2 = true
				}
				if !hasMermaid && mdParser.HasMermaidPlaceholders(entry.Text) {
					hasMermaid = true
				}
				if hasMath && hasD2 && hasMermaid {
					break
				}
			}
		}

		if len(task.parseResult.MathExpressions) > 0 && hasMath {
			for _, expr := range task.parseResult.MathExpressions {
				math[expr.Hash] = expr
			}
		}
		if len(task.parseResult.D2Expressions) > 0 && hasD2 {
			for _, expr := range task.parseResult.D2Expressions {
				d2[expr.Hash] = expr
			}
		}
		if len(task.parseResult.MermaidExpressions) > 0 && hasMermaid {
			for _, expr := range task.parseResult.MermaidExpressions {
				mermaid[expr.Hash] = expr
			}
		}
	}

	return math, d2, mermaid
}

// renderMathWithCache renders Math expressions with caching.
func (service *contentService) renderMathWithCache(ctx context.Context, allMath map[string]models.MathExpression) (map[string]string, error) {
	if len(allMath) == 0 {
		return nil, nil
	}

	mathList := make([]models.MathExpression, 0, len(allMath))
	for _, expr := range allMath {
		mathList = append(mathList, expr)
	}

	cachedMath := make(map[string]string)
	if service.diagramAdapter != nil {
		for _, expr := range mathList {
			key := "math:" + expr.Hash
			if val, ok := service.diagramAdapter.GetLocal(key); ok {
				if renderedStr, ok := val.(string); ok {
					cachedMath[expr.Hash] = renderedStr
				}
			}
		}
	}

	renderedMath, err := service.nativeRenderer.RenderAllMath(ctx, mathList, cachedMath)
	if err != nil {
		return nil, err
	}

	if service.diagramAdapter != nil && len(renderedMath) > 0 {
		newMath := make(map[string]any)
		for hash, content := range renderedMath {
			if _, ok := cachedMath[hash]; !ok {
				newMath["math:"+hash] = content
			}
		}
		if len(newMath) > 0 {
			service.diagramAdapter.Merge(newMath)
		}
	}

	return renderedMath, nil
}

// renderD2WithCache renders D2 expressions with caching.
func (service *contentService) renderD2WithCache(ctx context.Context, allD2 map[string]models.D2Expression) (map[string]models.SSRThemePair, error) {
	if len(allD2) == 0 {
		return nil, nil
	}

	d2List := make([]models.D2Expression, 0, len(allD2))
	for _, expr := range allD2 {
		d2List = append(d2List, expr)
	}

	cachedD2 := make(map[string]models.SSRThemePair)
	if service.diagramAdapter != nil {
		for _, expr := range d2List {
			key := "d2:" + expr.Hash
			if val, ok := service.diagramAdapter.GetLocal(key); ok {
				if pair, ok := val.(models.SSRThemePair); ok {
					cachedD2[expr.Hash] = pair
				}
			}
		}
	}

	renderedD2, err := service.nativeRenderer.RenderAllD2(ctx, d2List, cachedD2)
	if err != nil {
		return nil, err
	}

	if service.diagramAdapter != nil && len(renderedD2) > 0 {
		newD2 := make(map[string]any)
		for hash, pair := range renderedD2 {
			if _, ok := cachedD2[hash]; !ok {
				newD2["d2:"+hash] = pair
			}
		}
		if len(newD2) > 0 {
			service.diagramAdapter.Merge(newD2)
		}
	}

	return renderedD2, nil
}

// renderMermaidWithCache renders Mermaid expressions with caching.
func (service *contentService) renderMermaidWithCache(ctx context.Context, allMermaid map[string]models.MermaidExpression) (map[string]string, error) {
	if len(allMermaid) == 0 {
		return nil, nil
	}

	mermaidList := make([]models.MermaidExpression, 0, len(allMermaid))
	for _, expr := range allMermaid {
		mermaidList = append(mermaidList, expr)
	}

	cachedMermaid := make(map[string]string)
	if service.diagramAdapter != nil {
		for _, expr := range mermaidList {
			key := "mermaid:" + expr.Hash
			if val, ok := service.diagramAdapter.GetLocal(key); ok {
				if svg, ok := val.(string); ok {
					cachedMermaid[expr.Hash] = svg
				}
			}
		}
	}

	renderedMermaid, err := service.nativeRenderer.RenderAllMermaid(ctx, mermaidList, cachedMermaid)
	if err != nil {
		return nil, err
	}

	if service.diagramAdapter != nil && len(renderedMermaid) > 0 {
		newMermaid := make(map[string]any)
		for hash, svg := range renderedMermaid {
			if _, ok := cachedMermaid[hash]; !ok {
				newMermaid["mermaid:"+hash] = svg
			}
		}
		if len(newMermaid) > 0 {
			service.diagramAdapter.Merge(newMermaid)
		}
	}

	return renderedMermaid, nil
}

// replaceExpressionsInTasks replaces Math, D2, and Mermaid placeholders in task HTML content.
func (service *contentService) replaceExpressionsInTasks(tasks []renderTask, renderedMath map[string]string, renderedD2 map[string]models.SSRThemePair, renderedMermaid map[string]string) {
	numWorkers := runtime.NumCPU()
	if numWorkers > len(tasks) {
		numWorkers = len(tasks)
	}
	if numWorkers < 2 {
		numWorkers = 2
	}

	chunkSize := (len(tasks) + numWorkers - 1) / numWorkers

	var replaceWg sync.WaitGroup
	for chunk := 0; chunk < numWorkers; chunk++ {
		replaceWg.Add(1)
		go func(chunk int) {
			defer replaceWg.Done()
			start := chunk * chunkSize
			if start >= len(tasks) {
				return
			}
			end := start + chunkSize
			if end > len(tasks) {
				end = len(tasks)
			}

			for i := start; i < end; i++ {
				if len(renderedMath) > 0 && len(tasks[i].parseResult.MathExpressions) > 0 && mdParser.HasMathPlaceholders(tasks[i].htmlContent) {
					// Check for math errors and log warnings
					for _, expr := range tasks[i].parseResult.MathExpressions {
						if html, ok := renderedMath[expr.Hash]; ok {
							if strings.HasPrefix(html, "error:") {
								errMsg := strings.TrimPrefix(html, "error:")
								filePath := tasks[i].relativePath
								line := expr.Line

								service.logger.Warn("LaTeX syntax error",
									"file", filePath,
									"line", line,
									"error", errMsg,
									"latex", expr.LaTeX)

								if service.health != nil {
									service.health.RecordMathFailure()
								}
							}
						}
					}
					tasks[i].htmlContent = mdParser.ReplaceMathExpressions(tasks[i].htmlContent, tasks[i].parseResult.MathExpressions, renderedMath)
				}
				if len(renderedD2) > 0 && len(tasks[i].parseResult.D2Expressions) > 0 && mdParser.HasD2Placeholders(tasks[i].htmlContent) {
					tasks[i].htmlContent = mdParser.ReplaceD2Expressions(tasks[i].htmlContent, tasks[i].parseResult.D2Expressions, renderedD2)
				}
				if len(renderedMermaid) > 0 && len(tasks[i].parseResult.MermaidExpressions) > 0 && mdParser.HasMermaidPlaceholders(tasks[i].htmlContent) {
					tasks[i].htmlContent = mdParser.ReplaceMermaidExpressions(tasks[i].htmlContent, tasks[i].parseResult.MermaidExpressions, renderedMermaid)
				}
			}
		}(chunk)
	}
	replaceWg.Wait()
}

// injectShowcaseExamples injects the landing page's hardcoded LaTeX, D2, and
// Mermaid showcase expressions into the SSR pipeline so they get rendered and
// made available for late-pass replacement in the template.
func injectShowcaseExamples(allMath map[string]models.MathExpression, allD2 map[string]models.D2Expression, allMermaid map[string]models.MermaidExpression) {
	latexHash := native.HashContent("mathml-block", showcaseLaTeX)
	if _, exists := allMath[latexHash]; !exists {
		allMath[latexHash] = models.MathExpression{
			LaTeX:       showcaseLaTeX,
			DisplayMode: true,
			Hash:        latexHash,
		}
	}

	d2Hash := native.HashContent("d2", showcaseD2Code)
	if _, exists := allD2[d2Hash]; !exists {
		allD2[d2Hash] = models.D2Expression{
			Code: showcaseD2Code,
			Hash: d2Hash,
		}
	}

	mermaidHash := native.HashContent("mermaid", showcaseMermaidCode)
	if _, exists := allMermaid[mermaidHash]; !exists {
		allMermaid[mermaidHash] = models.MermaidExpression{
			Code: showcaseMermaidCode,
			Hash: mermaidHash,
		}
	}
}

func rewriteStaticAssetPaths(htmlContent, relativePrefix string) string {
	if relativePrefix == "" {
		return htmlContent
	}

	htmlContent = strings.ReplaceAll(htmlContent, "src=\"static/", "src=\""+relativePrefix+"static/")
	htmlContent = strings.ReplaceAll(htmlContent, "src=static/", "src="+relativePrefix+"static/")
	htmlContent = strings.ReplaceAll(htmlContent, "src=\"static/wasm/", "src=\""+relativePrefix+"static/wasm/")
	htmlContent = strings.ReplaceAll(htmlContent, "src=static/wasm/", "src="+relativePrefix+"static/wasm/")
	return htmlContent
}
