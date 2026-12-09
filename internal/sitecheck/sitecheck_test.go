// Package sitecheck tests the website folder itself: every page calls the shared parts, nothing still needs
// WordPress, every form posts to the CMS, and every file a page names is there.
package sitecheck

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"quickwasters-website/internal/cleanup"
)

const site = "../../site"

// Folders that hold files, not pages.
var notPages = []string{"parts/", "errors/", "assets/", "wp-content/", "wp-includes/", "wordpress/", "css/", "js/", "fonts/", "images/"}

func pages(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		rel, _ := filepath.Rel(site, p)
		rel = filepath.ToSlash(rel)
		for _, n := range notPages {
			if strings.HasPrefix(rel, n) {
				return nil
			}
		}
		b, err := os.ReadFile(p)
		out[rel] = b
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no pages in site/")
	}
	return out
}

func part(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(site, "parts", name))
	if err != nil || len(bytes.TrimSpace(b)) == 0 {
		t.Fatalf("part %s missing or empty: %v", name, err)
	}
	return b
}

func TestEveryPageCallsTheSharedParts(t *testing.T) {
	part(t, "header.html")
	part(t, "footer.html")
	for name, b := range pages(t) {
		s := string(b)
		h, f := strings.Count(s, cleanup.HeaderInclude), strings.Count(s, cleanup.FooterInclude)
		if h != 1 || f != 1 {
			t.Errorf("%s: %d header and %d footer include lines, want 1 each", name, h, f)
			continue
		}
		body := strings.Index(s, "<body")
		if body < 0 || strings.Index(s, cleanup.HeaderInclude) < body || strings.Index(s, cleanup.FooterInclude) < strings.Index(s, cleanup.HeaderInclude) {
			t.Errorf("%s: include lines out of place", name)
		}
		if strings.Contains(s, `id="mega-menu-wrap-primary"`) || strings.Contains(s, "<footer>") {
			t.Errorf("%s: still has its own copy of the menu or footer", name)
		}
	}
}

func TestNothingNeedsWordPress(t *testing.T) {
	files := pages(t)
	files["parts/header.html"] = part(t, "header.html")
	files["parts/footer.html"] = part(t, "footer.html")
	later := map[string]bool{}
	for _, c := range cleanup.Checks {
		if c.Later != "" {
			later[c.Name] = true
		}
	}
	for name, b := range files {
		for check, n := range cleanup.Leftovers(b) {
			if !later[check] {
				t.Errorf("%s: %s × %d", name, check, n)
			}
		}
	}
}

func TestFilesThePagesNameAreThere(t *testing.T) {
	files := pages(t)
	files["parts/header.html"] = part(t, "header.html")
	files["parts/footer.html"] = part(t, "footer.html")
	missing := map[string][]string{}
	for name, b := range files {
		for _, ref := range cleanup.Refs(b) {
			if _, err := os.Stat(filepath.Join(site, filepath.FromSlash(ref))); err != nil {
				missing[ref] = append(missing[ref], name)
			}
		}
	}
	for ref, in := range missing {
		t.Errorf("%s is named in %s but isn't in site/", ref, strings.Join(in, ", "))
	}
}
