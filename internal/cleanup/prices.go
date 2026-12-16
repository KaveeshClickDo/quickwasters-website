package cleanup

import (
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// The pages show the live site's prices, which say "starting from" and promise no exact amount. Only the old prices
// the theme left in /prices/'s code as comments go: they never showed, and they aren't the prices the page shows.

// oldPrices removes the comments that hold a price.
func oldPrices(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind == htmlscan.Comment && hasPrice(src[t.Start:t.End]) {
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End})
			log.Add("prices: old price left in a comment removed", 1)
		}
	}
	return htmlscan.Apply(src, edits)
}

// An amount in pounds, however it's written: "£60", "&pound;60", "&#163;60", "\u00a360" (in JSON).
var pounds = regexp.MustCompile(`(?:£|&pound;|&#163;|&#[xX][aA]3;|\\u00[aA]3)\s*\d`)

// Not a price: the insurance cover ("£2 million public liability insurance").
var notPrice = regexp.MustCompile(`^\d+(?:\.\d+)?\s+million\b`)

// hasPrice reports whether src holds an amount in pounds that is a price.
func hasPrice(src []byte) bool {
	for _, m := range pounds.FindAllIndex(src, -1) {
		if !notPrice.Match(src[m[1]-1:]) {
			return true
		}
	}
	return false
}

// startingFrom writes "Starting from" before each price in /prices/'s table of loads, as the home page and the
// service pages show theirs: a price there is the least a load of that size costs, and no exact amount is promised.
// The page's second table, of extra labour and single items, stays as the live page has it.
func startingFrom(src []byte, p Page, log *Log) []byte {
	if p.Path != "/prices/" {
		return src
	}
	var edits []htmlscan.Edit
	for _, t := range loadPrices(src) {
		if m := leadingPrice.FindSubmatchIndex(src[t.Start:t.End]); m != nil {
			edits = append(edits, htmlscan.Edit{Start: t.Start + m[3], End: t.Start + m[3], New: "Starting from "})
			log.Add(`prices: "Starting from" written before a price in /prices/'s table of loads`, 1)
		}
	}
	return htmlscan.Apply(src, edits)
}

// A cell's text that begins with a price, after any spaces.
var leadingPrice = regexp.MustCompile(`^(\s*)(?:£|&pound;|&#163;|&#[xX][aA]3;)\s*\d`)

// LoadPrices returns the price cells of a page's table of loads, the table with a "Cubic Yards" column, as their
// text without the spaces around it. The site's checks use it.
func LoadPrices(src []byte) []string {
	var cells []string
	for _, t := range loadPrices(src) {
		cells = append(cells, strings.TrimSpace(string(src[t.Start:t.End])))
	}
	return cells
}

// loadPrices returns the text of each cell with a price in the tables that have a "Cubic Yards" column.
func loadPrices(src []byte) []htmlscan.Token {
	toks := htmlscan.Scan(src)
	var cells []htmlscan.Token
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag || t.Name != "table" {
			continue
		}
		end := htmlscan.MatchingEnd(toks, i)
		if end < 0 || !hasColumn(src, toks[i:end], "Cubic Yards") {
			continue
		}
		inCell := false
		for _, c := range toks[i:end] {
			switch {
			case c.Kind == htmlscan.StartTag && c.Name == "td":
				inCell = true
			case c.Kind == htmlscan.EndTag && c.Name == "td":
				inCell = false
			case inCell && c.Kind == htmlscan.Text && hasPrice(src[c.Start:c.End]):
				cells = append(cells, c)
			}
		}
	}
	return cells
}

// hasColumn reports whether one of a table's heading cells reads name.
func hasColumn(src []byte, table []htmlscan.Token, name string) bool {
	inHead := false
	for _, t := range table {
		switch {
		case t.Kind == htmlscan.StartTag && t.Name == "th":
			inHead = true
		case t.Kind == htmlscan.EndTag && t.Name == "th":
			inHead = false
		case inHead && t.Kind == htmlscan.Text && strings.EqualFold(strings.TrimSpace(string(src[t.Start:t.End])), name):
			return true
		}
	}
	return false
}
