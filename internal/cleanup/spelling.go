package cleanup

import (
	"regexp"

	"quickwasters-website/internal/htmlscan"
)

// Spelling mistakes the live site has, and their fixes: the phone postcode box's button on 9 pages, and a heading
// on /coverage/.
var misspellings = []struct {
	wrong *regexp.Regexp
	right string
}{
	{regexp.MustCompile(`\bGet a Quate\b`), "Get a Quote"},
	{regexp.MustCompile(`\bRubish\b`), "Rubbish"},
	{regexp.MustCompile(`\brubish\b`), "rubbish"},
}

// Attributes whose words people read or see on a button.
var readAttrs = map[string]bool{"alt": true, "title": true, "aria-label": true, "placeholder": true, "value": true}

// spelling fixes the misspellings in a page's text and in the attributes people read. Addresses are left alone.
func spelling(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	fix := func(start, end int) {
		s, n := spell(string(src[start:end]))
		if n > 0 {
			edits = append(edits, htmlscan.Edit{Start: start, End: end, New: s})
			log.Add("spelling: mistake fixed", n)
		}
	}
	inside := ""
	for _, t := range toks {
		switch t.Kind {
		case htmlscan.StartTag:
			inside = t.Name
			for _, a := range t.Attrs {
				if a.ValStart >= 0 && readAttrs[a.Name] {
					fix(a.ValStart, a.ValEnd)
				}
			}
		case htmlscan.EndTag:
			inside = ""
		case htmlscan.Text:
			if inside != "script" && inside != "style" {
				fix(t.Start, t.End)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// spell fixes the misspellings in s, and returns how many it fixed.
func spell(s string) (string, int) {
	n := 0
	for _, m := range misspellings {
		n += len(m.wrong.FindAllStringIndex(s, -1))
		s = m.wrong.ReplaceAllString(s, m.right)
	}
	return s, n
}

// Misspelled counts the misspellings left in a cleaned page or part, anywhere in it.
func Misspelled(src []byte) int {
	_, n := spell(string(src))
	return n
}
