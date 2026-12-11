package cleanup

import (
	"bytes"
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// The site shows no prices: Quick Wasters gives a price once it knows what is to be collected. A price in a table
// becomes NoPrice, and the pages' titles, descriptions, headings, FAQ answers and text lose theirs (priceEdits).
const NoPrice = "Free quote"

// priceEdits takes the prices out of each page's words: in its title and share tags, description, main heading,
// structured data, FAQ answers (shown and in the FAQ markup) and text. Only the price words go; an answer or a
// sentence that gave only a price now says to ask for a free quote, which the site offers already.
var priceEdits = map[string][]struct{ from, to string }{
	"/": {
		{" — From £60, 7 Days a Week", " — 7 Days a Week"},
		{" from £60", ""},
	},
	"/car-battery-disposal/": {
		{"our minimum collection fee starts from £40 + VAT, which", "there is a minimum collection fee, which"},
	},
	"/construction-debris-removal/": {
		{"our minimum charge starts from £90 + VAT for", "there is a minimum charge for"},
	},
	"/decking-removal/": {
		{" Starting From £60", ""},
		{" starting from £60.", "."},
		{"Starting from just £60, our services are", "Our services are"},
		{"With prices starting at just £60, we offer", "We offer"},
	},
	"/garden-waste-removal/": {
		{"Our services starts from £60. ", ""},
		{"Prices range from £50 for a mini load to £350 for a full load.", "Ask us for a free quote."},
	},
	"/gas-oven-removal/": {
		{"same-day service starting at £80.", "same-day service."},
		{"Our cooker disposal starts at £40, with no hidden fees.", "Our cooker disposal has no hidden fees."},
	},
	"/kitchen-cupboard-removal/": {
		{"Our prices are good, starting at £400, and", "Our prices are good, and"},
	},
	"/loft-clearance/": {
		{" Starting From £60", ""},
		{" from £60.", "."},
		{"Starting at just £60, we offer", "We offer"},
		{"our pricing starts at £20 for small clearances.", "there is a minimum charge for small clearances. Ask us for a free quote."},
	},
	"/mattress-removal/": {
		{"Estimated Cost (£)", "Estimated Cost"},
	},
	"/office-furniture-removal/": {
		{"our minimum load fee starts from £90 + VAT,", "there is a minimum load fee,"},
	},
	"/prices/": {
		{"Following chart shows our prices.", "Following chart shows our load sizes. We give you a price once we know what you need collected, so ask us for a free quote."},
		{" just for costs of £50, if needed.", ", if needed."},
		{" and the price would be £350 + VAT", ""},
	},
	"/small-business-waste-collection/": {
		{"Starting from £90 + VAT, our base fee includes", "Yes, our base fee includes"},
	},
	"/soil-removal/": {
		{"So we charge £50.00 for 0.1 tonnes of weight and so on. We also provide additional labour costs for 60 minutes for the costs of £50, if needed.",
			"We also provide additional labour for 60 minutes, if needed. Ask us for a free quote."},
	},
	"/washing-machine-disposal/": {
		{"Our prices start from £50.00 for 0.1 tonnes of weight with additional labour costs for 60 minutes at the cost of £50, if needed.",
			"Ask us for a free quote."},
	},
}

// prices takes the prices off a page: out of its tables and comments, then out of its words. It runs after seo, which
// writes the structured data with plain characters ("£"; the export wrote "\u00a3").
func prices(src []byte, p Page, log *Log) []byte {
	src = priceComments(priceTables(src, log), log)
	s := string(src)
	for _, e := range priceEdits[p.Path] {
		n := strings.Count(s, e.from)
		if n == 0 {
			log.Note("%s: price words not found: «%s»", p.Path, e.from)
			continue
		}
		s = strings.ReplaceAll(s, e.from, e.to)
		log.Add("prices: price words taken out", n)
	}
	return []byte(s)
}

// priceComments drops the comments that hold a price: table cells the theme left commented out.
func priceComments(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind == htmlscan.Comment && PricesLeft(src[t.Start:t.End]) > 0 {
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End})
			log.Add("prices: comment with a price removed", 1)
		}
	}
	return htmlscan.Apply(src, edits)
}

// An amount in pounds, in a cell's words (entities decoded): "£60", "£ 120", "£50.00".
var pounds = regexp.MustCompile(`£\s*\d`)

// priceTables writes NoPrice in place of the words of every table cell that holds a price.
func priceTables(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	for i := 0; i < len(toks); i++ {
		if t := toks[i]; t.Kind != htmlscan.StartTag || t.Name != "td" && t.Name != "th" {
			continue
		}
		e := htmlscan.MatchingEnd(toks, i)
		if e < 0 || !pounds.MatchString(innerText(src, toks, i, e)) {
			continue
		}
		edits = append(edits, noPrice(src, toks, i, e)...)
		log.Add("prices: price in a table", 1)
		i = e
	}
	return htmlscan.Apply(src, edits)
}

// noPrice writes NoPrice in place of the first words of the cell toks[s]…toks[e] and drops its other words, so the
// cell keeps its own tags (and their look).
func noPrice(src []byte, toks []htmlscan.Token, s, e int) []htmlscan.Edit {
	var edits []htmlscan.Edit
	for k := s + 1; k < e; k++ {
		t := toks[k]
		if t.Kind != htmlscan.Text || strings.TrimSpace(string(src[t.Start:t.End])) == "" {
			continue
		}
		if len(edits) == 0 {
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End, New: NoPrice})
		} else {
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End})
		}
	}
	return edits
}

// An amount in pounds in a file, however it's written: "£60", "&pound;60", "&#163;60", "£60" (in JSON).
var poundsInFile = regexp.MustCompile(`(?:£|&pound;|&#163;|&#[xX][aA]3;|\\u00[aA]3)\s*\d`)

// Not a price: the insurance cover ("£2 million public liability insurance").
var notPrice = regexp.MustCompile(`^\d+(?:\.\d+)?\s+million\b`)

// PricesLeft counts the amounts in pounds left in a cleaned page or part.
func PricesLeft(src []byte) int {
	n := 0
	for _, m := range poundsInFile.FindAllIndex(src, -1) {
		if !notPrice.Match(src[m[1]-1:]) {
			n++
		}
	}
	return n
}

// PriceWordsLeft returns the price words priceEdits takes out of the page at path ("/prices/") that src still has.
func PriceWordsLeft(path string, src []byte) []string {
	var left []string
	for _, e := range priceEdits[path] {
		if bytes.Contains(src, []byte(e.from)) {
			left = append(left, e.from)
		}
	}
	return left
}
