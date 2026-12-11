package sitemap

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const page = `<!DOCTYPE html><html lang="en-GB"><head><title>House Clearance London | Quickwasters</title>
<meta name="robots" content="max-image-preview:large"><link rel="canonical" href="https://www.quickwasters.co.uk/house-clearance/">
<style>.x{color:red}</style></head>
<body><!--# include virtual="/parts/header.html" -->
<h1>House clearance</h1><p class="lead">We clear homes &amp; flats.</p>
<script>var text = "not the page's";</script><noscript>Turn on JavaScript</noscript><svg><title>icon</title></svg>
<!--# include virtual="/parts/footer.html" --></body></html>`

// What a page says decides its fingerprint, not how it is written.
func TestFingerprint(t *testing.T) {
	base := Fingerprint([]byte(page))
	for name, src := range map[string]string{
		"markup":          strings.Replace(page, `<p class="lead">`, `<p class="intro" id="x">`, 1),
		"spaces":          strings.Replace(page, "We clear homes", "We   clear\n homes", 1),
		"entity":          strings.Replace(page, "&amp;", "&#38;", 1),
		"script":          strings.Replace(page, "not the page's", "something else", 1),
		"style":           strings.Replace(page, "color:red", "color:blue", 1),
		"include line":    strings.Replace(page, "/parts/header.html", "/parts/other.html", 1),
		"noscript":        strings.Replace(page, "Turn on JavaScript", "Please turn on JavaScript", 1),
		"icon title":      strings.Replace(page, "<title>icon</title>", "<title>logo</title>", 1),
		"robots tag":      strings.Replace(page, "max-image-preview:large", "max-snippet:-1", 1),
		"before the body": strings.Replace(page, "</head>", "<meta name=\"x\" content=\"y\"></head>", 1),
	} {
		if got := Fingerprint([]byte(src)); got != base {
			t.Errorf("%s: the fingerprint changed", name)
		}
	}
	for name, src := range map[string]string{
		"title":   strings.Replace(page, "House Clearance London", "House Clearances London", 1),
		"text":    strings.Replace(page, "homes", "houses", 1),
		"heading": strings.Replace(page, "<h1>House clearance</h1>", "<h1>House clearances</h1>", 1),
	} {
		if got := Fingerprint([]byte(src)); got == base {
			t.Errorf("%s: the fingerprint didn't change", name)
		}
	}
}

func TestIndexable(t *testing.T) {
	for name, want := range map[string]bool{
		page: true,
		strings.Replace(page, "max-image-preview:large", "noindex, nofollow", 1):                                                     false,
		strings.Replace(page, `href="https://www.quickwasters.co.uk/house-clearance/"`, `href="https://www.quickwasters.co.uk/"`, 1): false,
		strings.Replace(page, `<link rel="canonical" href="https://www.quickwasters.co.uk/house-clearance/">`, "", 1):                true,
	} {
		if got := Indexable([]byte(name), "/house-clearance/"); got != want {
			t.Errorf("Indexable = %v, want %v, for %.200q", got, want, name)
		}
	}
}

func TestPages(t *testing.T) {
	site := t.TempDir()
	write := func(name, src string) {
		f := filepath.Join(site, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", strings.Replace(page, "/house-clearance/", "/", 1))
	write("house-clearance/index.html", page)
	write("prices/index.html", strings.Replace(page, "max-image-preview:large", "noindex", 1))
	write("parts/header.html", "<header>Part</header>")
	write("wp-content/plugins/x/index.html", "<p>Silence</p>")
	pages, err := Pages(site)
	var paths []string
	for _, p := range pages {
		paths = append(paths, p.Path)
	}
	if err != nil || !slices.Equal(paths, []string{"/", "/house-clearance/"}) {
		t.Errorf("Pages = %v, %v", paths, err)
	}
}

// A page keeps its date until what it says changes; a new page gets today; a page that is gone leaves.
func TestUpdate(t *testing.T) {
	old := time.Date(2024, 7, 2, 8, 43, 44, 0, time.UTC)
	now := time.Date(2026, 12, 11, 9, 30, 0, 123, time.UTC)
	dates := map[string]Date{
		"/about-us/": {Path: "/about-us/", LastMod: old, Fingerprint: "a"},
		"/prices/":   {Path: "/prices/", LastMod: old, Fingerprint: "b"},
		"/gone/":     {Path: "/gone/", LastMod: old, Fingerprint: "c"},
	}
	got, changed := Update(dates, []Page{{"/about-us/", "a"}, {"/new/", "d"}, {"/prices/", "B"}}, now)
	want := []Date{{"/about-us/", old, "a"}, {"/new/", now.Truncate(time.Second), "d"}, {"/prices/", now.Truncate(time.Second), "B"}}
	if !slices.Equal(got, want) || !slices.Equal(changed, []string{"/new/", "/prices/"}) {
		t.Errorf("Update = %v, %v", got, changed)
	}

	var b bytes.Buffer
	if err := WriteDates(&b, got); err != nil {
		t.Fatal(err)
	}
	back, err := ReadDates(&b)
	if err != nil || len(back) != 3 || back["/new/"] != want[1] {
		t.Errorf("ReadDates(WriteDates) = %v, %v", back, err)
	}
}

func TestXML(t *testing.T) {
	x := string(PagesXML([]Date{{Path: "/", LastMod: time.Date(2026, 5, 15, 11, 33, 52, 0, time.UTC)}}))
	want := "<url>\n    <loc>https://www.quickwasters.co.uk/</loc>\n    <lastmod>2026-05-15T11:33:52+00:00</lastmod>\n  </url>"
	if !strings.Contains(x, want) || strings.Contains(x, "priority") || strings.Contains(x, "changefreq") {
		t.Errorf("PagesXML:\n%s", x)
	}
	idx := string(IndexXML())
	for _, s := range []string{"<sitemapindex", "<loc>https://www.quickwasters.co.uk/sitemap-pages.xml</loc>", "<loc>https://www.quickwasters.co.uk/sitemap-blog.xml</loc>"} {
		if !strings.Contains(idx, s) {
			t.Errorf("IndexXML lacks %s", s)
		}
	}
}

// The site's sitemaps and dates.csv match its pages: after a page changes, go run ./cmd/sitemap brings them up to
// date.
func TestSiteIsUpToDate(t *testing.T) {
	const site = "../../site"
	pages, err := Pages(site)
	if err != nil || len(pages) == 0 {
		t.Fatalf("pages: %d, %v", len(pages), err)
	}
	f, err := os.Open("dates.csv")
	if err != nil {
		t.Fatal(err)
	}
	dates, err := ReadDates(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	list, changed := Update(dates, pages, time.Now())
	if len(changed) > 0 || len(list) != len(dates) {
		t.Fatalf("the sitemap is out of date (changed or new: %v; %d dates for %d pages): run go run ./cmd/sitemap", changed, len(dates), len(list))
	}
	for name, want := range map[string][]byte{"sitemap-pages.xml": PagesXML(list), "sitemap.xml": IndexXML()} {
		got, err := os.ReadFile(filepath.Join(site, name))
		if err != nil || !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want) {
			t.Errorf("site/%s is out of date (%v): run go run ./cmd/sitemap", name, err)
		}
	}
}
