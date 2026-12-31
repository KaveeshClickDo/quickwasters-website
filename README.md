# quickwasters-website

The public website of Quick Wasters (quickwasters.co.uk): plain HTML pages served by nginx, with one shared header
and footer. Forms, the blog, redirects, the blog's sitemap and `robots.txt` come from the CMS (`quickwasters-cms`),
which nginx sits in front of; the sitemap of the pages and `llms.txt` are written here (below). The images in the blog posts moved
from WordPress keep their old addresses and are served from `site/` with the pages' own files.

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

nginx answers some of WordPress's old addresses itself (`nginx/site.conf`):
- `/wp-admin/`, `/wp-login.php`, `/xmlrpc.php` and `/wp-json/`, which bots try all day, are a 404, and so is
  any file under `/wp-content/` or `/wp-includes/` that the site doesn't have. None of these reach the CMS.
- The home page's address with a WordPress ID (`/?p=12`, `/?page_id=7`, `/?cat=3`, `/?attachment_id=5`) goes
  to the CMS, which sends it on to the item. Any other query, such as a search, gets the home page.

The server runs the same `nginx/site.conf`, with the CMS at 127.0.0.1:8090. Here nginx runs in Docker and reaches the
CMS through `host.docker.internal` (`nginx/cms-upstream.dev.conf`), which Docker Desktop passes to the CMS on this PC
(tested on Windows). On Linux, Docker reaches the PC at another address, where the CMS doesn't listen, so running the
two together isn't set up for Linux yet.

## Folders
| Folder | What it is |
|---|---|
| `site/` | Everything nginx serves: one folder per page (`/house-clearance/` is `site/house-clearance/index.html`), the shared parts, and the images, stylesheets and scripts the pages and blog posts use, at their old addresses (`/wp-content/…`) |
| `site/parts/` | The shared parts, written by hand: `header.html` (the cookie banner, logo, phone numbers, menu) and `footer.html` (footer and the phone bar) in the new design, and `schema.html` (the business and the website as structured data); and for the pages the CMS draws, `head.html`, `blog-quote.html` and `blog-sidebar.html` (below) |
| `site/assets/` | Our own CSS and JavaScript (`css/blog.css` is the blog's), and in `vendor/` the site's copies of the fonts and files its pages used to load from other sites |
| `site/errors/` | What nginx sends itself: when the CMS isn't answering, a "back in a moment" page and a saved copy of `robots.txt`; and for a form too big to take (over 30 MB), a page that says so |
| `nginx/` | `site.conf`, the server config used both here and on the server; `cms-upstream.dev.conf` says where the CMS is in development |
| `cmd/cleanup/` | The clean-up script that makes `site/` from the WordPress export |
| `cmd/selfhost/` | Saves the copies in `site/assets/vendor/` |
| `cmd/versions/` | Writes each of the site's own stylesheets' and scripts' version into the links that load them (below) |
| `internal/cleanup/` | Its rules, and `blog-files.txt`, the files the blog posts use |
| `cmd/sitemap/`, `internal/sitemap/` | Writes the sitemaps (below); `internal/sitemap/dates.csv` keeps when each page last changed |
| `internal/htmlscan/` | A small HTML scanner, so the script changes only what a rule touches |
| `internal/sitecheck/` | Tests on `site/` itself |
| `internal/nginxtest/` | Tests on `nginx/site.conf`: nginx in Docker, in front of a stand-in for the CMS |
| `cmd/releasehash/`, `internal/release/` | The fingerprint of a release's files, made here and on the server, that a deploy checks before a release goes on (below) |

## Shared header and footer
Every page has two lines where its header and footer used to be, around its own content:

```html
<!--# include virtual="/parts/header.html" -->
<main id="qw-main">…the page…</main>
<!--# include virtual="/parts/footer.html" -->
```

nginx replaces each line with the part as it sends the page (server-side includes, SSI), so visitors and search
engines get the whole page. Change the menu, a phone number or the footer once in `site/parts/`, and every page and
blog post has it. `/parts/` can't be opened directly.

The header and footer are the new design's, in plain HTML. The menu's dropdowns are `<details>` elements, so they
open without JavaScript; `site/assets/js/qw-header.js` adds the rest (one open at a time, opening on hover, closing
on Esc, marking the current page). Their styles are `site/assets/css/qw-parts.css`, on `qw-` classes only, and
every page links it last in its head, after the old pages' stylesheets, so the parts look the same on every page. The
home page is the new design's own (`site/index.html`, with `qw-base.css`, `qw-home.css` and `qw-home.js`): its
sections, styles and pictures, with the class names given the `qw-` prefix and the wording fitted to the site's facts
(the live site's starting prices, real reviews, the site's addresses). The design's text is Open Sans and its headings Anton, self-hosted;
the footer's wordmark is Roboto. The other pages keep their content and look until they're rebuilt too.

A third line in each page's `<head>` includes `parts/schema.html`: the business and the website as structured data
(JSON-LD), described once. Each page's own structured data (the page, its breadcrumbs, its FAQs, and the service it
offers) points to them by their ids, `https://www.quickwasters.co.uk/#organization` and `…/#website`. The
clean-up script doesn't write this part: edit it by hand.

The pages the CMS draws (the blog, the gallery, its 404 page and its form replies) are in the new design (its blog pages). They
include the same three parts, and four more written for them, since they have no head of their own:
- `head.html`, in their `<head>`: the new design's fonts and styles at the same addresses as the pages', so a
  browser that has seen a page has them already, the text font's file preloaded as the home page does (without it the
  cookie banner grew a line when the font arrived, and the page moved), `assets/css/blog.css`, the blog's own styles (ported from the
  design's blog pages, with WordPress's image placement classes and the quote box) and the gallery's (`.qw-gallery-*`:
  each job a card with its before and after photos side by side in one 4:3 frame), and `assets/js/qw-blog.js`,
  which shows a post's "copy link" button and the back-to-top button;
- `blog-banner.html`: the banner's photo, at three widths (`assets/img/blog/`);
- `blog-quote.html`: the quote box under every post (same-day rubbish clearance from £60), which links to `/quote-price/`;
- `blog-sidebar.html`: the quote card in the blog's sidebar.

The CMS writes each page's title, description and structured data itself. The clean-up script copies the files these
parts name, and the tests check that `head.html` loads only stylesheets and scripts the page files load too (but
the blog's own). A new stylesheet for the pages needs adding to `head.html` as well, if the header, footer or blog
uses it.

## The availability bar
The header part has one more include, straight after its skip link:

```html
<!--# block name="qw-no-bar" --><!--# endblock --><!--# include virtual="/parts/availability.html" stub="qw-no-bar" -->
```

It's the availability bar: a line such as "Next slot: today 2pm to 4pm" above the header's card, which the office puts
up in the CMS's admin until a time they choose. nginx asks the CMS for `/parts/availability.html` with each page
(`nginx/site.conf`). The CMS answers the line while the bar is up and nothing otherwise, so the bar goes by itself at
its end. When the CMS has no bar, fails, doesn't know the address yet or doesn't answer within a second, nginx answers
nothing and the include writes its empty stub: the page is as it was, never with an error page in its header. Like
the other parts, the address can't be opened on its own. Its look is `.qw-availability` in `qw-parts.css`: as wide as
the card, white on the dark green (5.4:1). On the home page, where the header floats over the hero, the bar moves the
card down by its height, and the hero's heading keeps its place.

## The clean-up script
The pages come from the static export of the old WordPress site. The script cuts the theme's header and footer out
of each page and puts the include lines in (the page's own styles from the top of its body and the theme's scripts
after its footer stay; the theme header's files, its quote pop-up's stylesheets and an unused AOS go), links the
parts' stylesheets last in the head, removes WordPress code (plugin scripts, back-end calls, tokens, tracking that ran
without consent), points forms at the CMS (`/api/forms/…`) with its spam checks (a time stamp the CMS signs, which nginx writes into
each form as it sends the page, and a hidden field people leave empty), makes the site's own addresses start with `/` (links to
old addresses go straight to where they redirect), writes phone and WhatsApp links one way and the numbers
in the text in the usual UK format ("020 3538 0765", "0800 567 7755", "07554 002511"), spells the brand "Quick
Wasters" (addresses, handles and the Google reviews widget, which shows customers' own words, keep "Quickwasters"),
keeps the live site's prices, which say "starting from" (only old prices the theme left in a comment, which never
showed, go; the prices page's table of loads gets "Starting from" before each price, as the other pages say it), writes a spaced hyphen for
the long dash "—" (in the text, descriptions and structured data alike), points the fonts, styles and
image the pages took from other sites at the site's own copies, and copies the files the pages and the blog posts
use. On the way, copied stylesheets get the site's own addresses in place of the live site's or another site's, one
theme script loses a call to a library no page loads (AOS), and two set the old quote pop-up's button handlers only
when it's there (it went with the theme's header).

It also fixes faults the pages have on the live site: the privacy page's side menu, tabs whose scripts are missing,
links to its sections (which all stay shown); image tags with no address go; the pictures that had no words get them
(`altTexts` in `internal/cleanup/alttext.go`: a few plain words for what each shows, and alt="" for an icon beside
words that say the same, which screen readers then pass over); and two spelling mistakes are fixed ("Get a Quate" on
the phone postcode button, and "Rubish"). The pages rebuilt by hand carry their pictures' words themselves.

And it mends markup the export got wrong, which browsers mend in their own way (`markup` in
`internal/cleanup/markup.go`), so a page says what a browser builds from it: end tags that close nothing go (five, such
as a stray `</b>` on four area pages and a `</title>` closing a paragraph on the privacy page); empty `id`, `colspan`
and `rowspan` attributes go (the old table widget wrote thousands, and none is valid); the FAQ accordions' links name
their panels as the panels' IDs are written (with a capital C, as their `data-target` was); the one link to nowhere
(`href=""` round an icon) stops being a link; and a field named only by its placeholder gets the placeholder as its
`aria-label`, which screen readers announce (the area pages' postcode boxes, the privacy page's request form).

It also fixes what search engines and share previews read wrong. Titles, descriptions and text stay as they are,
apart from the brand's spelling and the description of the one page that had none:
- `lang="en-GB"`, and share tags for a website's page (`og:type` website, `og:locale` en_GB), not an article;
- a share picture, which a link's preview shows: a page with none of its own gets the home page's
  (`SharePicture` in `internal/cleanup/seo.go`), with `twitter:image`, until the business sends a share photo for
  the whole site. The pages rebuilt by hand that have none name it too;
- a description for the privacy page, which had none, in its own words (`descriptions` in
  `internal/cleanup/seo.go`), as the description tag, `og:description` and `twitter:description`;
- the prices, contact and privacy pages may be indexed: the export marked them noindex;
- one H1 on every page: where a page had none, its main heading (most often its first H2) becomes the H1, and a
  repeated H1 becomes an H2;
- the H1 shown at every screen size, once: the old theme hid the banner's title on phones and showed a copy below the
  postcode box. The copy goes, and on phones the banner's title sits just under its picture, in the copy's band
  (`old-pages.css`); a page whose only title was the phone copy shows it at every size;
- the structured data: each page's graph loses the business and the website (the schema part has them), its
  addresses become the live ones, its language is en-GB, and a page that offers a service gets a Service node;
- FAQ markup that says other things than its page shows takes the page's words (`faqFixes` in
  `internal/cleanup/faq.go`): two of /harrow/'s answers had an older wording, and
  /small-business-waste-collection/ marked up one of its ten questions. Only those answers, or the list, change.

```
go run ./cmd/cleanup -from EXPORT_FOLDER -saved SAVED_PAGES -extra EXTRA_FOLDER -report out/cleanup-report.md
```

`-from` is the folder of the static export. `-saved` is a folder of pages saved from the live site, for the 12 pages
the export lacks (`camden.html`, … listed in `internal/cleanup/files.go`); they are the live HTML, and the same rules
clean them. `-extra` names folders with files the export lacks. All three are kept outside this repo. Add
`-pages home,house-clearance` to write only some pages. The report lists what each rule did and anything left to
fix by hand.

Until the content freeze, change pages by adding a rule to `internal/cleanup`, not by editing `site/` by hand, so
the script can run again on a fresh export. After launch the files are edited directly.

The blog posts were moved into the CMS, which draws them, but the images in their text, their covers and the files
their text links to keep their old addresses (`/wp-content/uploads/…`). nginx serves them from `site/`, like the
pages' own files. `internal/cleanup/blog-files.txt` lists them (made from the same export of the blog as the CMS
import), and the script copies them from the source folders with the pages' files. Images added to posts in the
CMS are stored by the CMS, not here.

Most covers also have two smaller copies next to them, `<cover>.w640.webp` and `<cover>.w1080.webp`, which the
blog's cards and sidebar load instead of the cover in full (a post's own page keeps the cover). They were made once by
the CMS (`go run ./tools/cover-copies -site ../quickwasters-website/site`, with its own WebP encoder, named as it names
the variants of what it stores), which offers them while both are there. A cover that's smaller than its copies would
be (a small JPEG already) has none. The checks count the copies as used, and check that they come in pairs, as WebP
files smaller than their cover.

## Files from other sites
The pages used to load their fonts from Google Fonts and Bunny Fonts, animate.css from cdnjs, and one icon from
Flaticon. The site now has its own copies under `site/assets/vendor/`, and the clean-up points the pages, and the
theme stylesheet that imported a font, at them, so a visit asks no other site for them. The list is `SelfHosted` in
`internal/cleanup/selfhost.go`; to refresh the copies, or after changing the list:

```
go run ./cmd/selfhost
```

It saves each font stylesheet as the service sends it to a current browser (WOFF2 files, split by alphabet so a
browser fetches only what a page's text needs), with the font files' addresses changed to the copies.

| Copy | From | Licence |
|---|---|---|
| `fonts/`: Open Sans, Oswald, Raleway, Karla, Poppins, Roboto and Anton | Google Fonts; Roboto also from Bunny Fonts | SIL Open Font License 1.1 |
| `animate.css/4.1.1/` | cdnjs | MIT (Animate.css) |

Still from other sites, on purpose: YouTube videos and the map on the contact page (each in a frame), reviewers'
photos in the reviews widget, and, once a visitor agrees, the tracking tags (below).

## Cookie choices and tracking
The live site's tracking tags come back with the same IDs, but only after the visitor agrees. UK law (PECR, as the
Data (Use and Access) Act 2025 changed it from 5 February 2026) needs consent for advertising tags. Statistics may
be counted without asking only if they're used for nothing else, which Google Analytics' own settings decide, so
the site asks for every tag.

- The banner is the first thing in the header part, so every page and blog page has it, before the skip link. It
  offers "Accept all" and "Reject all", which look the same, and "Choose cookies": statistics and advertising as
  separate choices, both off. "Cookie Settings" in the footer opens it again.
- `site/assets/js/qw-consent.js` keeps the choice in one cookie, `qw_consent` (such as `1.s1.a0`: the version, then
  statistics and advertising), for 180 days, and loads the chosen tags. Statistics loads Google Analytics 4 and Clicky;
  advertising loads the Facebook Pixel and lets Google's advertising features run (Google's consent mode: with
  statistics alone, GA4 runs with them off). Nothing is set before a choice. Turning a kind off removes its tags'
  cookies, and the page starts again if one of its tags was running. Raise `VERSION` in the script when the tags
  change, so every visitor is asked again.
- The tags' IDs are on the banner, one attribute each (`data-ga4`, `data-clicky`, `data-pixel`); taking an attribute
  out drops its tag. They aren't secrets: every visitor's browser gets them. The script is the one place the tags'
  addresses are written.
- The tags load only where the server turns them on. The banner's `data-tags` is an SSI line (`cleanup.TagsSwitch`)
  that nginx fills in: "on" where the server's config sets `$qw_tags`, "off" everywhere else. Only the real site's config
  sets it (`serverconf.TagsOn`): a deploy with `SITE_GUARD=0`, the same setting that leaves out the test site's password
  and noindex header (below). So at launch one setting changes all three. The test site and this PC say off, and there
  the script only writes in the browser console what a choice would have loaded.

## Versions of the site's own stylesheets and scripts
nginx lets browsers keep stylesheets, scripts and pictures for a week. So that a changed file still reaches every
browser at once, each link to one of the site's own stylesheets or scripts (under `/assets/`) carries a version taken
from the file's content: `/assets/css/qw-home.css?v=1545f32c`. A changed file gets a new address; an unchanged one
stays cached. After changing a file under `site/assets/`, run:

```
go run ./cmd/versions
```

The clean-up script runs it too, and a site check fails until every version is the file's current one.

## Sitemaps
`/sitemap.xml` is an index of two sitemaps: `/sitemap-pages.xml`, the pages here, and `/sitemap-blog.xml`, the blog,
which the CMS serves. After changing pages, run:

```
go run ./cmd/sitemap
```

It writes both files here and `internal/sitemap/dates.csv`. The pages' sitemap lists every page that search engines
may index: a page marked noindex, or whose canonical address is another page's, is left out. Each page is dated by
when its content last changed. The tool keeps a fingerprint of each page's title and visible text, and moves a
page's date only when that changes, so a clean-up that rewrites the markup moves no dates. The dates started from the
old site's (`-seed`, once). The tests fail while the files are out of date.

nginx asks the CMS for `robots.txt`; when the CMS fails or doesn't answer, it sends the copy in `site/errors/`, since
crawlers read a robots.txt that fails as "disallow everything". Keep the copy the same as the CMS's.

`site/llms.txt` (llmstxt.org) is written by hand: the business's facts as the pages state them, and a link to every
page in the sitemap but the home page and the privacy policy, and to the blog. Change it with the pages it lists; the
tests fail when a page is missing from it or it links an address that isn't a page.

## Deploying to the server
`deploy/deploy.sh` puts a commit of the site on the server, from this PC (Git Bash, with git, Go and ssh):

```
deploy/deploy.sh --dry-run          # make the server's config and print what would run; nothing changes
deploy/deploy.sh                    # deploy origin/main
deploy/deploy.sh <commit>           # deploy another commit
deploy/deploy.sh --upload           # send the release's files from this PC, not from GitHub (below)
deploy/deploy.sh --rollback         # go back to the release before
```

Its settings are in `deploy/deploy.env`, which git leaves out (`deploy.env.example` lists them): the SSH login,
the site's address, whether the test site's guard is on, and the test password for the checks. No address is in the
repo. Each deploy is a new release folder on the server (`/srv/qw/website/releases/`), with `site/`, `nginx/` and
`server.conf`, the config `cmd/serverconf` makes from `nginx/site.conf`: the same server block on 443 with the
site's certificate, its name, the release's files, and for a test site the guard, or for the real site the line that
turns the tracking tags on (above). nginx's
`/etc/nginx/conf.d/20-qw-site.conf` links to `current/server.conf`, so files and config change together. The
`current` link moves only once nginx accepts the config; after the reload the site is checked through https on the
server (the guard, the pages, and the cookie banner's switch saying off on a test site and on on the real one), and
if a check fails the release before comes back. The last 5 releases are kept.

The release's files (about 250 MB) don't cross this PC's connection. The server downloads the commit's archive from
GitHub, where the repo is public, and the release goes on only if the fingerprint of what it downloaded is the same
as `git archive`'s here: `cmd/releasehash` makes it here, `internal/release` holds the commands the server runs, and
a test checks that the two give the same value for the same files. If GitHub can't give the server the commit (one
that isn't pushed, a remote that isn't on GitHub, or a server that can't reach it), the files go from here instead,
as `--upload` always sends them.

`deploy/nginx/` holds the server's other nginx files: where the CMS listens and TLS sessions (`00-qw-http.conf`),
port 80 (`10-qw-redirect.conf`: certificate checks, and everything else to https), any other name or the bare
address (`99-qw-default.conf`: no answer), and the test site's guard (`qw-guard.conf`: a password, and a noindex
header on every answer). `deploy/qw-website.sudoers` is all the deploy user may run as root: `nginx -t` and reloading
nginx. Two checks (`TestServerSetUp` and `TestServerSetUpRealSite`, with nginx) run this set-up in Docker on every change, for
a test site and for the real one. To try the script without
the server, `DEPLOY_STANDIN=<container>` runs its server side in a local container instead of over ssh.

## Checks
```
go test ./...                # the clean-up rules and site/
go test -tags=nginx ./...    # the same, and nginx/site.conf in Docker (needs Docker)
```

The first checks the rules, and checks `site/`: every page has its include lines, nothing still calls WordPress,
every form posts to the CMS, the CMS's parts hold only what they should, every file a page or part names is there,
and so is every file those files ask for (a stylesheet's fonts and images, the scripts Elementor loads by name) and
every file the blog posts use. Every file in `site/` is used that way, so nothing is kept that no page or post needs,
and pages and stylesheets load nothing from other sites apart from the frames and photos above. It also checks each
page's search tags: one H1, shown at every screen size and with no copy for phones, `lang="en-GB"`, the share
tags and a share picture the site has, a description, no noindex, and structured data that parses, has no
business or website node of its own (only the part has them), points only to nodes on the page or in the part, uses
live addresses and en-GB, and has no ratings, products or WordPress author pages; FAQ markup with the questions and
answers the page shows, word for word (punctuation aside). And it checks that every page,
part and error page, and `llms.txt`, writes the phone numbers and spells the brand one way and shows no known
spelling mistake, that no image tag lacks an address or an alt attribute, that the privacy page's menu links reach their sections,
that the sitemaps match the pages, and that `llms.txt` lists the pages. And that every page and part is well-formed (`cleanup.MarkupErrors`: no end tag that closes nothing or crosses an
element left open, no element left open, no block inside a paragraph, no link or button inside another, no attribute
written twice), and that each page with its header and footer gives each ID to one element and has every ID it
names (a label's `for`, `aria-labelledby`, `aria-controls`, a link to `#id`), with frames titled; the old area
pages' two postcode boxes keep their shared IDs, which the old theme's stylesheet and script use. And that the availability bar's include comes straight after the header's skip link. And that the cookie banner comes first in the
header, hidden, with its switch and an ID for each tag, and "Accept all" and "Reject all" looking the same; that the
footer has Cookie Settings; and that the consent script names nothing on other sites but the tags. And that the quote form says and checks the CMS's
and nginx's limits: 25 MB a file, and 10 files and 30 MB a form.

With `-tags=nginx`, the tests also run `nginx/site.conf` in Docker, with the nginx image named in `compose.yaml`, in
front of a stand-in for the CMS (`internal/nginxtest/testdata/cms-stand-in.conf`). They check:
- that the pages and the CMS's pages get the shared parts;
- the availability bar from the CMS, and nothing in its place when the CMS has none, fails, doesn't know the address
  or doesn't answer;
- that redirects and the CMS's own answers pass through as they are;
- WordPress's old addresses: the ones by ID reach the CMS, and the sign-in addresses and missing files in its
  folders are 404s from nginx;
- what the CMS is sent: the address, Host with its port, the visitor's address, and no compression;
- the size limits for forms and pages, and the page nginx sends for a form over them;
- the "back in a moment" page when the CMS doesn't answer, and the saved `robots.txt`;
- that `/llms.txt` is the file here, as UTF-8 text.

CI (`.github/workflows/ci.yml`) runs both, and also a secret scan of every commit (gitleaks), gofmt, go vet,
staticcheck, govulncheck and `nginx -t`. Dependabot (`.github/dependabot.yml`) suggests updates every week for the
GitHub actions and the nginx image in `compose.yaml`. It keeps nginx on its stable line (an even minor version, such
as 1.30) and offers only that line's patch releases; a new stable line is moved to by hand.

This repo is public, so the clean-up script also blanks API keys that the export has in its pages' scripts. The
old home page's video strip had one, for the YouTube API. The new home page plays the channel's videos in YouTube's
own player, which needs no key.

## Rules
- Plain HTML, CSS and JavaScript (HTMX for forms). No frameworks and no npm packages.
- Scripts are Go, so they run on Windows, macOS and Linux.
- No secrets in git, and no customer data anywhere in this repo.
