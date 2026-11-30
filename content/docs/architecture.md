---
title: "Architecture"
weight: 100
description: "Pipeline, staging, parsing, assets, SSR, and the search index."
---

Kosh is a Go engine organized around a staged pipeline. Each phase consumes the previous phase's output and writes only through a sink that is restricted to the staging root.

## Repository layout

```text
cmd/
  kosh/            CLI
  search/          WASM search entry point
builder/
  orchestration/   Build pipeline and dev rebuilds
  parser/          Markdown parsing, AST transforms, SSR hooks
  services/        Content, assets, rendering, scanning
  generators/      RSS, sitemap, PWA, graph, social cards, search
  renderer/        Template loading, base shell, native SSR
  cache/           BoltDB store, migrations, garbage collection
  models/          Shared typed structures
  navigation/      URL and section-tree resolution
  shortcodes/      Shortcode processor
internal/
  scaffold/        kosh init
  new/             kosh new
  server/          Dev server, HUD, live reload
  watch/           Filesystem watcher
```

## Build phases

A full build runs in this order:

1. **Setup.** Load `kosh.yaml`, resolve paths, open the cache, acquire the build lock.
2. **Metadata scan.** Walk `content/`, extract frontmatter, build section metadata, and record content assets.
3. **Asset build.** Discover static files, convert images, bundle CSS/JS with esbuild, and produce the hashed asset map.
4. **Parse and render.** Parse Markdown in a worker pool, resolve math and diagrams, render pages with the asset map.
5. **Site-wide generators.** Pagination, taxonomies, RSS, sitemap, graph, search index, social cards, PWA files.
6. **Publish.** Close the staging directory and swap it into the output location.

Asset discovery and copying overlap with parsing so image work and Markdown work use different resources at the same time.

## Scheduler

Tasks are weighted so heavy image work does not starve parsing:

| Task | Weight |
|---|---|
| Image | 300 |
| Markdown | 100 |
| Asset | 50 |

The scheduler caps concurrency per task class and lets the image priority queue process large images first. This shortens the tail of cold builds.

## Staging and publishing

All writes go through `builder/fs/sink.go`, which rejects paths outside the staging root. `builder/fs/tx/transaction.go` performs the publish:

1. Write the complete site to `<outputDir>.tmp-<timestamp>`.
2. Move the current output to `<outputDir>.bak-<timestamp>`.
3. Rename staging to the output path.
4. On failure, restore the backup.

Watch mode is the exception: it writes directly to the output directory so rebuilds stay fast. Full, clean, and cold builds always stage.

Consequences:

- A failed build never leaves a half-written site.
- The previous build stays live until the new one is complete.
- Source directories are never part of the write path, so they cannot be mutated by a build.

## Parsing

`builder/services/scanner` does a fast first pass for frontmatter, dates, weights, drafts, and sections. `builder/parser` then performs the semantic parse with goldmark and the GFM extension.

AST transforms handle:

- Heading IDs and anchor links.
- Attribute syntax.
- Code block headers and highlighting.
- Smart figure wrapping.
- Link normalization and external link attributes.
- Math, D2, and Mermaid placeholder extraction.
- Table of contents collection.

The scanner's metadata is reused by navigation, listings, taxonomies, RSS, and the search index, so a page is not fully parsed just to read its title.

## Server-side rendering

Math and diagrams are resolved before final HTML replacement:

1. The parser records each expression with a content hash.
2. The engine checks the BoltDB SSR cache.
3. Missing expressions are rendered in a batch.
4. Placeholders in the HTML are replaced with the rendered output.

Cached entries are keyed by the source plus the relevant config signature, so changing a D2 theme re-renders diagrams while leaving unrelated math untouched.

## Asset pipeline

`builder/services/asset` and `builder/fs/assets.go`:

- Walk the theme and site static trees.
- Convert eligible raster images to WebP through a worker pool.
- Treat every theme `.css` and `.js` file as an esbuild entry point.
- Write hashed outputs and an asset map used by templates.
- Remove original raster files from the output when a WebP equivalent exists (source files stay).

The renderer exposes the asset map as `.Assets`, so HTML always references the current hashes.

## Search index

The index uses a compressed sparse row layout:

- A sorted term list.
- Delta-encoded posting lists with positions.
- A separate title posting list with a higher boost.

`cmd/search` compiles the query engine to WebAssembly. The build serializes the index to `search.bin` and embeds the WASM runtime in the binary for deployment. Schema versions are checked at runtime.

## Cache and schema

`builder/cache/core` defines the store and schema version. `builder/cache/migrate` handles upgrades. Cache entries include metadata, HTML, SSR output, and asset state.

When a serialized structure changes, the cache schema version and the search schema version must move together. Mismatched versions produce stale output or runtime errors, so changes in this area require a migration and a cold-build test.

## Dev server

`internal/server` serves the output directory, injects the live-reload client, and exposes:

- `/_kosh` — build HUD.
- `/api/health` — health JSON.

`internal/watch` watches content, static, templates, and config. `builder/orchestration/incremental.go` decides whether a change needs a single-page render, an asset rebuild plus HTML re-render, or a broader pass.

## Rules the architecture depends on

- No writes into `content/`, `static/`, or theme directories.
- No HTML referencing a stale asset hash.
- No search index shipped without a matching runtime schema.
- No partial output from a failed build.
