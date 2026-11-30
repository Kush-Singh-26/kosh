---
title: "Troubleshooting"
weight: 120
description: "Common build, asset, search, and deployment failures."
---

Start with debug output and a health check:

```bash
kosh build --debug --phase-timings
kosh cache stats
kosh cache verify
```

## The build fails immediately

| Symptom | Cause | Fix |
|---|---|---|
| `failed to read layout template` | The theme directory is wrong or missing `layout.html`. | Check `themeDir` and `theme` in `kosh.yaml`; confirm `themes/<theme>/templates/layout.html` exists. |
| `Failed to parse kosh.yaml` | YAML syntax error. | Validate the file; check indentation and quoting. |
| Build lock held | Another build or dev server is running. | Stop it, or use `--force-lock` if you are sure. |
| CGO/native renderer error | Built without CGO. | Rebuild with `CGO_ENABLED=1`. |

Run `kosh --help` or `kosh <command> --help` to confirm flag names.

## CSS or JS changes do not appear

The dev server rebuilds assets and re-renders HTML when a CSS or JS file changes. If the browser still shows old styles:

1. Hard reload (the service worker may be serving a cached bundle).
2. Confirm the HTML references a hashed file, e.g. `layout.<hash>.css`.
3. Run `kosh clean` and reload.

If the HTML hash and the file on disk disagree after a production build, clear the cache:

```bash
kosh clean --cache
```

## Search returns nothing

Check in order:

1. `features.generators.search.isEnabled` is `true`.
2. `search.bin` exists in the output root.
3. `static/wasm/search.wasm` and `static/wasm/wasm_exec.js` exist.
4. The host serves `.wasm` as `application/wasm`. Most static hosts do; misconfigured nginx often does not.
5. The browser console does not report a CSP block on `connect-src`.
6. A schema mismatch is not reported. If it is, rebuild the runtime (developers) and run `kosh clean --cache`.

With a subpath deployment, `baseURL` must match the deployed path or the index request goes to the wrong URL.

## Drafts are missing

Drafts are excluded by default. Use:

```bash
kosh build --drafts
kosh serve --dev --drafts
```

Confirm the file has `draft: true` and not a typo such as `Draft:`.

## Images are not converted to WebP

Kosh converts `.png`, `.jpg`, and `.jpeg` when `shouldCompressImages` is `true`. Exceptions:

- `icon-192.png` and `icon-512.png` are always kept as PNG.
- Files that already have a WebP sibling are left alone.
- Images above the configured size limit are skipped.

If conversion fails, `--debug` reports the file and error. Corrupt or zero-byte source images are a common cause.

## Links break under a subpath

Set `baseURL` to the deployed path:

```yaml
baseURL: "https://example.com/docs/"
```

or override it at build time:

```bash
kosh build --baseurl "https://example.com/docs/"
```

Symptom of a missing base URL: links work locally but point at `/docs/getting-started.html` on a site deployed at `/docs/` when they should be relative to it.

## Social cards or the sitemap contain wrong URLs

Both use `baseURL`. An empty `baseURL` produces root-relative or localhost URLs. Set the production URL before building.

## Source files changed after a build

Kosh never writes to `content/`, `static/`, or theme directories. If source files change:

- Check for external tools syncing or formatting the directory.
- Check for old hard links left by a previous tool version (`ls -li` shows shared inodes).
- Verify the build was run from the project root that contains `kosh.yaml`.

## The dev server port is in use

```bash
kosh serve --dev --port 3000
```

The default is `2604`. The HUD is served at `/_kosh` on the same port.

## Cache looks corrupt

```bash
kosh cache verify
kosh cache clear
kosh clean --cache
```

Clearing the cache is always safe; it only costs a slower next build.

## Math or diagrams do not render

- Math uses `$...$` and `$$...$$`; diagrams require fenced blocks tagged `d2` or `mermaid`.
- Diagram rendering can be disabled: check `mermaid.enabled` and the `d2` block in `kosh.yaml`.
- Changing a `d2` setting invalidates diagram caches on the next build. If output still looks stale, run `kosh clean --cache`.
- A broken diagram source fails that block; `--debug` reports the renderer error.

## PWA serves an old version

Service workers cache aggressively. In the browser:

1. Unregister the site's service worker.
2. Hard reload.
3. Clear site data if the manifest or icons are stale.

Deploys should serve `sw.js` and `manifest.json` with revalidation, not long-lived caching.

## Builds are slower than expected

- Check whether `content/` contains generated files that change every build; changing hashes defeat caching.
- Use `--phase-timings` to find the dominant phase.
- Cold builds are dominated by image work; warm builds by parsing.
- Keep `imageWorkers` at `8` unless you have benchmarked a different value.

See [Build & Cache](/docs/performance.html) for the full tuning guide.
