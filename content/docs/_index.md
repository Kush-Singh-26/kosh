---
title: "Documentation"
description: "Everything you need to install, configure, and publish a site with Kosh."
layout: "home"
---

## Quick Links

- [Getting Started](/docs/getting-started.html) — install Kosh and build your first site
- [Command Line](/docs/cli.html) — every command and flag
- [Configuration](/docs/configuration.html) — the full `kosh.yaml` reference
- [Content](/docs/content.html) — directories, frontmatter, sections, and taxonomies
- [Markdown](/docs/markdown.html) — shortcodes, math, diagrams, and syntax extensions
- [Themes](/docs/themes.html) — template slots, partials, and theme assets
- [Search](/docs/search.html) — the Go+WASM index and ranking options
- [Deployment](/docs/deployment.html) — base URLs, generators, and CI
- [Build & Cache](/docs/performance.html) — build modes, caching, and tuning
- [Architecture](/docs/architecture.html) — pipeline, staging, and internals
- [Development](/docs/development.html) — build, test, and contribute
- [Troubleshooting](/docs/troubleshooting.html) — common failures and fixes

## At a glance

Kosh is a single Go binary. It scans content once, parses Markdown in parallel, bundles assets with esbuild, renders pages across a worker pool, and publishes the result with a directory swap.

- **Source is read-only.** Builds write through a staging transaction, never into `content/` or `static/`.
- **Dev builds are incremental.** A body-only edit rebuilds one page; CSS/JS changes rebuild assets and re-render HTML.
- **Search is client-side.** The index and query engine compile to WebAssembly and ship with the site.
- **Math and diagrams are pre-rendered.** No client-side KaTeX or D2 runtime.
