// Package sitemap writes the sitemaps of the website's own pages, and keeps for each page when its content last
// changed (dates.csv in this folder). A page's date moves only when its title or visible text does, so a clean-up
// that rewrites the markup of every page moves no dates. The blog's sitemap comes from the CMS.
package sitemap

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"quickwasters-website/internal/htmlscan"
)

// SiteURL is the site's address: sitemaps list full addresses.
const SiteURL = "https://www.quickwasters.co.uk"

// NotPages are the folders of site/ that hold files, not pages.
var NotPages = []string{"parts/", "errors/", "assets/", "wp-content/", "wp-includes/", "wordpress/", "css/", "js/", "fonts/", "images/"}

// Page is a page file that search engines may index.
type Page struct {
	Path        string // "/", "/about-us/"
	Fingerprint string // of its title and visible text
}

// Date is when a page's content last changed, and its fingerprint then.
type Date struct {
	Path        string
	LastMod     time.Time
	Fingerprint string
}

// Pages reads the page files in site (its own index.html and each page folder's), by address. It leaves out a page
// marked noindex, and one whose canonical address is another page's.
func Pages(site string) ([]Page, error) {
	var out []Page
	err := filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(site, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			for _, n := range NotPages {
				if rel+"/" == n {
					return fs.SkipDir
				}
			}
			return nil
		}
		if d.Name() != "index.html" {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		path := "/" + strings.TrimSuffix(rel, "index.html")
		if Indexable(src, path) {
			out = append(out, Page{Path: path, Fingerprint: Fingerprint(src)})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

// Indexable reports whether the page at path may be in the sitemap: no noindex in its robots tag, and no canonical
// address but its own.
func Indexable(src []byte, path string) bool {
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag {
			continue
		}
		switch t.Name {
		case "meta":
			if name, _ := t.Attr("name"); strings.EqualFold(name, "robots") {
				if c, _ := t.Attr("content"); strings.Contains(strings.ToLower(c), "noindex") {
					return false
				}
			}
		case "link":
			if rel, _ := t.Attr("rel"); strings.EqualFold(rel, "canonical") {
				if href, _ := t.Attr("href"); href != SiteURL+path {
					return false
				}
			}
		}
	}
	return true
}

// unseen are the elements whose content a visitor doesn't read as the page's text.
var unseen = map[string]bool{"script": true, "style": true, "noscript": true, "template": true, "svg": true}

// Fingerprint hashes what a page says: its title and the text of its body, without markup, comments, scripts or
// styles, with entities decoded and each run of spaces made one.
func Fingerprint(src []byte) string {
	toks := htmlscan.Scan(src)
	var title string
	var text []string
	inBody := false
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.Kind == htmlscan.StartTag && t.Name == "title" && i+1 < len(toks) && toks[i+1].Kind == htmlscan.Text:
			title = string(src[toks[i+1].Start:toks[i+1].End])
			i++
		case t.Kind == htmlscan.StartTag && t.Name == "body":
			inBody = true
		case t.Kind == htmlscan.StartTag && unseen[t.Name]:
			if end := htmlscan.MatchingEnd(toks, i); end > i {
				i = end
			}
		case t.Kind == htmlscan.Text && inBody:
			text = append(text, string(src[t.Start:t.End]))
		}
	}
	words := func(s string) string { return strings.Join(strings.Fields(html.UnescapeString(s)), " ") }
	sum := sha256.Sum256([]byte(words(title) + "\n" + words(strings.Join(text, " "))))
	return hex.EncodeToString(sum[:8])
}

// Update brings the dates up to the pages: a new page, or one whose title or text changed, gets now, and a page that
// is gone is dropped. It returns the dates, by address, and the addresses whose date it set.
func Update(dates map[string]Date, pages []Page, now time.Time) (out []Date, changed []string) {
	for _, p := range pages {
		d, ok := dates[p.Path]
		if !ok || d.Fingerprint != p.Fingerprint {
			d = Date{Path: p.Path, LastMod: now.UTC().Truncate(time.Second), Fingerprint: p.Fingerprint}
			changed = append(changed, p.Path)
		}
		out = append(out, d)
	}
	return out, changed
}

// ReadDates reads dates.csv, by address.
func ReadDates(r io.Reader) (map[string]Date, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != "path,lastmod,fingerprint" {
		return nil, fmt.Errorf("dates: the header must be path,lastmod,fingerprint")
	}
	out := map[string]Date{}
	for _, r := range rows[1:] {
		t, err := time.Parse(time.RFC3339, r[1])
		if err != nil {
			return nil, fmt.Errorf("dates: %s: %w", r[0], err)
		}
		out[r[0]] = Date{Path: r[0], LastMod: t, Fingerprint: r[2]}
	}
	return out, nil
}

// WriteDates writes dates.csv.
func WriteDates(w io.Writer, dates []Date) error {
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"path", "lastmod", "fingerprint"})
	for _, d := range dates {
		_ = cw.Write([]string{d.Path, d.LastMod.UTC().Format(time.RFC3339), d.Fingerprint})
	}
	cw.Flush()
	return cw.Error()
}

// PagesXML is /sitemap-pages.xml: each page with when its content last changed, as a date and time with its time
// zone, which search engines ask for.
func PagesXML(dates []Date) []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, d := range dates {
		b.WriteString("  <url>\n    <loc>" + html.EscapeString(SiteURL+d.Path) + "</loc>\n")
		b.WriteString("    <lastmod>" + d.LastMod.UTC().Format("2006-01-02T15:04:05-07:00") + "</lastmod>\n  </url>\n")
	}
	b.WriteString("</urlset>\n")
	return []byte(b.String())
}

// IndexXML is /sitemap.xml: the pages' sitemap and the blog's, which the CMS serves.
func IndexXML() []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, s := range []string{"/sitemap-pages.xml", "/sitemap-blog.xml"} {
		b.WriteString("  <sitemap>\n    <loc>" + SiteURL + s + "</loc>\n  </sitemap>\n")
	}
	b.WriteString("</sitemapindex>\n")
	return []byte(b.String())
}
