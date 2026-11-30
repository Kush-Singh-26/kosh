---
title: "Development"
weight: 110
description: "Build Kosh from source, run tests, rebuild the WASM runtime, and prepare a release."
---

This page covers working on the Kosh engine. For using Kosh, start with [Getting Started](/docs/getting-started.html).

## Build from source

```bash
git clone https://github.com/Kush-Singh-26/kosh
cd kosh
CGO_ENABLED=1 go build -o kosh ./cmd/kosh
./kosh version
```

Install into `$GOPATH/bin` with `CGO_ENABLED=1 go install ./cmd/kosh`.

The repository itself contains a site configuration and content used for local verification. Build it with:

```bash
./kosh clean --cache
./kosh serve --dev
```

## Tests

```bash
go test ./...
go test -race ./...
go vet ./...
golangci-lint run ./...
```

Targeted packages:

```bash
go test ./builder/parser ./builder/services ./builder/orchestration ./builder/utils
go test ./builder/fs/... ./internal/clean/...
```

If `-race` reports package-resolution errors from a stale Go build cache, retry with a fresh `GOCACHE` before treating it as a code failure.

## Pre-commit hooks

The repository uses `pre-commit`:

- `golangci-lint` on production code (tests are skipped).
- `go test ./...`
- `go mod tidy` verification.

Production code must satisfy the configured `funlen` and `gocyclo` limits. Fix the cause and commit again rather than bypassing hooks with `--no-verify`.

## Search WASM

The browser search runtime is Go compiled to WebAssembly and embedded in the binary. Rebuild it when you change:

- `cmd/search/`
- `builder/search/`
- The search index schema in `builder/models/`

```bash
go run scripts/rebuild_search.go
```

The script cross-compiles with `GOOS=js GOARCH=wasm`, compresses the result, and refreshes the embedded binary and source hashes. At startup, a source-hash mismatch produces a warning reminding you to rebuild before release.

Keep `builder/assets/wasm/wasm_exec.js` byte-for-byte aligned with the Go toolchain's `lib/wasm/wasm_exec.js`.

### Keeping the binary small

`search.wasm` is downloaded by every visitor, so accidental imports are expensive. Keep these boundaries:

- `builder/pools` and `builder/async` must not import `builder/models`.
- Shared limits belong in `builder/limits`.
- The SSR pool is build-tagged to exclude WASM.
- `builder/models/searchpkg` decodes the index without pulling `encoding/json` into the WASM graph.
- `search_gen.go` and `msgp_methods.go` carry `//go:build !js || !wasm` tags. Regenerating MessagePack drops these tags, so re-add them.

`TestWasmSearchDependencyGraphStaysLean` fails if those dependencies creep back in.

## Schema versions

Two versions must move together:

- `builder/cache/core` — cache schema.
- `builder/models` — search schema.

When changing a serialized structure:

1. Increment both versions.
2. Add a migration in `builder/cache/migrate`.
3. Rebuild the search WASM if the search schema changed.
4. Verify with a cold build: `kosh clean --cache`.

## Release preparation

```bash
# Regenerate embedded native assets
go generate ./builder/renderer/native

# Rebuild and re-embed the search runtime
go run scripts/rebuild_search.go

# Validate
go mod tidy -diff
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
golangci-lint run ./...
go build -o kosh ./cmd/kosh
```

Regenerate MessagePack only when serialized models change, not for every release. Preserve the WASM-excluding build tags after regeneration.

## Source immutability

Never write into `content/`, `static/`, or theme directories from build code. Route output through:

- `builder/fs/sink.go` for all writes.
- `builder/fs/tx/transaction.go` for publish and rollback.

Do not reintroduce hard links from source to output. They allow later writes to mutate the source tree.

## Benchmarking

The repository includes benchmark helpers and recorded results under `docs/`. When changing scheduling or image handling, compare warm (`kosh clean`) and cold (`kosh clean --cache`) builds on the same content.

Current guidance: `imageWorkers: 8` is the most stable default. Higher values can be faster on individual runs but less consistent.

## Terminology

Kosh uses general-purpose names, not blog-specific ones:

- `content.Service`, `models.ContentMeta`, `models.Item`.
- `itemsPerPage`, not `postsPerPage`.
- `isSitemapEnabled`, `isRSSEnabled`.
- `search: { isEnabled: true }`, not `search: true`.

Keep new code and documentation consistent with these names.

## Where to change what

| Area | Path |
|---|---|
| CLI commands and flags | `cmd/kosh/` |
| Build pipeline | `builder/orchestration/` |
| Markdown transforms | `builder/parser/` |
| Content scanning and rendering | `builder/services/` |
| Site-wide generators | `builder/generators/` |
| Base shell and templates | `builder/renderer/base/` |
| Search runtime | `cmd/search/`, `builder/search/` |
| Cache and migrations | `builder/cache/` |
