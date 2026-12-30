// Package serverconf makes the server's nginx config from nginx/site.conf, the config the repo's tests check: the
// same server block, listening on 443 with the site's certificate, named for the site's address, serving the current
// release's files, and, for a test site, including the guard (a password and a noindex header on everything). The
// real site's turns the tracking tags on instead (TagsOn).
package serverconf

import (
	"fmt"
	"regexp"
	"strings"
)

// Where things are on the server: the current release's files (deploy/deploy.sh moves the link), Let's Encrypt's
// files for the site, and the test site's guard (deploy/nginx/qw-guard.conf).
const (
	SiteRoot  = "/srv/qw/website/current/site"
	GuardFile = "/etc/nginx/snippets/qw-guard.conf"
)

// TagsOn goes in the real site's config only. It sets the variable that the cookie banner's switch prints
// (cleanup.TagsSwitch), so the banner says "on" and assets/js/qw-consent.js loads the tags the visitor agrees to.
// The test site's config and nginx/site.conf on this PC leave it out, so their banner says "off" and no visit there
// reaches the tags' accounts.
const TagsOn = "    set $qw_tags on;"

// Options say whom the config is for.
type Options struct {
	Host  string // the site's address, such as staging.quickwasters.co.uk
	Guard bool   // include the test site's guard; without it (the real site), turn the tracking tags on
	From  string // what site.conf was taken from (a commit), for the first line
}

var hostRE = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// Make rewrites site.conf for the server. The three lines it changes must each be there exactly once, so a change to
// site.conf that would leave the server's config half made stops the deploy instead.
func Make(siteConf string, o Options) (string, error) {
	if !hostRE.MatchString(o.Host) {
		return "", fmt.Errorf("serverconf: %q isn't a host name", o.Host)
	}
	listen := []string{
		"    listen 443 ssl;",
		"    http2 on;",
		"    ssl_certificate /etc/letsencrypt/live/" + o.Host + "/fullchain.pem;",
		"    ssl_certificate_key /etc/letsencrypt/live/" + o.Host + "/privkey.pem;",
	}
	if o.Guard {
		listen = append(listen, "    include "+GuardFile+";")
	} else {
		listen = append(listen, TagsOn)
	}
	swaps := []struct {
		from string
		to   []string
	}{
		{"    listen 80;", listen},
		{"    server_name _;", []string{"    server_name " + o.Host + ";"}},
		{"    root /srv/site;", []string{"    root " + SiteRoot + ";"}},
	}
	var out []string
	seen := map[string]int{}
	for _, line := range strings.Split(strings.ReplaceAll(siteConf, "\r\n", "\n"), "\n") {
		swapped := false
		for _, s := range swaps {
			if line == s.from {
				seen[s.from]++
				out = append(out, s.to...)
				swapped = true
			}
		}
		if !swapped {
			out = append(out, line)
		}
	}
	for _, s := range swaps {
		if seen[s.from] != 1 {
			return "", fmt.Errorf("serverconf: nginx/site.conf should have the line %q once, and has it %d times", strings.TrimSpace(s.from), seen[s.from])
		}
	}
	from := ""
	if o.From != "" {
		from = " at " + o.From
	}
	head := "# Made from nginx/site.conf" + from + " for " + o.Host + " by cmd/serverconf (deploy/deploy.sh). A deploy writes it again.\n"
	return head + strings.Join(out, "\n"), nil
}
