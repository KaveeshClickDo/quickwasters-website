// Command versions writes the version of each of the site's own stylesheets and scripts into the links that load
// them, in every page, part and error page: "/assets/css/qw-home.css?v=1a2b3c4d", from the file's content. Run it
// after changing a file under site/assets/ (the clean-up runs it too); a site check fails until it has run.
//
//	go run ./cmd/versions [-site site]
package main

import (
	"flag"
	"fmt"
	"os"

	"quickwasters-website/internal/cleanup"
)

func main() {
	site := flag.String("site", "site", "the website folder")
	flag.Parse()
	links, files, err := cleanup.VersionSite(*site)
	if err != nil {
		fmt.Fprintln(os.Stderr, "versions:", err)
		os.Exit(1)
	}
	fmt.Printf("%d links in %d files given their file's version\n", links, files)
}
