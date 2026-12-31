package sitecheck

import (
	"strings"
	"testing"

	"quickwasters-website/internal/cleanup"
	"quickwasters-website/internal/htmlscan"
)

// Every page and part is well-formed HTML: what a browser builds from it is what the file says, with no element closed
// where the file doesn't close it, and so it is for search engines and screen readers too.
func TestHTMLIsWellFormed(t *testing.T) {
	bad := 0
	for name, b := range pagesAndParts(t) {
		for _, e := range cleanup.MarkupErrors(b) {
			if bad++; bad <= 60 {
				t.Errorf("%s: line %d: %s", name, e.Line, e.Msg)
			}
		}
	}
	if bad > 60 {
		t.Errorf("and %d more", bad-60)
	}
}

// assembled is a page as nginx sends it: its include lines replaced by the parts.
func assembled(t *testing.T, page []byte) []byte {
	s := string(page)
	for _, p := range cleanup.OwnParts {
		s = strings.ReplaceAll(s, `<!--# include virtual="/parts/`+p+`" -->`, string(part(t, p)))
	}
	return []byte(s)
}

// knownDuplicateIDs are IDs left on two elements: the old area pages' two postcode boxes, one for computers and one
// for phones, which the old theme's stylesheet (css/style.css) and script (js/main.js) find by those IDs. Neither box
// has a label naming the ID, so screen readers aren't misled; the boxes go when the pages are rebuilt.
var knownDuplicateIDs = map[string]bool{"sliderPostcode": true, "sliderSubmitBtn": true}

// Each page, with its header and footer, gives an ID to one element only, and every ID a page refers to (a label's
// for, aria-labelledby, aria-describedby, aria-controls, a link to #id) is there; every frame has a title, which
// screen readers announce.
func TestIDsAndReferences(t *testing.T) {
	refAttrs := []string{"for", "aria-labelledby", "aria-describedby", "aria-controls", "aria-owns", "list"}
	for name, b := range pages(t) {
		toks := htmlscan.Scan(assembled(t, b))
		ids := map[string]int{}
		for _, tok := range toks {
			if tok.Kind != htmlscan.StartTag {
				continue
			}
			if id, ok := tok.Attr("id"); ok {
				ids[id]++
			}
			if tok.Name == "iframe" {
				if title, _ := tok.Attr("title"); strings.TrimSpace(title) == "" {
					src, _ := tok.Attr("src")
					t.Errorf("%s: the frame %s has no title", name, src)
				}
			}
		}
		for id, n := range ids {
			if n > 1 && !knownDuplicateIDs[id] {
				t.Errorf("%s: id %q is on %d elements", name, id, n)
			}
		}
		for _, tok := range toks {
			if tok.Kind != htmlscan.StartTag {
				continue
			}
			for _, a := range refAttrs {
				v, ok := tok.Attr(a)
				if !ok || (a == "for" && tok.Name != "label" && tok.Name != "output") {
					continue
				}
				for _, id := range strings.Fields(v) {
					if ids[id] == 0 {
						t.Errorf("%s: <%s %s=%q> names an id the page doesn't have", name, tok.Name, a, v)
					}
				}
			}
			if href, ok := tok.Attr("href"); ok && tok.Name == "a" && strings.HasPrefix(href, "#") && len(href) > 1 && ids[href[1:]] == 0 && !strings.Contains(href, "/") {
				t.Errorf("%s: a link to %s, which the page doesn't have", name, href)
			}
		}
	}
}
