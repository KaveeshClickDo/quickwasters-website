# quickwasters-website

The public website of Quick Wasters (quickwasters.co.uk): plain HTML pages served by nginx, with one shared header
and footer. Forms, the blog, redirects, `sitemap.xml`, `robots.txt` and `llms.txt` come from the CMS
(`quickwasters-cms`), which nginx sits in front of.

## Run it
Needs Docker.

```
docker compose up
```

Then open http://localhost:8080 (it answers on this PC only). The pages, header and footer work on their own.

The blog, forms and redirects come from the CMS, as they will on the server. nginx sends everything under `/api/`,
and every address it has no file for, to the CMS on port 8090. Start the CMS in `quickwasters-cms` with
`go run ./tools/dev` (its README has the details); then the sample blog is at http://localhost:8080/blog/ with the
shared header and footer. Without the CMS, those addresses show a "back in a moment" page (503).

The server runs the same `nginx/site.conf`, with the CMS at 127.0.0.1:8090. Here nginx runs in Docker and reaches the
CMS through `host.docker.internal` (`nginx/cms-upstream.dev.conf`), which Docker Desktop passes to the CMS on this PC
(tested on Windows). On Linux, Docker reaches the PC at another address, where the CMS doesn't listen, so running the
two together isn't set up for Linux yet.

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
| `internal/nginxtest/` | Tests on `nginx/site.conf`: nginx in Docker, in front of a stand-in for the CMS |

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
go test ./...                # the clean-up rules and site/
go test -tags=nginx ./...    # the same, and nginx/site.conf in Docker (needs Docker)
```

The first checks the rules, and checks `site/`: every page has its two include lines, nothing still calls WordPress,
every form posts to the CMS, and every file a page names is there.

With `-tags=nginx`, the tests also run `nginx/site.conf` in Docker, with the nginx image named in `compose.yaml`, in
front of a stand-in for the CMS (`internal/nginxtest/testdata/cms-stand-in.conf`). They check:
- that the pages and the CMS's pages get the shared parts;
- that redirects and the CMS's own answers pass through as they are;
- what the CMS is sent: the address, Host with its port, the visitor's address, and no compression;
- the size limits for forms and pages;
- the "back in a moment" page when the CMS doesn't answer.

CI (`.github/workflows/ci.yml`) runs both, and also a secret scan of every commit (gitleaks), gofmt, go vet,
staticcheck, govulncheck and `nginx -t`.

This repo is public, so the clean-up script also blanks API keys that the export has in its pages' scripts. The
home page's video strip had one, for the YouTube API. Until the CMS fetches the videos itself, the strip shows its own
"could not load" message.

## Rules
- Plain HTML, CSS and JavaScript (HTMX for forms). No frameworks and no npm packages.
- Scripts are Go, so they run on Windows, macOS and Linux.
- No secrets in git, and no customer data anywhere in this repo.
