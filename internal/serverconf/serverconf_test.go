package serverconf

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"quickwasters-website/internal/cleanup"
)

// The repo's own nginx/site.conf, made for a test site and for the real one.
func TestMake(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "nginx", "site.conf"))
	if err != nil {
		t.Fatal(err)
	}
	conf, err := Make(string(src), Options{Host: "staging.example.test", Guard: true, From: "abc123"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Made from nginx/site.conf at abc123 for staging.example.test", "    listen 443 ssl;\n    http2 on;\n",
		"    ssl_certificate /etc/letsencrypt/live/staging.example.test/fullchain.pem;", "    include /etc/nginx/snippets/qw-guard.conf;",
		"    server_name staging.example.test;", "    root /srv/qw/website/current/site;", "    ssi on;"} {
		if !strings.Contains(conf, want) {
			t.Errorf("the config lacks %q", want)
		}
	}
	for _, gone := range []string{"listen 80;", "server_name _;", "root /srv/site;"} {
		if strings.Contains(conf, gone) {
			t.Errorf("the config still has %q", gone)
		}
	}
	if strings.Contains(conf, TagsOn) {
		t.Error("the test site's config turns the tracking tags on")
	}
	real, err := Make(string(src), Options{Host: "www.example.test"})
	if err != nil || strings.Contains(real, "qw-guard") {
		t.Fatalf("the real site's config: %v, guard included: %v", err, strings.Contains(real, "qw-guard"))
	}
	if n := strings.Count(real, TagsOn); n != 1 {
		t.Errorf("the real site's config has %q %d times, want once", TagsOn, n)
	}
}

// TagsOn sets the variable the cookie banner's switch prints, so "on" reaches the banner on the real site only.
func TestTagsOnSetsTheSwitch(t *testing.T) {
	m := regexp.MustCompile(`var="([a-z_]+)"`).FindStringSubmatch(cleanup.TagsSwitch)
	if m == nil || TagsOn != "    set $"+m[1]+" on;" {
		t.Errorf("TagsOn (%q) doesn't set the variable the switch prints (%q)", TagsOn, cleanup.TagsSwitch)
	}
}

// A site.conf without one of the lines, or with one twice, or a name that isn't a host, stops it.
func TestMakeRefuses(t *testing.T) {
	ok := "server {\n    listen 80;\n    server_name _;\n    root /srv/site;\n}\n"
	if _, err := Make(ok, Options{Host: "staging.example.test"}); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ conf, host string }{
		"no listen":    {strings.Replace(ok, "    listen 80;\n", "", 1), "staging.example.test"},
		"two roots":    {strings.Replace(ok, "    root /srv/site;\n", "    root /srv/site;\n    root /srv/site;\n", 1), "staging.example.test"},
		"not a host":   {ok, "staging.example.test; return 200"},
		"no dot":       {ok, "localhost"},
		"capitals":     {ok, "Staging.Example.test"},
		"empty":        {ok, ""},
		"trailing dot": {ok, "staging.example.test."},
	} {
		if _, err := Make(tc.conf, Options{Host: tc.host}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
