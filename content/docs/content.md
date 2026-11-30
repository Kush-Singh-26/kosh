---
title: "Content"
weight: 40
description: "Directories, frontmatter, sections, taxonomies, and data-driven pages."
---

Content lives in `contentDir` (default `content/`) as Markdown files with YAML frontmatter. Kosh derives titles, URLs, sections, taxonomies, reading time, and table-of-contents entries from those files.

## Directory layout

```text
content/
├── _index.md              # site home (layout: home)
├── hello.md               # /hello.html
├── docs/
│   ├── _index.md          # /docs/
│   ├── getting-started.md # /docs/getting-started.html
│   └── guides/
│       └── themes.md      # /docs/guides/themes.html
└── notes/
    ├── index.md           # /notes/
    └── diagram.png        # colocated asset
```

- `name.md` becomes `name.html`.
- `_index.md` is section metadata. It renders as the section index page (`/docs/`) and can cascade metadata to its directory.
- `index.md` inside a directory is a page that owns the directory URL (`/notes/`) and can sit beside images and files.
- Non-Markdown files in `content/` are copied next to the rendered page.

Set `contentPrefix` to publish the whole content tree under a URL segment:

```yaml
contentPrefix: "blog"
```

Then `content/hello.md` becomes `/blog/hello.html`.

## Frontmatter

```yaml
---
title: "Deploying Kosh"
date: 2026-02-14
description: "A short summary used for SEO, search, and social cards."
tags: ["go", "static-sites"]
draft: false
pinned: false
weight: 10
layout: "post"
seo_title: "Deploying Kosh to any static host"
image: "static/images/custom-card.webp"
author: "Jane Doe"
---
```

| Field | Type | Behavior |
|---|---|---|
| `title` | string | Display title. Falls back to a slugified filename. |
| `date` | `YYYY-MM-DD` | Publication date, used for sorting and social cards. Falls back to file modification time. |
| `description` | string | Meta description, search summary, and RSS excerpt. |
| `draft` | bool | Excluded from production builds. Included with `--drafts` or in dev mode. |
| `pinned` | bool | Featured above the regular list on index pages. |
| `weight` | int | Manual ordering. Lower values sort first. |
| `layout` | string | Template to use. Defaults to the theme's `layout.html`; `_index.md` defaults to `index`. |
| `seo_title` | string | Overrides `<title>` and the social card heading. |
| `meta_title` | string | Alias for `seo_title`. |
| `image` | string | Custom social card image for this page. |
| `tags`, `series`, `events` | list | Taxonomy terms, configurable in `kosh.yaml`. |
| anything else | any | Available to templates as `.Meta.<key>`. |

Titles, `layout`, and core keys are matched case-insensitively. Dates are parsed into a Go `time.Time` (`DateObj`) for templates.

## Sections and cascade

An `_index.md` file describes a section and can pass metadata down to every page in its directory and below:

```yaml
---
title: "Guides"
description: "Task-oriented walkthroughs."
cascade:
  layout: "guide"
  author: "Kosh Team"
---
```

Pages that define their own value override the cascade. Cascaded values are merged in directory order, so the nearest `_index.md` wins.

Section pages render with the theme's `index.html` unless their frontmatter sets another `layout`. Set `layout: "home"` on `content/docs/_index.md` to use the theme's home template for a documentation portal.

## Taxonomies

Taxonomies are declared in `kosh.yaml`:

```yaml
taxonomies:
  tags: tags
  series: series
  events: events
```

The key is the frontmatter field; the value is the URL segment. Each taxonomy gets:

- An index page at `/tags/`
- One page per term at `/tags/go.html`

Sorting rules:

| Taxonomy | Order |
|---|---|
| `series` | Chronological, earliest first |
| `events` | Chronological, earliest first |
| Everything else | Newest first |

General listings sort pinned items first, then `weight` ascending, then date descending, then title. Index templates also receive pinned items as a separate `PinnedItems` list.

## Data-driven pages

Kosh loads `data/*.yaml`, `*.yml`, and `*.json` into `.SiteData` for every template. The filename becomes the key:

```yaml
# data/team.yaml
- name: "Jane"
  role: "Maintainer"
```

```html
{{ range .SiteData.team }}<li>{{ .name }} — {{ .role }}</li>{{ end }}
```

A data file can also generate a standalone page. Add `slug` and `layout` at the root of the object:

```yaml
# data/projects.yaml
- title: "Project Alpha"
  slug: "alpha"
  layout: "home"
  description: "A great project"
```

Kosh renders it at `/alpha.html` using the named layout and passes the object as page context.

## Colocated assets

Files placed beside a Markdown file are copied to the same output directory:

```text
content/notes/
├── index.md
├── diagram.png
└── report.pdf
```

```markdown
![Architecture](diagram.png)
[Download the report](report.pdf)
```

Eligible images (`.png`, `.jpg`, `.jpeg`) are converted to WebP in the output, and the original is removed from the output only. Source files are never modified.

## Drafts

`draft: true` content is skipped in `kosh build` and included with `kosh build --drafts` or while running `kosh serve --dev --drafts`.

## Hidden content

Any frontmatter value other than the documented keys is preserved in `.Meta`, so a theme can implement its own flags, such as `hidden: true` or `show_sidebar: false`.
