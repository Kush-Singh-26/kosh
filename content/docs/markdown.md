---
title: "Markdown"
weight: 50
description: "Syntax extensions, shortcodes, math, diagrams, and automatic transformations."
---

Kosh parses Markdown with goldmark and the GFM extension, so tables, strikethrough, task lists, and autolinks work as expected. On top of that it adds attributes, code-block headers, shortcodes, build-time math, and diagrams.

## Headings and the table of contents

Every heading gets a slugified ID, and a `#` anchor link is added by the renderer:

```markdown
## Install the binary
```

The table of contents is built from headings level 2 through 6 and rendered by the theme. Override an ID with an attribute:

```markdown
## Custom heading {#install-binary}
```

## Attributes

Standard attribute syntax works on headings, links, images, and inline elements:

```markdown
## Notes {#notes .callout}

[Read the guide](/docs/getting-started.html){#start .btn}

![Diagram](diagram.png){.rounded width=640}
```

## Code blocks

Fenced code blocks are highlighted with Chroma and wrapped in a header bar with a language label and copy button.

````markdown
```go {title="main.go"}
package main
```
````

- `title="..."` adds a filename or label.
- `.nolang` or `.hide-lang` hides the language label.

````markdown
```bash {.nolang}
kosh build
```
````

## Callouts and admonitions

Use the shortcode:

```markdown
{{< callout type="tip" title="Shortcut" >}}
Skip to [Install](#install) if the toolchain is already set up.
{{< /callout >}}
```

Types are `note`, `info`, `tip`, `warning`, and `danger`.

The block syntax is equivalent:

```markdown
:::note Read this first
Callout bodies are rendered as Markdown.
:::
```

The text after the type becomes the title.

## Shortcodes

Shortcodes use `{{< name args >}}` and can be paired with a closing tag.

| Shortcode | Arguments | Output |
|---|---|---|
| `callout` | `type`, `title` | Styled callout box. |
| `details` | `summary` | Collapsible section. |
| `figure` | `src`, `alt`, `caption`, `size`, `width`, `height`, `class` | `<figure>` with optional caption. |
| `youtube` | `id` | Responsive embedded video. |

```markdown
{{< details summary="How does the cache work?" >}}
Parsed content and SSR output are stored in BoltDB under `.kosh-cache`.
{{< /details >}}

{{< figure src="/static/images/build.webp" alt="Build output" caption="A finished build" size="720px" >}}

{{< youtube id="dQw4w9WgXcQ" >}}
```

Themes can add their own shortcodes in `templates/shortcodes/<name>.html`. See [Themes](/docs/themes.html).

## Math

LaTeX is rendered at build time to MathML. No client-side math library ships with the page.

```markdown
Inline: $E = mc^2$

$$
\int_{a}^{b} f(x)\,dx
$$
```

Rendered output is cached by content hash, so editing unrelated text does not re-render a formula.

## Diagrams

Fenced `d2` and `mermaid` blocks are compiled to SVG during the build.

````markdown
```d2
direction: right
Browser -> Server: HTTP
Server -> Database: query
```
````

````markdown
```mermaid
flowchart LR
  A[Markdown] --> B[Parser] --> C[HTML]
```
````

D2 renders a light and a dark SVG so the theme toggle swaps them with CSS. Diagram settings live under `d2` in `kosh.yaml`; Mermaid can be disabled with `mermaid.enabled: false`. See [Configuration](/docs/configuration.html).

## Images

- Images alone in a paragraph are wrapped in `<figure>` and use the alt text as the caption.
- All images except the site logo get `loading="lazy"` and `decoding="async"`.
- Eligible local images (`.png`, `.jpg`, `.jpeg`) are converted to WebP in the output, and links to them are rewritten.
- The build warns when an `<img>` has no alt text.

```markdown
![System architecture](architecture.png)
```

Alt text of `image` (or empty) is treated as decorative and does not become a caption.

## Links

Kosh normalizes links at render time:

- Internal `.md` links are rewritten to `.html` and lowercased: `[Setup](setup.md)` → `setup.html`.
- External links get `target="_blank"` and `rel="noopener noreferrer"`.
- `baseURL` and relative prefixes are applied so subpath deployments keep working.

## Raw HTML

HTML in Markdown passes through. Scripts are still subject to the Content Security Policy described in [Deployment](/docs/deployment.html).

## Accessibility checks

During rendering, Kosh scans the generated HTML for images without alt text and reports warnings in the build log and the dev HUD. Fixing them before publishing is strongly recommended.
