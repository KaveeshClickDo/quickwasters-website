# quickwasters-website

The public website of Quick Wasters (quickwasters.co.uk): plain HTML pages served by nginx, with one shared header
and footer. Forms, the blog, redirects, `sitemap.xml`, `robots.txt` and `llms.txt` come from the CMS
(`quickwasters-cms`), which nginx sits in front of.

## Run it
Needs Docker.

```
docker compose up
```

Then open http://localhost:8080. The pages, header and footer work on their own. The blog, forms and redirects also
need the CMS running on this PC on port 8090; without it those addresses show a "back in a moment" page (503).

## Folders
| Folder | What it is |
|---|---|
| `site/` | Everything nginx serves: one folder per page (`/house-clearance/` is `site/house-clearance/index.html`), the shared parts, and the images, stylesheets and scripts the pages use, at their old addresses (`/wp-content/…`) |
| `site/parts/` | The shared parts: `header.html` (top bar, logo, phone numbers, menu, quote pop-up) and `footer.html` (footer and the theme's scripts) |
| `site/assets/` | Our own CSS and JavaScript |
| `site/errors/` | Pages nginx shows itself (the CMS isn't answering) |
| `nginx/` | `site.conf`, the server config used both here and on the server; `cms-upstream.dev.conf` says where the CMS is in development |
| `cmd/cleanup/` | The clean-up script that makes `site/` from the WordPress export |
| `internal/cleanup/` | Its rules |
| `internal/htmlscan/` | A small HTML scanner, so the script changes only what a rule touches |
| `internal/sitecheck/` | Tests on `site/` itself |

## Shared header and footer
Every page has two lines where its header and footer used to be:

```html
<!--# include virtual="/parts/header.html" -->
…the page…
<!--# include virtual="/parts/footer.html" -->
```

nginx replaces each line with the part as it sends the page (server-side includes, SSI), so visitors and search
engines get the whole page. Change the menu, a phone number or the footer once in `site/parts/`, and every page and
blog post has it. `/parts/` can't be opened directly. The menu highlight for the current page is added by
`site/assets/js/menu-current.js`.

## The clean-up script
The pages come from the static export of the old WordPress site. The script cuts each page's own header and footer
out and puts the include lines in, removes WordPress code (plugin scripts, back-end calls, tokens, tracking that ran
without consent), points forms at the CMS (`/api/forms/…`), makes the site's own addresses start with `/`, writes
phone and WhatsApp links one way, and copies the files the pages use.

```
go run ./cmd/cleanup -from EXPORT_FOLDER -extra EXTRA_FOLDER -pages home,house-clearance,contact-us -report out/cleanup-report.md
```

`-from` is the folder of the static export, and `-extra` names folders with files the export lacks (both are kept
outside this repo). Leave out `-pages` to do every page. The report lists what each
rule did and anything left to fix by hand.

Until the content freeze, change pages by adding a rule to `internal/cleanup`, not by editing `site/` by hand, so
the script can run again on a fresh export. After launch the files are edited directly.

## Checks
```
go test ./...
```

checks the rules, and checks `site/`: every page has its two include lines, nothing still calls WordPress, every form
posts to the CMS, and every file a page names is there. CI (`.github/workflows/ci.yml`) also runs a secret scan of
every commit (gitleaks), gofmt, go vet, staticcheck, govulncheck and `nginx -t`.

This repo is public, so the clean-up script also blanks API keys that the export has in its pages' scripts. The
home page's video strip had one, for the YouTube API. Until the CMS fetches the videos itself, the strip shows its own
"could not load" message.

## Rules
- Plain HTML, CSS and JavaScript (HTMX for forms). No frameworks and no npm packages.
- Scripts are Go, so they run on Windows, macOS and Linux.
- No secrets in git, and no customer data anywhere in this repo.
