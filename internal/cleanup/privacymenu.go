package cleanup

import (
	"html"
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// privacyMenu makes the privacy page's side menu work. Its items (div.pp_term_conditon with a tab="n" attribute)
// were tabs whose scripts and styles are missing on the live site too, so they can't be pressed and the page shows
// all its sections at once (div.tabN_content). Each item's words become a link to its section, which gets an id from
// those words ("Data Privacy": #data-privacy) unless it has one. The sections all stay shown.
func privacyMenu(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	sections := map[string]int{} // "1": the index of div.tab1_content
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag {
			continue
		}
		v, _ := t.Attr("class")
		for _, c := range strings.Fields(v) {
			if n, ok := strings.CutSuffix(c, "_content"); ok && strings.HasPrefix(n, "tab") {
				sections[strings.TrimPrefix(n, "tab")] = i
			}
		}
	}
	var edits []htmlscan.Edit
	for i, t := range toks {
		n, ok := t.Attr("tab")
		if t.Kind != htmlscan.StartTag || !ok || !t.HasClass("pp_term_conditon") {
			continue
		}
		e := htmlscan.MatchingEnd(toks, i)
		s, found := sections[n]
		if e != i+2 || toks[i+1].Kind != htmlscan.Text || !found {
			log.Note("privacy menu: item %s isn't plain words before its section, left", n)
			continue
		}
		words := toks[i+1]
		text := string(src[words.Start:words.End])
		label := strings.TrimSpace(text)
		lead := text[:strings.Index(text, label)]
		id, has := toks[s].Attr("id")
		if !has {
			id = sectionID(html.UnescapeString(label))
			edits = append(edits, htmlscan.Edit{Start: toks[s].End - 1, End: toks[s].End - 1, New: ` id="` + id + `"`})
		}
		edits = append(edits,
			htmlscan.Edit{Start: attrStart(src, t, "tab"), End: attrEnd(t, "tab")},
			htmlscan.Edit{Start: words.Start, End: words.End, New: lead + `<a href="#` + id + `">` + label + "</a>" + text[len(lead)+len(label):]},
		)
		log.Add("privacy menu: item linked to its section", 1)
	}
	return htmlscan.Apply(src, edits)
}

// sectionID makes an id from a menu item's words: lower case, a hyphen between words.
func sectionID(words string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(words), "-"), "-")
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

// attrStart and attrEnd give the span of t's attribute name, with the space before it.
func attrStart(src []byte, t htmlscan.Token, name string) int {
	for _, a := range t.Attrs {
		if a.Name == name {
			s := a.Start
			for s > t.Start && isSpaceByte(src[s-1]) {
				s--
			}
			return s
		}
	}
	return -1
}

func attrEnd(t htmlscan.Token, name string) int {
	for _, a := range t.Attrs {
		if a.Name == name {
			return a.End
		}
	}
	return -1
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// PrivacyMenuProblems lists the links of the privacy page's side menu (div.pp_side_menu) whose section isn't on the
// page, and the menu items that aren't links.
func PrivacyMenuProblems(src []byte) []string {
	toks := htmlscan.Scan(src)
	ids := map[string]bool{}
	for _, t := range toks {
		if id, ok := t.Attr("id"); t.Kind == htmlscan.StartTag && ok {
			ids[id] = true
		}
	}
	var out []string
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag || !t.HasClass("pp_side_menu") {
			continue
		}
		e := htmlscan.MatchingEnd(toks, i)
		for k := i + 1; k < e; k++ {
			switch u := toks[k]; {
			case u.Kind == htmlscan.StartTag && u.Name == "a":
				href, _ := u.Attr("href")
				if id, ok := strings.CutPrefix(href, "#"); !ok || !ids[id] {
					out = append(out, "a menu link to no section on the page: "+href)
				}
			case u.Kind == htmlscan.StartTag && u.HasClass("pp_term_conditon"):
				if k+1 < e && toks[k+1].Kind == htmlscan.Text && strings.TrimSpace(string(src[toks[k+1].Start:toks[k+1].End])) != "" {
					out = append(out, "a menu item that isn't a link: "+strings.TrimSpace(string(src[toks[k+1].Start:toks[k+1].End])))
				}
			}
		}
	}
	return out
}
