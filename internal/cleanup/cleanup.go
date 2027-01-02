// Package cleanup turns a page from the WordPress export into a page of the new site: the theme's header and footer
// are cut out and replaced by include lines for the new design's (nginx adds them, SSI), WordPress code is removed,
// forms post to the CMS, addresses become root-relative and phone links are written one way.
//
// Until the content freeze every change to the pages is a rule here, so the script can run again on a fresh export.
package cleanup

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"

	"quickwasters-website/internal/htmlscan"
)

// LiveSite is the address the export was taken from. Links to it become root-relative ("/house-clearance/"), except
// the canonical and Open Graph addresses and the schema, which stay absolute.
const LiveSite = "https://www.quickwasters.co.uk"

// The lines that take the place of each page's own header and footer. nginx swaps them for the parts.
const (
	HeaderInclude = `<!--# include virtual="/parts/header.html" -->`
	FooterInclude = `<!--# include virtual="/parts/footer.html" -->`
	// SchemaInclude goes in each page's <head>: the business and the website as structured data, which every page's
	// own schema points to.
	SchemaInclude = `<!--# include virtual="/parts/schema.html" -->`
	// MainStart and MainEnd hold each page's own content, between the header and the footer. The header's "Skip to
	// main content" link goes to it.
	MainStart = `<main id="qw-main">`
	MainEnd   = `</main>`
	// TagsSwitch is the cookie banner's data-tags, at the top of the header part. nginx writes "on" in its place where
	// the server's config sets $qw_tags, and "off" everywhere else: assets/js/qw-consent.js loads the tracking tags only
	// where it says "on" (README, "Cookie choices and tracking").
	TagsSwitch = `<!--# echo var="qw_tags" default="off" -->`
	// AvailabilityInclude is the availability bar, in the header part above its card: a line such as "Next slot: today
	// 2pm to 4pm" that the office puts up in the CMS. nginx asks the CMS for it (/parts/availability.html) and writes
	// nothing in its place when the CMS has no bar or doesn't answer (README, "The availability bar").
	AvailabilityInclude = `<!--# block name="qw-no-bar" --><!--# endblock --><!--# include virtual="/parts/availability.html" stub="qw-no-bar" -->`
)

// OwnParts are the parts in site/parts, all written by hand. header.html and footer.html are the new design's header
// and footer, which every page and the blog call, and schema.html is in every page's head. The others are for the
// pages the CMS draws (the blog, its 404 page and its form replies), which have no head of their own: head.html is
// the stylesheets and script they need (the new design's fonts, base and blog styles), blog-banner.html their
// banner's photo, blog-quote.html the quote box under every post, and blog-sidebar.html the sidebar's quote card.
var OwnParts = []string{"header.html", "footer.html", "schema.html", "head.html", "blog-banner.html", "blog-quote.html", "blog-sidebar.html"}

// HandBuilt are the page files rebuilt by hand in the new design. The script leaves them as they are: it doesn't
// write them, but it keeps the files they use.
var HandBuilt = []string{
	"index.html",
	"about-us/index.html",
	"contact-us/index.html",
	"clients-reviews/index.html",
	"fridge-freezer-removal/index.html",
	"prices/index.html",
	"coverage/index.html",
	"builders-waste-removal/index.html",
	"quote-price/index.html",
	"view-clients/index.html",
	"kitchen-cabinet-removal/index.html",
	"rubble-removal/index.html",
	"soil-removal/index.html",
	"garden-waste-removal/index.html",
	"green-waste-removal/index.html",
	"construction-debris-removal/index.html",
	"house-clearance/index.html",
	"man-and-van-rubbish-removal/index.html",
	"junk-metal-pick-up/index.html",
	"car-battery-disposal/index.html",
	"weekend-rubbish-removal/index.html",
	"sofa-removal/index.html",
	"flat-clearance/index.html",
}

// IsHandBuilt reports whether a page file (with forward slashes) is rebuilt by hand.
func IsHandBuilt(file string) bool { return slices.Contains(HandBuilt, file) }

// Page is one page of the export, or one page saved from the live site that the export lacks.
type Page struct {
	Path string // the address on the site: "/" or "/house-clearance/"
	File string // the file in the site folder, with forward slashes: "index.html" or "house-clearance/index.html"
	Src  string // the file it's read from: in the export, or a saved live page
}

// base is the live address that the page's relative links are resolved against.
func (p Page) base() *url.URL {
	u, err := url.Parse(LiveSite + "/" + p.File)
	if err != nil {
		panic(err) // File comes from the export's folder names
	}
	return u
}

// Result is a cleaned page.
type Result struct {
	Page Page
	HTML []byte // the page, with include lines in place of the theme's header and footer
	Log  *Log
}

// Clean cleans one page.
func Clean(p Page, src []byte) (*Result, error) {
	log := NewLog()
	hStart, hEnd, fStart, fEnd, err := findParts(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.File, err)
	}
	var page bytes.Buffer
	page.Write(src[:hStart])
	for _, s := range bodyStyles(src[hStart:hEnd]) {
		page.WriteString("\n")
		page.Write(s)
	}
	page.WriteString("\n" + HeaderInclude + "\n" + MainStart)
	page.Write(src[hEnd:fStart])
	page.WriteString(MainEnd + "\n" + FooterInclude)
	page.Write(src[fEnd:])

	r := &Result{Page: p, Log: log}
	r.HTML = partsStyles(dashes(startingFrom(oldPrices(seo(cleanFragment(page.Bytes(), p.base(), log), p, log), log), p, log), log), log)
	return r, nil
}

// findParts finds the theme's header and footer in a page of the export.
//   - Header: from the end of the <body> tag to the end of the menu (div#mega-menu-wrap-primary). This is the theme's
//     header: tracking leftovers, the quote pop-up, the phone and social bars, the logo and the menu, after a few of
//     the page's own styles (bodyStyles keeps those).
//   - Footer: the <footer> element. The theme's scripts after it stay in the page.
func findParts(src []byte) (hStart, hEnd, fStart, fEnd int, err error) {
	toks := htmlscan.Scan(src)
	body := next(toks, 0, func(t htmlscan.Token) bool { return t.Kind == htmlscan.StartTag && t.Name == "body" })
	if body < 0 {
		return 0, 0, 0, 0, errors.New("no <body> tag")
	}
	isMenu := func(t htmlscan.Token) bool {
		id, _ := t.Attr("id")
		return t.Kind == htmlscan.StartTag && t.Name == "div" && id == "mega-menu-wrap-primary"
	}
	isFooter := func(t htmlscan.Token) bool { return t.Kind == htmlscan.StartTag && t.Name == "footer" }
	// The header runs to the end of the last copy of the menu before the footer: the newer page template (home,
	// commercial-cleaning, office-cleaning) has a phone menu and then the desktop menu.
	menuEnd := -1
	for k := next(toks, body, isMenu); k >= 0; {
		e := htmlscan.MatchingEnd(toks, k)
		if e < 0 {
			return 0, 0, 0, 0, errors.New("the menu has no end tag")
		}
		menuEnd = e
		k = next(toks, e, func(t htmlscan.Token) bool { return isMenu(t) || isFooter(t) })
		if k >= 0 && isFooter(toks[k]) {
			break
		}
	}
	if menuEnd < 0 {
		return 0, 0, 0, 0, errors.New("no menu (div#mega-menu-wrap-primary)")
	}
	foot := next(toks, menuEnd, isFooter)
	if foot < 0 {
		return 0, 0, 0, 0, errors.New("no <footer> after the menu")
	}
	last := htmlscan.MatchingEnd(toks, foot)
	if last < 0 {
		return 0, 0, 0, 0, errors.New("the footer has no end tag")
	}
	return toks[body].End, toks[menuEnd].End, toks[foot].Start, toks[last].End, nil
}

// cleanFragment runs every rule over a page.
func cleanFragment(src []byte, base *url.URL, log *Log) []byte {
	src = removeWordPress(src, log)
	src = apiKeys(src, log)
	src = forms(src, log)
	src = rewriteURLs(src, base, log)
	src = selfHost(src, log)
	src = pageForms(src, log)
	src = formGuards(src, log)
	src = photoScripts(src, log)
	src = phones(src, log)
	src = brand(src, log)
	src = oldFiles(src, log)
	src = spelling(src, log)
	src = emptyImages(src, log)
	src = altText(src, log)
	src = markup(src, log)
	src = privacyMenu(src, log)
	return src
}

// next returns the index of the first token from i on that matches, or -1.
func next(toks []htmlscan.Token, i int, match func(htmlscan.Token) bool) int {
	for ; i < len(toks); i++ {
		if match(toks[i]) {
			return i
		}
	}
	return -1
}

// Log counts what the rules did and keeps notes for the report.
type Log struct {
	Counts map[string]int
	Notes  []string
}

// NewLog returns an empty log.
func NewLog() *Log { return &Log{Counts: map[string]int{}} }

// Add counts n more of what.
func (l *Log) Add(what string, n int) {
	if n != 0 {
		l.Counts[what] += n
	}
}

// Note keeps a line for the report, once.
func (l *Log) Note(format string, args ...any) {
	s := fmt.Sprintf(format, args...)
	for _, n := range l.Notes {
		if n == s {
			return
		}
	}
	l.Notes = append(l.Notes, s)
}

// Merge adds another log to this one.
func (l *Log) Merge(o *Log) {
	for k, v := range o.Counts {
		l.Counts[k] += v
	}
	for _, n := range o.Notes {
		l.Note("%s", n)
	}
}

// Keys returns the counted names in order.
func (l *Log) Keys() []string {
	keys := make([]string, 0, len(l.Counts))
	for k := range l.Counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
