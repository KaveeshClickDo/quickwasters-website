package cleanup

import (
	"fmt"
	"html"
	"slices"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// MarkupError is a place where a page's markup isn't what a browser builds from it.
type MarkupError struct {
	Line  int
	Msg   string
	Stray *htmlscan.Token // an end tag that closes nothing, which browsers drop
}

// optionalEnd are the elements whose end tag HTML lets a page leave out.
var optionalEnd = map[string]bool{
	"html": true, "head": true, "body": true, "p": true, "li": true, "dt": true, "dd": true, "option": true,
	"optgroup": true, "tr": true, "td": true, "th": true, "thead": true, "tbody": true, "tfoot": true,
	"colgroup": true, "caption": true, "rp": true, "rt": true, "rb": true, "rtc": true,
}

// closesP are the elements whose start tag ends an open <p>: one put inside a paragraph comes after it instead, and
// the paragraph's own </p> then makes an empty one.
var closesP = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true, "details": true, "dialog": true, "div": true,
	"dl": true, "fieldset": true, "figcaption": true, "figure": true, "footer": true, "form": true, "h1": true,
	"h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "header": true, "hgroup": true, "hr": true,
	"main": true, "menu": true, "nav": true, "ol": true, "p": true, "pre": true, "search": true, "section": true,
	"table": true, "ul": true,
}

// pScope are the elements a <p> isn't closed across.
var pScope = map[string]bool{"button": true, "table": true, "td": true, "th": true, "caption": true, "object": true,
	"template": true, "svg": true, "math": true, "html": true}

// itemEnds are the elements a new one of their own kind ends.
var itemEnds = map[string]bool{"li": true, "dt": true, "dd": true, "option": true, "tr": true, "td": true, "th": true}

// MarkupErrors lists the markup errors in src: end tags that close nothing or cross elements left open, elements never
// closed, a block inside a paragraph, a link or button inside another, and an attribute written twice.
func MarkupErrors(src []byte) []MarkupError {
	var errs []MarkupError
	line := func(tok htmlscan.Token) int { return strings.Count(string(src[:tok.Start]), "\n") + 1 }
	add := func(tok htmlscan.Token, format string, a ...any) {
		errs = append(errs, MarkupError{Line: line(tok), Msg: fmt.Sprintf(format, a...)})
	}
	var open []htmlscan.Token
	for _, tok := range htmlscan.Scan(src) {
		switch tok.Kind {
		case htmlscan.StartTag:
			seen := map[string]bool{}
			for _, a := range tok.Attrs {
				if seen[a.Name] {
					add(tok, "<%s> has %s twice", tok.Name, a.Name)
				}
				seen[a.Name] = true
			}
			if closesP[tok.Name] {
				for i := len(open) - 1; i >= 0 && !pScope[open[i].Name]; i-- {
					if open[i].Name == "p" {
						if tok.Name != "p" {
							add(tok, "<%s> inside the <p> of line %d", tok.Name, line(open[i]))
						}
						open = slices.Delete(open, i, len(open))
						break
					}
				}
			}
			if tok.Name == "a" || tok.Name == "button" {
				for _, o := range open {
					if o.Name == "a" || o.Name == "button" {
						add(tok, "<%s> inside the <%s> of line %d", tok.Name, o.Name, line(o))
					}
				}
			}
			if n := len(open); itemEnds[tok.Name] && n > 0 && open[n-1].Name == tok.Name {
				open = open[:n-1]
			}
			if !htmlscan.Void[tok.Name] && !tok.SelfClosing {
				open = append(open, tok)
			}
		case htmlscan.EndTag:
			if htmlscan.Void[tok.Name] {
				add(tok, "</%s>, but <%s> has no end tag", tok.Name, tok.Name)
				continue
			}
			i := len(open) - 1
			for i >= 0 && open[i].Name != tok.Name {
				i--
			}
			if i < 0 {
				t := tok
				errs = append(errs, MarkupError{Line: line(tok), Msg: fmt.Sprintf("</%s> closes nothing", tok.Name), Stray: &t})
				continue
			}
			for _, o := range open[i+1:] {
				if !optionalEnd[o.Name] {
					add(tok, "</%s> closes the <%s> of line %d, never closed", tok.Name, o.Name, line(o))
				}
			}
			open = open[:i]
		}
	}
	for _, o := range open {
		if !optionalEnd[o.Name] {
			add(o, "<%s> is never closed", o.Name)
		}
	}
	return errs
}

// labelledTypes are the input types a person types into, which need a name for screen readers.
var labelledTypes = map[string]bool{"": true, "text": true, "email": true, "tel": true, "number": true, "search": true,
	"url": true, "password": true, "date": true}

// markup mends markup the export got wrong, which browsers mend in their own way, so the page says what a browser
// builds: an end tag that closes nothing is removed (browsers drop it; not </p> or </br>, which they turn into an
// element); an empty id, colspan or rowspan is removed (none is valid); an accordion link that names its panel with a
// lower-case c is pointed at the panel's ID, which has a capital, as its data-target is; a link to nowhere (href="")
// stops being a link; and a field named only by its placeholder gets the placeholder as its aria-label, which screen
// readers announce.
func markup(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, e := range MarkupErrors(src) {
		if e.Stray != nil && e.Stray.Name != "p" && e.Stray.Name != "br" {
			edits = append(edits, htmlscan.Edit{Start: e.Stray.Start, End: e.Stray.End})
			log.Add("markup: end tag that closed nothing removed", 1)
		}
	}
	toks := htmlscan.Scan(src)
	labelled := map[string]bool{} // the IDs a <label for> names
	for _, t := range toks {
		if t.Kind == htmlscan.StartTag && t.Name == "label" {
			if f, ok := t.Attr("for"); ok {
				labelled[f] = true
			}
		}
	}
	inLabel := 0
	removeAttr := func(a htmlscan.Attr) {
		start := a.Start
		for start > 0 && (src[start-1] == ' ' || src[start-1] == '\t') {
			start--
		}
		edits = append(edits, htmlscan.Edit{Start: start, End: a.End})
	}
	for _, t := range toks {
		if t.Kind == htmlscan.EndTag && t.Name == "label" && inLabel > 0 {
			inLabel--
		}
		if t.Kind != htmlscan.StartTag {
			continue
		}
		if t.Name == "label" {
			inLabel++
		}
		for _, a := range t.Attrs {
			if (a.Name == "id" || a.Name == "colspan" || a.Name == "rowspan") && a.ValStart >= 0 && strings.TrimSpace(a.Value) == "" {
				removeAttr(a)
				log.Add("markup: empty "+a.Name+" removed", 1)
			}
			if a.Name == "href" && t.Name == "a" && a.ValStart >= 0 && a.Value == "" {
				removeAttr(a)
				log.Add("markup: link to nowhere (href=\"\") made plain", 1)
			}
		}
		if t.Name == "a" {
			href, _ := t.Attr("href")
			target, _ := t.Attr("data-target")
			if strings.HasPrefix(href, "#collapse-") && href != target && strings.EqualFold(href, target) {
				for _, a := range t.Attrs {
					if a.Name == "href" {
						edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: target})
					}
				}
				log.Add("markup: accordion link pointed at its panel", 1)
			}
		}
		typ, _ := t.Attr("type")
		if t.Name == "textarea" || t.Name == "input" && labelledTypes[strings.ToLower(typ)] {
			ph, hasPH := t.Attr("placeholder")
			_, hasLabel := t.Attr("aria-label")
			_, hasBy := t.Attr("aria-labelledby")
			title, _ := t.Attr("title")
			id, _ := t.Attr("id")
			if hasPH && strings.TrimSpace(ph) != "" && !hasLabel && !hasBy && strings.TrimSpace(title) == "" && !labelled[id] && inLabel == 0 {
				at := t.End - 1
				if t.SelfClosing {
					at = strings.LastIndex(string(src[t.Start:t.End]), "/") + t.Start
					for at > t.Start && src[at-1] == ' ' {
						at--
					}
				}
				edits = append(edits, htmlscan.Edit{Start: at, End: at, New: ` aria-label="` + html.EscapeString(html.UnescapeString(ph)) + `"`})
				log.Add("markup: placeholder given as the field's aria-label", 1)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}
