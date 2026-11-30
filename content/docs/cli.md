---
title: "Command Line"
weight: 20
description: "Every Kosh command, flag, and default."
---

Kosh exposes one binary with a small set of commands. Run `kosh` with no arguments to print help.

## Global flags

| Flag | Effect |
|---|---|
| `-d`, `--debug` | Enable debug logging and verbose reporter output for any command. |
| `-h`, `--help` | Print help for the command. |
| `-v`, `--version` | Print the CLI version. |

Debug output includes asset discovery, routing, cache decisions, and per-phase timing details.

## `kosh build`

Builds the site once and publishes the output.

```bash
kosh build
```

| Flag | Default | Effect |
|---|---|---|
| `-w`, `--watch` | `false` | Keep watching and rebuild after the first build. |
| `--drafts` | `false` | Include content with `draft: true`. |
| `--baseurl` | from config | Override `baseURL` for this build. |
| `--theme` | from config | Override the configured theme. |
| `--no-staging` | `false` | Write directly to the output directory instead of staging. |
| `--force-lock` | `false` | Acquire the build lock even if another build is running. |
| `--phase-timings` | `false` | Print per-phase timings. |
| `--phase-timings-file` | — | Write per-phase timings to a JSON file. |
| `--cpuprofile` | — | Write a CPU profile to the given path. |
| `--memprofile` | — | Write a memory profile to the given path. |

Without `--no-staging`, output is written to a unique staging directory and swapped into place. A failed build leaves the previous site intact.

## `kosh serve`

Starts the preview server. Without `--dev` it serves an existing build; with `--dev` it builds, watches, and live-reloads.

```bash
kosh serve --dev
kosh serve --dev --port 3000 --host 0.0.0.0
```

| Flag | Default | Effect |
|---|---|---|
| `--dev` | `false` | Build, watch, and live-reload. |
| `--host` | `localhost` | Bind address. |
| `--port` | `2604` | Port. |
| `--drafts` | `false` | Include draft content in dev builds. |
| `--baseurl` | from config | Override `baseURL`. |
| `--no-staging` | `false` | Disable atomic staging. |
| `--force-lock` | `false` | Acquire the build lock even if another build is running. |

In dev mode the HUD is available at `/_kosh`, with health data at `/api/health`.

## `kosh clean`

Removes the output directory and rebuilds.

```bash
kosh clean            # keep .kosh-cache, rebuild immediately
kosh clean --cache    # delete .kosh-cache too: a cold rebuild
```

| Flag | Effect |
|---|---|
| `--cache` | Also delete `.kosh-cache`, forcing a cold build. |
| `--no-staging` | Disable atomic staging. |

Use `clean --cache` after changing schema-sensitive config or when a cache is suspected stale.

## `kosh init`

Initializes a Kosh project in the current directory.

```bash
kosh init
```

Creates `content/`, `static/`, `themes/`, `public/`, `kosh.yaml`, and `content/hello-world.md`. It does not create a theme.

## `kosh new`

Creates a Markdown file with frontmatter.

```bash
kosh new "My New Post"
kosh new "Sidebar Guide" --section docs
```

| Flag | Effect |
|---|---|
| `-s`, `--section` | Destination subdirectory under `content/`. Defaults to `contentPrefix` from `kosh.yaml`. |

The filename is a slug of the title.

## `kosh version`

```bash
kosh version
kosh version --info
```

Prints the CLI version, Go version, release date, and enabled optimizations.

## `kosh cache`

Inspects and maintains the BoltDB cache in `.kosh-cache`.

| Command | Effect |
|---|---|
| `kosh cache stats` | Show entry counts, size, and schema version. |
| `kosh cache gc` | Remove unused entries. |
| `kosh cache gc --dry-run` | Show what would be removed without deleting. |
| `kosh cache verify` | Check cache integrity. |
| `kosh cache rebuild` | Clear cached entries so the next build rebuilds them. |
| `kosh cache clear` | Delete all cache data. |
| `kosh cache inspect <path>` | Show the cache entry for a source file. |

## Typical workflows

```bash
# Development
kosh serve --dev

# Production build
kosh build

# Recover from a stale cache
kosh clean --cache

# Diagnose a slow build
kosh build --phase-timings --debug
```
