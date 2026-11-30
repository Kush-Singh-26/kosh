---
title: "Getting Started"
weight: 10
description: "Install Kosh, initialize a project, and build your first site."
---

Kosh is a static site generator written in Go. It reads Markdown from `content/`, renders it through a theme, bundles assets, and writes a complete static site to `public/`. Source files are read-only inputs.

## Requirements

| Requirement | Why |
|---|---|
| **Go 1.27.2+** | Builds the CLI. See `go.mod` for the current minimum. |
| **CGO enabled** | Required by the embedded native renderer. Build with `CGO_ENABLED=1`. |
| **A theme** | Kosh ships the engine, not a default theme. Point `kosh.yaml` at a theme directory. |

## Install

```bash
git clone https://github.com/Kush-Singh-26/kosh
cd kosh
CGO_ENABLED=1 go build -o kosh ./cmd/kosh
```

Or install the binary directly:

```bash
CGO_ENABLED=1 go install github.com/Kush-Singh-26/kosh/cmd/kosh@latest
```

Check the install:

```bash
kosh version --info
```

## Create a project

```bash
mkdir my-site
cd my-site
kosh init
```

`kosh init` creates `content/`, `static/`, `themes/`, `public/`, a starter `kosh.yaml`, and `content/hello-world.md`. It does not create a theme, so add one before building:

```text
my-site/
├── content/
├── static/
├── themes/
│   └── my-theme/          # templates/, static/, theme.yaml
├── kosh.yaml
└── public/                # build output
```

Two themes are available for reference:

- [kosh-theme-blog](https://github.com/Kush-Singh-26/kosh-theme-blog) — articles, taxonomies, graph, RSS
- [kosh-theme-docs](https://github.com/Kush-Singh-26/kosh-theme-docs) — landing page, sidebar, table of contents

Clone one into `themes/`, or keep it outside the project and point `themeDir` at the parent directory:

```yaml
themeDir: ".."
theme: "kosh-theme-docs"
```

## Run the dev server

```bash
kosh serve --dev
```

The site is served at `http://localhost:2604`. Watch mode rebuilds on change:

- A body-only Markdown edit rebuilds that single page.
- A CSS or JS edit rebuilds assets and re-renders HTML with the new hashes.
- Template, config, and data changes trigger a broader rebuild.

While the dev server runs, the **Kosh HUD** is available at `http://localhost:2604/_kosh`. It shows build health, cache stats, and accessibility warnings, backed by `GET /api/health`.

## Build for production

```bash
kosh build
```

The finished site is written to `public/`. Builds are staged and published atomically, so a failed build leaves the previous output untouched.

Useful build flags:

```bash
kosh build --drafts             # include draft content
kosh build --baseurl /docs/     # deploy under a subpath
kosh build --theme other-theme  # override the configured theme
```

See [Command Line](/docs/cli.html) for the full list.

## Your first page

Create `content/hello.md`:

```markdown
---
title: "Hello Kosh"
date: 2026-01-01
description: "A first page."
tags: ["intro"]
---

Kosh renders this Markdown to HTML.
```

The page is published at `/hello.html` (or under `contentPrefix` if one is set). See [Content](/docs/content.html) for frontmatter, sections, and taxonomies.

## Next steps

- [Command Line](/docs/cli.html) — every command and flag.
- [Configuration](/docs/configuration.html) — the full `kosh.yaml` reference.
- [Markdown](/docs/markdown.html) — shortcodes, math, and diagrams.
- [Themes](/docs/themes.html) — how templates and the base shell fit together.
