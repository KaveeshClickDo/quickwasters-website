package cleanup

import (
	"regexp"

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

// An amount in pounds, however it's written: "£60", "&pound;60", "&#163;60", "£60" (in JSON).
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
