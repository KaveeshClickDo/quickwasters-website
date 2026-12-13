// Package cleanup turns a page from the WordPress export into a page of the new site: the header and footer are cut
// out and replaced by include lines (nginx adds the shared parts, SSI), WordPress code is removed, forms post to the
// CMS, addresses become root-relative and phone links are written one way.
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

// The lines that take the place of each page's own copy of the shared parts. nginx swaps them for the parts.
const (
	HeaderInclude = `<!--# include virtual="/parts/header.html" -->`
	FooterInclude = `<!--# include virtual="/parts/footer.html" -->`
	// SchemaInclude goes in each page's <head>: the business and the website as structured data, which every page's
	// own schema points to. The part is our own file; the script doesn't write it.
	SchemaInclude = `<!--# include virtual="/parts/schema.html" -->`
	// MenuScript marks the current page in the menu, which each page did for itself before the header was shared.
	MenuScript = `<script src="/assets/js/menu-current.js" defer></script>`
	// The header and footer of the new design, which the pages rebuilt by hand call instead (HandBuilt).
	QwHeaderInclude = `<!--# include virtual="/parts/qw-header.html" -->`
	QwFooterInclude = `<!--# include virtual="/parts/qw-footer.html" -->`
)

// OwnParts are the parts in site/parts written by hand; the script writes only the header and footer. schema.html is
// in every page's head. qw-header.html and qw-footer.html are the header and footer of the new design. The others are
// for the pages the CMS draws (the blog, its 404 page and its form replies), which have no head or scripts of their
// own: head.html is the stylesheets the page files load in their head that the header, footer and blog need, foot.html
// what the page files load after the footer (the quote pop-up's styles and the menu's scripts), and blog-quote.html and
// blog-sidebar.html the quote box under every post and the post sidebar's picture.
var OwnParts = []string{"schema.html", "qw-header.html", "qw-footer.html", "head.html", "foot.html", "blog-quote.html", "blog-sidebar.html"}

// HandBuilt are the page files rebuilt by hand in the new design. The script leaves them as they are: it doesn't
// write them, but it keeps the files they use.
var HandBuilt = []string{"index.html"}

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

// Result is a cleaned page and its copy of the shared parts.
type Result struct {
	Page   Page
	HTML   []byte // the page, with include lines in place of the header and footer
	Header []byte // the page's copy of the header, cleaned
	Footer []byte // the page's copy of the footer and the theme's scripts after it, cleaned
	Log    *Log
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
	page.WriteString("\n" + HeaderInclude)
	page.Write(src[hEnd:fStart])
	page.WriteString(FooterInclude)
	page.Write(src[fEnd:])

	base := p.base()
	r := &Result{Page: p, Log: log}
	r.HTML = prices(seo(cleanFragment(page.Bytes(), base, log, "page"), p, log), p, log)
	r.Header = cleanFragment(src[hStart:hEnd], base, log, "part")
	r.Header = append(bytes.TrimLeft(r.Header, "\r\n"), []byte("\n"+MenuScript+"\n")...)
	r.Footer = append(cleanFragment(src[fStart:fEnd], base, log, "part"), '\n')
	return r, nil
}

// findParts finds the shared header and footer in a page of the export.
//   - Header: from the end of the <body> tag to the end of the menu (div#mega-menu-wrap-primary). This is the theme's
//     header: tracking leftovers, the quote pop-up, the phone and social bars, the logo and the menu.
//   - Footer: the <footer> element and the theme's own scripts right after it (script tags with a src and no id;
//     scripts WordPress adds always have an id).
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
	for k := last + 1; k < len(toks); k++ {
		t := toks[k]
		if t.Kind == htmlscan.Text && len(bytes.TrimSpace(src[t.Start:t.End])) == 0 {
			continue
		}
		_, hasSrc := t.Attr("src")
		_, hasID := t.Attr("id")
		if t.Kind == htmlscan.StartTag && t.Name == "script" && hasSrc && !hasID {
			if e := htmlscan.MatchingEnd(toks, k); e > 0 {
				last, k = e, e
				continue
			}
		}
		break
	}
	return toks[body].End, toks[menuEnd].End, toks[foot].Start, toks[last].End, nil
}

// cleanFragment runs every rule over a page or a part. kind is "page" or "part".
func cleanFragment(src []byte, base *url.URL, log *Log, kind string) []byte {
	src = removeWordPress(src, log)
	src = apiKeys(src, log)
	src = forms(src, log, kind)
	src = rewriteURLs(src, base, log)
	src = selfHost(src, log)
	src = pageForms(src, log)
	src = phones(src, log)
	src = brand(src, log)
	if kind == "part" {
		src = menuMarkers(src, log)
		src = quoteButtons(src, log)
	}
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
