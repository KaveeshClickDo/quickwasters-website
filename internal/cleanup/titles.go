package cleanup

import (
	"fmt"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// TitleBanner marks the banner whose title now shows on phones too: old-pages.css puts its title just under the
// banner's picture there, in the band and lettering of the copy it replaces.
const TitleBanner = "qw-title-banner"

// titles shows each page's title at every screen size, once. The old theme writes a title twice: an H1 in the
// banner, which phones don't show (div.banner-content.hidden-xs), and a copy for phones only below the postcode box
// (div.page-mobile-title.visible-xs). So phones never see the H1 on some pages, /contact-us/ shows its title twice
// on phones, and the pages whose only title is the phone copy (headings made it their H1) show none on desktops.
//   - The banner that holds the H1 shows on phones too, marked TitleBanner. Its postcode form keeps its own
//     hidden-xs, so phones still get theirs below. Desktops don't change.
//   - A phone copy goes when the page's H1 is elsewhere. A copy with other words than the H1 is noted.
//   - A phone title that is the page's H1 shows at every size.
//
// It runs after headings, which gives every page one H1.
func titles(src []byte, p Page, log *Log) []byte {
	toks := htmlscan.Scan(src)
	h1 := -1
	for i, t := range toks {
		if t.Kind == htmlscan.StartTag && t.Name == "h1" {
			h1 = i
			break
		}
	}
	if h1 < 0 {
		return src
	}
	h1End := htmlscan.MatchingEnd(toks, h1)
	title := innerText(src, toks, h1, h1End)
	var edits []htmlscan.Edit
	for _, a := range ancestors(toks, h1) {
		if t := toks[a]; t.HasClass("banner-content") && t.HasClass("hidden-xs") {
			edits = append(edits, setClasses(t, replaceClass(t, "hidden-xs", TitleBanner)))
			log.Add("titles: the banner's title shown on phones too", 1)
		}
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.Kind != htmlscan.StartTag || !t.HasClass("page-mobile-title") {
			continue
		}
		e := htmlscan.MatchingEnd(toks, i)
		if e < 0 {
			log.Note("%s: a phone title with no end tag, left", p.Path)
			continue
		}
		if i < h1 && h1End > h1 && h1End < e { // the page's H1 is this phone title
			if t.HasClass("visible-xs") {
				edits = append(edits, setClasses(t, replaceClass(t, "visible-xs", "")))
				log.Add("titles: the phone title, the page's H1, shown at every size", 1)
			}
		} else {
			if copied := innerText(src, toks, i, e); !strings.EqualFold(copied, title) {
				log.Note("%s: its phone title «%s» wasn't its H1 «%s»; it went with the copy", p.Path, copied, title)
			}
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: toks[e].End})
			log.Add("titles: phone copy of the title removed", 1)
		}
		i = e
	}
	return htmlscan.Apply(src, edits)
}

// TitleProblems lists what keeps a cleaned page from showing one title at every screen size: an H1 inside a block
// that a screen size hides (Bootstrap's hidden-* and visible-* classes, Elementor's elementor-hidden-*), and a phone
// title that only phones show or that isn't the page's H1.
func TitleProblems(src []byte) []string {
	toks := htmlscan.Scan(src)
	var out []string
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag {
			continue
		}
		switch {
		case t.Name == "h1":
			for _, a := range append(ancestors(toks, i), i) {
				if c := sizeClass(toks[a]); c != "" {
					out = append(out, fmt.Sprintf("the H1 «%s» is inside a block with class %s", innerText(src, toks, i, htmlscan.MatchingEnd(toks, i)), c))
				}
			}
		case t.HasClass("page-mobile-title"):
			e := htmlscan.MatchingEnd(toks, i)
			holdsH1 := false
			for k := i + 1; k < e; k++ {
				holdsH1 = holdsH1 || toks[k].Kind == htmlscan.StartTag && toks[k].Name == "h1"
			}
			if !holdsH1 {
				out = append(out, fmt.Sprintf("a phone copy of the title: «%s»", innerText(src, toks, i, e)))
			} else if t.HasClass("visible-xs") {
				out = append(out, "the H1 is a phone title only phones show")
			}
		}
	}
	return out
}

// sizeClass returns a class of t that hides it at some screen size, or "".
func sizeClass(t htmlscan.Token) string {
	v, _ := t.Attr("class")
	for _, c := range strings.Fields(v) {
		switch {
		case c == "hidden-print" || strings.HasPrefix(c, "visible-print"): // print only
		case strings.HasPrefix(c, "hidden-"), strings.HasPrefix(c, "visible-"), strings.HasPrefix(c, "elementor-hidden-"):
			return c
		}
	}
	return ""
}

// ancestors returns the indexes of the start tags that contain toks[i], outermost first. An end tag closes the
// nearest open element of its name, and the elements opened after it, as browsers do with misnested markup.
func ancestors(toks []htmlscan.Token, i int) []int {
	var open []int
	for k := 0; k < i; k++ {
		switch t := toks[k]; t.Kind {
		case htmlscan.StartTag:
			if !htmlscan.Void[t.Name] && !t.SelfClosing {
				open = append(open, k)
			}
		case htmlscan.EndTag:
			for j := len(open) - 1; j >= 0; j-- {
				if toks[open[j]].Name == t.Name {
					open = open[:j]
					break
				}
			}
		}
	}
	return open
}

// replaceClass returns t's classes with old replaced by repl ("" drops it).
func replaceClass(t htmlscan.Token, old, repl string) string {
	v, _ := t.Attr("class")
	var out []string
	for _, c := range strings.Fields(v) {
		if c == old {
			c = repl
		}
		if c != "" {
			out = append(out, c)
		}
	}
	return strings.Join(out, " ")
}

// setClasses writes classes as the value of t's class attribute, which t has.
func setClasses(t htmlscan.Token, classes string) htmlscan.Edit {
	for _, a := range t.Attrs {
		if a.Name == "class" && a.ValStart >= 0 {
			return htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: classes}
		}
	}
	panic("setClasses: the tag has no class value")
}
