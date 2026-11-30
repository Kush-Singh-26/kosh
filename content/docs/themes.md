---
title: "Themes"
weight: 60
description: "Theme structure, template slots, partials, data, and assets."
---

A Kosh theme supplies templates, styles, and scripts. The engine provides the document shell: meta tags, navigation, search modal, theme toggle, PWA registration, and live reload. Themes fill named slots inside that shell.

## Theme layout

```text
themes/my-theme/
├── theme.yaml
├── templates/
│   ├── layout.html        # required: single page / post
│   ├── index.html         # listing and section pages
│   ├── home.html          # optional landing page
│   ├── 404.html           # optional
│   ├── graph.html         # optional knowledge graph page
│   ├── partials/
│   │   └── card.html
│   └── shortcodes/
│       └── alert.html
└── static/
    ├── css/
    │   └── layout.css     # loaded by the base shell
    ├── js/
    │   └── main.js
    └── images/
```

`layout.html` is the only strictly required template. Missing `index.html`, `home.html`, or `404.html` fall back to `layout.html` with a warning. `theme.yaml` is optional metadata:

```yaml
name: "My Theme"
supportsVersioning: false
```

## Template slots

Templates extend the embedded base shell by defining blocks:

| Block | Purpose |
|---|---|
| `content` | The page body. This is where most theme markup lives. |
| `head-extra` | Extra `<head>` markup, such as theme CSS or inline scripts. |
| `scripts-extra` | Scripts loaded at the end of `<body>`. |
| `navbar-identity` | Override the default site title and logo markup. |
| `footer` | Override the default footer. |

A minimal `layout.html`:

```html
{{ define "content" }}
<article class="item">
  <h1>{{ .Title }}</h1>
  {{ if .Description }}<p class="lede">{{ .Description }}</p>{{ end }}
  <div class="prose">{{ .Content }}</div>
</article>
{{ end }}

{{ define "head-extra" }}
<link rel="stylesheet" href="{{ relativize .BaseURL .RelativePrefix "/static/css/extra.css" }}">
{{ end }}

{{ define "scripts-extra" }}
<script src="{{ relativize .BaseURL .RelativePrefix "/static/js/main.js" }}" defer></script>
{{ end }}
```

## Page data

Templates receive a `PageData` value. Commonly used fields:

| Field | Contents |
|---|---|
| `.Title`, `.Description`, `.Content` | Page metadata and rendered HTML. |
| `.DateObj`, `.ReadingTime` | Parsed date and estimated reading time. |
| `.Meta` | Raw frontmatter, including custom fields. |
| `.Items`, `.PinnedItems` | Content lists for index pages. |
| `.TOC` | Heading entries (`Level`, `ID`, `Text`). |
| `.Taxonomies`, `.ItemTaxonomies` | Site taxonomies and this page's terms. |
| `.NavigationTree` | Section tree for sidebars. |
| `.PrevPage`, `.NextPage` | Sequential navigation in tree order. |
| `.Permalink`, `.RelativePrefix`, `.BaseURL` | URL context. |
| `.Config` | Typed site configuration. |
| `.SiteData` | Loaded `data/` files. |
| `.Context` | `home` or `section`, used to switch branding and layout. |
| `.BuildVersion` | Cache-busting build number. |

Config accessors are typed methods, for example `.Config.GetSiteTitle`, `.Config.GetLogo`, `.Config.GetMenu`, `.Config.GetFooterMenu`, `.Config.GetNavbar`, `.Config.GetFeatures`, `.Config.GetDocRepoURL`, and `.Config.IsDevMode`.

## Functions

The template function map includes:

| Function | Use |
|---|---|
| `relativize .BaseURL .RelativePrefix "/path"` | Resolve a root-relative URL for subpath deployments. |
| `dict "key" value ...` | Build a map to pass to a partial. |
| `safeHTML` | Mark a string as trusted HTML. |
| `markdown` | Render a string as Markdown. |
| `treeForPath .NavigationTree .Permalink` | Find the current node in the section tree. |
| `isActiveSection` / `containsNode` | Sidebar open-state helpers. |
| `default`, `hasPrefix`, `trimPrefix`, `trimSuffix`, `lower`, `replace` | String helpers. |
| `slugify`, `urlEscape`, `jsonify`, `dateFormat` | Formatting helpers. |

Always use `relativize` for internal links and assets so `baseURL` subpaths work.

## Partials

Partials live in `templates/partials/` and are loaded from both the site `layouts/` directory and the theme. Call them by their path under `templates/`:

```html
{{ template "partials/card.html" . }}
```

The second argument is the context the partial receives. Use `dict` to pass several values:

```html
{{ template "partials/sidebar.html" (dict "tree" .NavigationTree "current" .Permalink) }}
```

Site partials in `layouts/partials/` override theme partials with the same path.

## Site-level overrides

Set `layoutsDir` (default `layouts`) to keep template overrides in the site rather than the theme:

```text
layouts/
├── layout.html
└── partials/
    └── card.html
```

A site `layout.html` or partial with the same name wins over the theme version. This is the supported way to customize a shared theme without forking it.

## Shortcodes

Add `templates/shortcodes/<name>.html` to register a shortcode. The template receives:

- `.Args` — map of arguments.
- `.Inner` — inner content for paired shortcodes.
- `.Name` — shortcode name.

```html
<div class="alert alert-{{ .Args.type }}">
  {{ .Inner }}
</div>
```

```markdown
{{< alert type="warning" >}}
This is a custom alert.
{{< /alert >}}
```

Theme shortcodes override the built-ins of the same name.

## Assets

- Every `.css` and `.js` file under the theme `static/` directory is an esbuild entry point. Outputs are hashed, and the asset map is injected into every rendered page.
- `static/css/layout.css` is linked by the base shell as the primary stylesheet. `static/css/kosh-core.css` comes from the engine and styles code blocks, callouts, and anchors.
- Other files under `static/` are copied through. Eligible images are converted to WebP.
- Use `?v={{ .BuildVersion }}` on non-bundled scripts if you need explicit cache busting.

In dev mode, changing a CSS or JS file rebuilds assets and re-renders HTML with the new hashes, so the browser never loads a stale stylesheet.

## Quality checks

- Missing templates and parse errors are reported at load time; a missing `layout.html` fails the build.
- The renderer warns when an `<img>` lacks alt text.
- The base shell applies the site's CSP, so theme scripts must be local or allowed by `csp.extraConnectSrc`.
