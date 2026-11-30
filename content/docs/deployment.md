---
title: "Deployment"
weight: 80
description: "Base URLs, generator output, caching, and CI."
---

`kosh build` writes a self-contained static site to `outputDir` (default `public/`). Any static host can serve it: GitHub Pages, Netlify, Cloudflare Pages, S3, or nginx.

## Base URL

`baseURL` tells Kosh where the site will live. It affects canonical URLs, sitemaps, social cards, and search index paths.

```yaml
# Domain root
baseURL: "https://example.com"

# Subpath
baseURL: "https://example.com/docs/"

# No absolute URL (relative links, local preview)
baseURL: ""
```

You can override it per build:

```bash
kosh build --baseurl "https://example.com/docs/"
```

For a subpath deployment, leave `contentPrefix` alone and set only `baseURL`. Kosh applies the prefix to internal links and assets through `relativize`.

## Output

A build with all generators enabled produces:

```text
public/
├── index.html
├── .nojekyll
├── 404.html
├── rss.xml
├── search.bin
├── manifest.json
├── sw.js
├── sitemap/
│   └── sitemap.xml
├── graph.html
├── graph.json
├── static/
│   ├── css/           # hashed bundles plus source names
│   ├── js/
│   ├── wasm/
│   └── images/
│       ├── icon-192.png
│       ├── icon-512.png
│       └── cards/     # generated social cards
└── ...pages
```

`.nojekyll` is always written so GitHub Pages serves files and directories that start with an underscore.

## Generator flags

```yaml
features:
  useRawMarkdown: false
  generators:
    isSitemapEnabled: true
    isRSSEnabled: true
    graph:
      isEnabled: true
    search:
      isEnabled: true
```

| Output | Controlled by |
|---|---|
| `sitemap/sitemap.xml` | `isSitemapEnabled` |
| `rss.xml` | `isRSSEnabled` |
| `manifest.json`, `sw.js`, icons | Always generated |
| `graph.html`, `graph.json` | `graph.isEnabled` |
| `search.bin`, WASM runtime | `search.isEnabled` |
| Social cards | Always generated per page; style with `socialCards` |
| Raw `.md` copies | `useRawMarkdown` |

The sitemap and social cards need an absolute `baseURL` to emit correct URLs.

## PWA icons

Kosh generates `icon-192.png` and `icon-512.png` from the configured `logo`. To supply your own:

```yaml
logo: "static/images/logo.png"
icon192: "static/images/icon-192.png"
icon512: "static/images/icon-512.png"
```

Both icons are kept as PNG even when `shouldCompressImages` is on.

## Caching headers

Hashed assets under `static/css/` and `static/js/` are content-addressed and can be cached forever:

```text
Cache-Control: public, max-age=31536000, immutable
```

Serve HTML, `search.bin`, and `manifest.json` with a short lifetime or revalidation so deploys take effect immediately:

```text
Cache-Control: public, max-age=0, must-revalidate
```

Service workers add their own cache. When testing a PWA deploy, use a hard reload or unregister the old worker.

## GitHub Pages

```yaml
name: Deploy

on:
  push:
    branches: [main]

permissions:
  contents: read
  pages: write
  id-token: write

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.27"
      - run: CGO_ENABLED=1 go install github.com/Kush-Singh-26/kosh/cmd/kosh@latest
      - run: kosh build --baseurl "https://${{ github.repository_owner }}.github.io/${{ github.event.repository.name }}/"
      - uses: actions/upload-pages-artifact@v3
        with:
          path: public
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment:
      name: github-pages
    steps:
      - uses: actions/deploy-pages@v4
```

For a user site (`owner.github.io`), use `--baseurl "https://owner.github.io/"` instead.

## Content security policy

Kosh emits a restrictive CSP by default:

```text
default-src 'self'; img-src 'self' data:; script-src 'self' 'unsafe-inline' 'unsafe-eval';
style-src 'self' 'unsafe-inline' https://fonts.googleapis.com;
font-src 'self' data: https://fonts.gstatic.com; connect-src 'self'; object-src 'none';
base-uri 'self'; worker-src 'self'; manifest-src 'self';
```

Add origins for runtime APIs or remote search indices:

```yaml
csp:
  extraConnectSrc:
    - "https://api.example.com"
```

Third-party scripts, fonts, or images need the corresponding directive extended. If a theme loads remote assets, update the CSP or self-host the assets.

## Deploying drafts

Drafts are excluded unless `--drafts` is passed:

```bash
kosh build --drafts
```

Do not pass it in production unless the drafts are meant to be public.

## Previewing the build

Serve the built output without rebuilding:

```bash
kosh serve
```

This is useful for checking a production build with the final `baseURL` and asset hashes.
