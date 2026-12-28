# whichport website

The landing page for [whichport](https://github.com/bograh/whichport), built with [Astro](https://astro.build).

```sh
npm install
npm run dev       # http://localhost:4321/whichport/
npm run build     # static site in dist/
npm run preview   # serve the build
```

Needs Node 22.12 or later.

## Where things live

| Path | What |
| --- | --- |
| `src/pages/index.astro` | The page and its section styles |
| `src/components/Terminal.astro` | Interactive replica of the TUI |
| `src/components/Lookup.astro` | "What usually lives on port …" lookup |
| `src/components/InstallTabs.astro` | Install command switcher with copy button |
| `src/data/site.ts` | Install commands, categories, demo rows, CLI flags, keys, requirements |
| `src/data/ports.ts` | Well-known ports, generated from `internal/scanner/classify.go` |

The page shows the latest release tag, read at build time from GitHub. If the build runs offline, the tag is left out.

Keep `src/data/site.ts` in step with the CLI. Categories, colours, flags, keys and the requirements table mirror `internal/ui`, `main.go` and the repo README.

## Deploying

Pushing changes under `web/` to `main` deploys the site to GitHub Pages at https://bograh.github.io/whichport/ (`.github/workflows/pages.yml`). It also redeploys after each release, so the version shown stays current.
