package cleanup

import (
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// An image tag with no address, on its own in a comment or not: `<img class="img-responsive" src="">`. It shows
// nothing, and the alt-text list counted it.
var emptyImage = regexp.MustCompile(`(?i)<img\b[^>]*\ssrc=(?:""|'')[^>]*>`)

// emptyImages removes the image tags with no address, and the comments that hold nothing else.
func emptyImages(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		s := string(src[t.Start:t.End])
		switch {
		case t.Kind == htmlscan.StartTag && t.Name == "img" && emptyImage.MatchString(s):
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End})
			log.Add("images: tag with no address removed", 1)
		case t.Kind == htmlscan.Comment && emptyImage.MatchString(s) &&
			strings.TrimSpace(emptyImage.ReplaceAllString(strings.TrimSuffix(strings.TrimPrefix(s, "<!--"), "-->"), "")) == "":
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End})
			log.Add("images: comment holding only a tag with no address removed", 1)
		}
	}
	return htmlscan.Apply(src, edits)
}

// EmptyImageTags counts the image tags with no address in a cleaned page, in comments too.
func EmptyImageTags(src []byte) int { return len(emptyImage.FindAll(src, -1)) }
