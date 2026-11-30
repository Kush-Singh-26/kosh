---
title: "Build & Cache"
weight: 90
description: "Build modes, caching, incremental rebuilds, and performance tuning."
---

Kosh has two build paths: a full build that stages and publishes the whole site, and an incremental dev path that rebuilds only what changed.

## Build modes

| Mode | Command | Behavior |
|---|---|---|
| Full build | `kosh build` | Scan, parse, render, bundle, generate, stage, publish. |
| Clean build | `kosh clean` | Delete output, then run a full build using the existing cache. |
| Cold build | `kosh clean --cache` | Delete output and cache, then build everything from scratch. |
| Dev | `kosh serve --dev` | Initial build, watch, incremental rebuild, live reload. |
| Watch | `kosh build --watch` | Rebuild on change without serving. |

Full builds write to a unique staging directory and swap it into place. A failure leaves the previous output intact. `--no-staging` writes in place and is intended for debugging only.

## What the cache holds

`.kosh-cache` is a BoltDB store plus an asset cache:

| Data | Reused for |
|---|---|
| Frontmatter and metadata | Titles, dates, taxonomies, reading time. |
| Rendered page HTML | Unchanged pages skip parsing and rendering. |
| Rendered fragments | Navbar and footer, keyed by config and build context. |
| SSR output | Math and D2/Mermaid results, keyed by content and config hash. |
| Asset manifest | esbuild inputs and hashed outputs. |
| Image metadata | WebP conversion decisions. |

The cache carries a schema version. When the version changes, stale entries are migrated or discarded automatically instead of producing corrupt output.

Cache keys include the inputs that matter. Changing a `d2` setting, for example, invalidates diagram entries even if the diagram source did not change.

## Incremental dev rebuilds

In `kosh serve --dev`:

| Change | Rebuild |
|---|---|
| Markdown body | That single page, plus search index update. |
| Frontmatter | That page, its listings, taxonomies, and search entry. |
| CSS or JS | Assets, then HTML re-render with the new asset hashes. |
| Theme template or partial | Pages that use the template. |
| `kosh.yaml` or `data/` | Broader rebuild, because config and data feed most pages. |
| Static image | Asset pipeline and any page referencing it. |

The asset-hash rule is the important one: if a hashed asset changes, HTML must be re-rendered. Kosh enforces this so the browser never loads a stylesheet that no longer matches the markup.

## Cache commands

```bash
kosh cache stats            # entries, size, schema version
kosh cache gc               # remove unused entries
kosh cache gc --dry-run     # preview what would be removed
kosh cache verify           # integrity check
kosh cache rebuild          # clear entries so the next build refills them
kosh cache clear            # delete all cache data
kosh cache inspect <path>   # inspect the entry for one source file
```

Garbage collection also runs automatically after builds when entries accumulate.

## Tuning

```yaml
imageWorkers: 8
parserWorkers: 0
shouldMinify: true
webpQuality: 80
```

| Setting | Guidance |
|---|---|
| `imageWorkers` | `8` is the benchmarked default on the reference machine. Raise it on machines with more cores and fast disks. |
| `parserWorkers` | `0` chooses based on CPU count. Set an explicit value only when profiling shows parser contention. |
| `shouldMinify` | Keep on for production. Turn it off only when debugging bundled output. |
| `webpQuality` | `80` balances size and quality. Lower values reduce output size. |

Cold builds are usually dominated by image work and the first asset copy. Warm builds are dominated by Markdown parsing. If a warm build is slow, check whether content hashes are changing unexpectedly (for example, generated files inside `content/`).

## Profiling a build

```bash
kosh build --phase-timings
kosh build --phase-timings-file timings.json
kosh build --cpuprofile cpu.pprof --memprofile mem.pprof
kosh build --debug
```

`--phase-timings` reports each pipeline phase: metadata scan, asset build, parse, render, generators, and publish. `--debug` adds asset discovery and cache-decision logs.

## When to clear the cache

Run `kosh clean --cache` when:

- You changed Kosh versions across a schema bump.
- Output looks stale after large config or theme changes.
- The search index reports a schema mismatch.
- You are validating a cold-build regression.

`kosh clean` alone keeps the cache and is the normal way to rebuild the output.

## Source immutability

Builds never write to `content/`, `static/`, or the theme directory. All output goes through the sink and transaction layers. If a file in `content/` changes after a build, something outside Kosh modified it. See [Architecture](/docs/architecture.html).
