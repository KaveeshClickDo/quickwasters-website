// Package sitecheck tests the website folder itself: every page calls the shared parts, nothing still needs
// WordPress, every form posts to the CMS, and every file a page names is there.
package sitecheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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

// Each page's own tags: one H1, British English, and share tags for a website's page, not an article.
func TestHeadingsLanguageAndShareTags(t *testing.T) {
	for name, b := range pages(t) {
		s := string(b)
		if n := len(regexp.MustCompile(`(?i)<h1[\s>]`).FindAllString(s, -1)); n != 1 {
			t.Errorf("%s: %d H1s, want 1", name, n)
		}
		for _, want := range []*regexp.Regexp{
			regexp.MustCompile(`<html lang="en-GB"`),
			regexp.MustCompile(`<meta property="og:locale" content="en_GB"\s*/?>`), // saved live pages end tags with " />"
			regexp.MustCompile(`<meta property="og:type" content="website"\s*/?>`),
		} {
			if !want.MatchString(s) {
				t.Errorf("%s: no %s", name, want)
			}
		}
		if strings.Contains(s, `property="article:`) {
			t.Errorf("%s: article-only share tags", name)
		}
	}
}

// The structured data: the shared part describes the business and the website once, and each page's own graph
// points to them.
func TestStructuredData(t *testing.T) {
	part := ldBlocks(t, "parts/schema.html", part(t, "schema.html"))
	if len(part) != 1 {
		t.Fatalf("the schema part should hold one JSON-LD block, not %d", len(part))
	}
	shared := nodes(part[0])
	defined := map[string]bool{}
	for _, n := range shared {
		defined[str(n["@id"])] = true
	}
	for _, id := range []string{cleanup.OrganizationID, cleanup.WebSiteID} {
		if !defined[id] {
			t.Errorf("the schema part doesn't define %s", id)
		}
	}

	services := 0
	for name, b := range pages(t) {
		s := string(b)
		head := s[:max(strings.Index(s, "</head>"), 0)]
		if strings.Count(s, cleanup.SchemaInclude) != 1 || !strings.Contains(head, cleanup.SchemaInclude) {
			t.Errorf("%s: the schema part's include line should be in the head, once", name)
		}
		ids := map[string]bool{}
		for k := range defined {
			ids[k] = true
		}
		var all []map[string]any
		for _, block := range ldBlocks(t, name, b) {
			for _, n := range nodes(block) {
				all = append(all, n)
				collectIDs(n, ids)
			}
		}
		for _, n := range all {
			typ := fmt.Sprint(n["@type"])
			switch typ {
			case "Organization", "LocalBusiness", "WebSite", "Person":
				t.Errorf("%s: a %s node; the shared part has the business and the website", name, typ)
			case "Service":
				services++
			}
			walk(n, "", func(key string, v any) {
				switch x := v.(type) {
				case string:
					if key == "inLanguage" && x != cleanup.Lang {
						t.Errorf("%s: inLanguage %q", name, x)
					}
					if (key == "@id" || key == "url" || key == "item") && !strings.HasPrefix(x, cleanup.LiveSite+"/") {
						t.Errorf("%s: %s %q isn't a live address", name, key, x)
					}
					if strings.Contains(x, "/author/") || strings.Contains(x, "&#") {
						t.Errorf("%s: %q", name, x)
					}
				case map[string]any:
					if len(x) == 1 && x["@id"] != nil && !ids[str(x["@id"])] {
						t.Errorf("%s: %s points to %v, which isn't on the page or in the part", name, key, x["@id"])
					}
					switch str(x["@type"]) {
					case "AggregateRating", "Review", "Product":
						t.Errorf("%s: a %s (no ratings or products in the markup)", name, x["@type"])
					}
				}
			})
		}
	}
	if services == 0 {
		t.Error("no page has a Service node")
	}
}

// ldBlocks parses every JSON-LD block in a file.
func ldBlocks(t *testing.T, name string, b []byte) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range regexp.MustCompile(`(?s)<script type="application/ld\+json"[^>]*>(.*?)</script>`).FindAllSubmatch(b, -1) {
		var v map[string]any
		if err := json.Unmarshal(m[1], &v); err != nil {
			t.Errorf("%s: JSON-LD doesn't parse: %v", name, err)
			continue
		}
		out = append(out, v)
	}
	return out
}

// nodes returns the nodes of a JSON-LD block: its @graph, or the block itself.
func nodes(block map[string]any) []map[string]any {
	g, ok := block["@graph"].([]any)
	if !ok {
		return []map[string]any{block}
	}
	var out []map[string]any
	for _, n := range g {
		if m, ok := n.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// collectIDs adds the @id of every node defined in v (an object with an @id and a @type).
func collectIDs(v any, ids map[string]bool) {
	walk(v, "", func(_ string, x any) {
		if m, ok := x.(map[string]any); ok && m["@type"] != nil && m["@id"] != nil {
			ids[str(m["@id"])] = true
		}
	})
}

// walk calls f on v and on every value inside it, with the key it's under.
func walk(v any, key string, f func(key string, v any)) {
	f(key, v)
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			walk(val, k, f)
		}
	case []any:
		for _, val := range x {
			walk(val, key, f)
		}
	}
}

func str(v any) string { s, _ := v.(string); return s }

func TestFilesThePagesNameAreThere(t *testing.T) {
	files := pages(t)
	files["parts/header.html"] = part(t, "header.html")
	files["parts/footer.html"] = part(t, "footer.html")
	files["parts/schema.html"] = part(t, "schema.html")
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
