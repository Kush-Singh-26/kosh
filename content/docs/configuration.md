---
title: "Configuration"
weight: 30
description: "Reference for every key in kosh.yaml."
---

Kosh reads `kosh.yaml` from the project root. Every key is optional; omitted keys fall back to the defaults listed here. Relative paths are resolved from the project root.

## Core

```yaml
title: "My Site"
description: "A Kosh site"
baseURL: ""
language: "en"
```

| Key | Default | Purpose |
|---|---|---|
| `title` | `Kosh Site` | Site title, used in the nav, `<title>`, and social cards. |
| `description` | `A Kosh site` | Default meta description. |
| `baseURL` | `""` | Absolute URL or subpath. Set this for sitemaps, social cards, and subpath deployments. |
| `language` | `en` | `lang` attribute for the document. |
| `articleType` | `BlogPosting` | Schema.org type for structured data. |
| `homeBadge` | `Latest Items` | Badge label on the home social card. |
| `docRepoURL` | `""` | Base URL for "Edit this page" links on doc pages. |
| `logo` | `""` | Site logo path relative to the site root, e.g. `static/images/logo.png`. Also used for PWA icons and branding. |
| `icon192` | generated | Optional 192×192 PWA icon path. |
| `icon512` | generated | Optional 512×512 PWA icon path. |

## Author

```yaml
author:
  name: "Jane Doe"
  url: "https://example.com"
```

Used by structured data and templates.

## Paths

```yaml
themeDir: "themes"
theme: "default"
contentDir: "content"
staticDir: "themes/default/static"
templateDir: "themes/default/templates"
layoutsDir: "layouts"
outputDir: "public"
cacheDir: ".kosh-cache"
```

| Key | Default | Purpose |
|---|---|---|
| `themeDir` | `themes` | Directory containing theme folders. Use `..` to reference a sibling directory. |
| `theme` | `default` | Theme folder name inside `themeDir`. |
| `templateDir` | `<themeDir>/<theme>/templates` | Override the theme template directory. |
| `staticDir` | `<themeDir>/<theme>/static` | Override the theme static directory. |
| `contentDir` | `content` | Markdown source directory. |
| `layoutsDir` | `layouts` | Site-level template overrides, merged over the theme. |
| `outputDir` | `public` | Build output. |
| `cacheDir` | `.kosh-cache` | BoltDB cache directory. |

`themeDir`, `templateDir`, `staticDir`, `contentDir`, `outputDir`, and `cacheDir` are resolved to absolute paths at startup.

## Build

```yaml
contentPrefix: ""
itemsPerPage: 10
shouldCompressImages: true
shouldMinify: true
imageWorkers: 8
webpQuality: 80
parserWorkers: 0
```

| Key | Default | Purpose |
|---|---|---|
| `contentPrefix` | `""` | URL segment for the main content section. Empty publishes content at the site root. |
| `itemsPerPage` | `10` | Items per paginated listing page. |
| `shouldCompressImages` | `true` | Convert eligible `.png`, `.jpg`, `.jpeg` files to WebP. |
| `shouldMinify` | `true` | Minify bundled CSS/JS and SVGs. |
| `imageWorkers` | `8` | Parallel image conversion workers. `8` is the recommended value. |
| `webpQuality` | `80` | WebP encoder quality, 1–100. |
| `parserWorkers` | `0` | Markdown parser workers. `0` lets the engine choose based on CPU count. |

## Navigation

```yaml
navbar:
  home:
    title: "Jane Doe"
    btnLabel: "Blog"
  section:
    title: "Jane's Blog"
    btnLabel: "Home"

menu:
  - name: "Docs"
    url: "/docs/"
  - name: "GitHub"
    url: "https://github.com/example/repo"
    target: "_blank"

footerMenu:
  - name: "Docs"
    url: "/docs/"
```

`navbar` switches branding between the home context (`/`) and the content context (section and taxonomy pages). `menu` and `footerMenu` accept `name`, `url`, `target`, and optional `id` and `class`. An entry with `id` but no `url` renders as a button (used for the search trigger).

## Features and generators

```yaml
features:
  useRawMarkdown: false
  generators:
    isSitemapEnabled: true
    isRSSEnabled: true
    isPWAEnabled: true
    graph:
      isEnabled: true
      showsTaxonomies: true
      maxNodes: 0
      minTermFrequency: 0
    search:
      isEnabled: true
      ranking:
        titleBoost: 50.0
        tagBoost: 5.0
        descriptionBoost: 5.0
        bm25K1: 1.2
        bm25b: 0.75
      endpoints:
        - "/search.bin"
```

| Key | Default | Purpose |
|---|---|---|
| `useRawMarkdown` | `false` | Copy raw `.md` files beside rendered `.html` pages. |
| `isSitemapEnabled` | `true` | Generate `sitemap/sitemap.xml`. |
| `isRSSEnabled` | `true` | Generate `rss.xml`. |
| `isPWAEnabled` | `true` | Reserved. PWA output (`manifest.json`, `sw.js`, icons) is currently always generated; the base shell links it unconditionally. |
| `graph.isEnabled` | `true` | Generate `graph.html` and `graph.json`. |
| `graph.showsTaxonomies` | `true` | Include taxonomy terms as graph nodes. |
| `graph.maxNodes` | `0` | Node cap. `0` uses the internal limit. |
| `graph.minTermFrequency` | `0` | Minimum term frequency for taxonomy nodes. `0` uses the internal limit. |
| `search.isEnabled` | `true` | Build `search.bin` and ship the WASM search runtime. |
| `search.ranking` | see above | BM25 weights and field boosts. |
| `search.endpoints` | `["/search.bin"]` | Search index URLs, including federated indices. |

`graph` also accepts the shorthand `graph: true`, which enables it with taxonomy nodes.

## Taxonomies

```yaml
taxonomies:
  tags: tags
  series: series
  events: events
```

The key is the frontmatter field; the value is the plural URL segment. Defaults are `tags`, `series`, and `events`. `series` and `events` sort chronologically (earliest first); all other taxonomies sort newest first.

## Social cards

```yaml
socialCards:
  background: "#141816"
  gradient:
    - "#fb6202"
    - "#fe9e01"
  angle: 135
  textColor: "#e1e9e4"
```

Controls generated Open Graph images. Set `image:` in a page's frontmatter to override a single card.

## Math and diagrams

```yaml
d2:
  lightThemeID: 0
  darkThemeID: 200
  scale: 0.7
  pad: 20
  sketch: false
  strokeWidth: 1.0
  lightOverrides: {}
  darkOverrides: {}

mermaid:
  enabled: true
```

D2 renders two SVGs per diagram, one per theme, so the theme toggle swaps them without JavaScript. Changing any `d2` key invalidates cached diagrams. `lightOverrides` and `darkOverrides` retint D2 palette entries (`n1`–`n7`, `b1`–`b6`, `aa2`, `aa4`, `aa5`, `ab4`, `ab5`) with hex colors.

Mermaid rendering is enabled by default and uses fenced `mermaid` code blocks.

## Content security policy

```yaml
csp:
  extraConnectSrc:
    - "https://api.example.com"
```

Adds origins to the `connect-src` directive. Kosh's restrictive defaults stay in place.

## Server

```yaml
server:
  rootDirectory: ""
```

`rootDirectory` optionally serves an extra directory alongside the built site during `kosh serve`.

## Minimal example

```yaml
title: "My Site"
description: "A site built with Kosh"
baseURL: "https://example.com"

theme: "kosh-theme-blog"

itemsPerPage: 10
shouldCompressImages: true
imageWorkers: 8

features:
  generators:
    isSitemapEnabled: true
    isRSSEnabled: true
    isPWAEnabled: true
    search:
      isEnabled: true
```

See [Content](/docs/content.html) for frontmatter and [Deployment](/docs/deployment.html) for `baseURL` and generator output.
