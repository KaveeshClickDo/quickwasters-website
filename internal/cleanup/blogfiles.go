package cleanup

import (
	_ "embed"
	"strings"
)

//go:embed blog-files.txt
var blogFiles string

// BlogFiles lists the files the blog posts use (blog-files.txt): the images in their text, their covers, and the
// files their text links to. The CMS draws the posts, but their files keep their old addresses (/wp-content/…), so
// nginx serves them from the site folder, as it does the pages' own files.
var BlogFiles = readList(blogFiles)

// readList returns the lines of a list, without blank lines and # comments.
func readList(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// CoverCopies are the smaller copies of a post's cover for the blog's cards and sidebar, next to the cover in the
// site folder: <cover>.w640.webp and <cover>.w1080.webp, made once by the CMS (its tools/cover-copies, with its own
// WebP encoder) and named as it names the variants of what it stores. The CMS offers them while both are there.
func CoverCopies(cover string) []string {
	return []string{cover + ".w640.webp", cover + ".w1080.webp"}
}
