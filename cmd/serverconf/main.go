// Command serverconf prints the server's nginx config for the site, made from nginx/site.conf (read from stdin):
//
//	git show main:nginx/site.conf | go run ./cmd/serverconf -host staging.quickwasters.co.uk -from main
//
// deploy/deploy.sh runs it for each release. -guard=false leaves out the test site's password and noindex header,
// and turns the tracking tags on, for the real site.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"quickwasters-website/internal/serverconf"
)

func main() {
	var o serverconf.Options
	flag.StringVar(&o.Host, "host", "", "the site's address, such as staging.quickwasters.co.uk")
	flag.BoolVar(&o.Guard, "guard", true, "include the test site's guard: a password and a noindex header on everything; false (the real site) turns the tracking tags on")
	flag.StringVar(&o.From, "from", "", "what site.conf was taken from, for the first line (a commit)")
	flag.Parse()
	in, err := io.ReadAll(os.Stdin)
	if err == nil {
		var out string
		if out, err = serverconf.Make(string(in), o); err == nil {
			_, err = fmt.Println(out)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
