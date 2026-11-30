---
title: "Search"
weight: 70
description: "The client-side Go+WASM search index, ranking, and federated endpoints."
---

Kosh builds a full-text search index at build time and ships a Go query engine compiled to WebAssembly. There is no search server: the browser downloads the index and answers queries locally.

## Enable search

```yaml
features:
  generators:
    search:
      isEnabled: true
```

A build with search enabled produces:

| File | Purpose |
|---|---|
| `search.bin` | The serialized index: terms, postings, titles, and snippets. |
| `static/wasm/search.wasm` | The query engine, compiled from Go. |
| `static/wasm/wasm_exec.js` | The Go WebAssembly runtime shim. |
| `static/js/kosh-search.js` | Browser bootstrap that loads the index and renders results. |

The base shell provides the search modal, keyboard shortcut, and result rendering. Themes only need to expose a trigger; the docs and blog themes both bind a `#search-btn` button.

## What is indexed

- Page titles, with a separate higher-weight posting list.
- Body text, with term positions for phrase matching.
- Descriptions.
- Taxonomy terms.

Each page is split into terms with stemming and position offsets. The index stores the data in flat arrays rather than nested maps, which keeps the WASM heap small and query time predictable.

## Ranking

Ranking uses BM25 with field boosts. Defaults:

```yaml
features:
  generators:
    search:
      ranking:
        titleBoost: 50.0
        tagBoost: 5.0
        descriptionBoost: 5.0
        bm25K1: 1.2
        bm25b: 0.75
```

| Key | Effect |
|---|---|
| `titleBoost` | Multiplier for title matches. |
| `tagBoost` | Multiplier for taxonomy matches. |
| `descriptionBoost` | Multiplier for description matches. |
| `bm25K1` | Term-frequency saturation. |
| `bm25b` | Length normalization. |

Raise `titleBoost` when titles are descriptive; lower it when body content is the better signal.

## Federated endpoints

`search.endpoints` lists the index URLs the client should load. The default is the local index:

```yaml
search:
  endpoints:
    - "/search.bin"
```

Add indices from other Kosh sites to search them together:

```yaml
search:
  endpoints:
    - "/search.bin"
    - "https://docs.example.com/search.bin"
```

Remote indices must be served with CORS headers that allow your site's origin, and that origin must be permitted by the CSP `connect-src` directive:

```yaml
csp:
  extraConnectSrc:
    - "https://docs.example.com"
```

## Schema versions

The index carries a schema version. The build and the WASM runtime must agree on it. A mismatch usually means the embedded runtime is stale:

```text
search index schema mismatch
```

Fix it by rebuilding the embedded search runtime and clearing the cache:

```bash
go run scripts/rebuild_search.go
kosh clean --cache
```

This only affects developers working on Kosh itself. Sites built with a released binary get a matching index and runtime.

## Knowledge graph

Search results can link into the knowledge graph when it is enabled:

```yaml
features:
  generators:
    graph:
      isEnabled: true
```

The docs theme disables the graph link with `window.KOSH_GRAPH_ENABLED = false` because a sidebar already provides navigation. Set the same flag in a theme's `head-extra` block to hide it.

## Dev mode

`kosh serve --dev` regenerates the index as content changes and serves the current WASM runtime. If search returns nothing after a schema change, run `kosh clean --cache` before assuming the index is broken.

## Tuning index size

The index grows with body text and term count. To keep it small:

- Keep `description` short; it is indexed and used for snippets.
- Avoid duplicating large tables across pages.
- Disable `useRawMarkdown` if you do not need `.md` files published; it does not affect the index but reduces output size.
- Split very large pages when a section is independently useful.
