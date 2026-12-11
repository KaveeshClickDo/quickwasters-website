package cleanup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFiles writes files (slash paths → contents) under dir.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		f := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCopyFiles(t *testing.T) {
	const el = "wp-content/plugins/elementor/assets/"
	const chunk = el + "js/accordion.0123456789abcdef0123.bundle.min.js"
	export, extra, site := t.TempDir(), t.TempDir(), t.TempDir()
	saved := fileEdits
	fileEdits = map[string][]fileEdit{"/wp-content/x.js": {{Old: "AOS.init();", New: "", Why: "AOS call removed"}}}
	t.Cleanup(func() { fileEdits = saved })
	writeFiles(t, export, map[string]string{
		// A stylesheet saved from the live site: a font import from Google and one image by its live address.
		"wp-content/a.css": `@import url('https://fonts.googleapis.com/css?family=Roboto');` +
			`.a{background:url(img/b.png)}.c{background:url("https://www.quickwasters.co.uk/wp-content/img/c.png")}`,
		"wp-content/img/b.png":           "png",
		"wp-content/img/c.png":           "png c",
		"wp-content/x.js":                "a();AOS.init();b();",
		el + "js/webpack.runtime.min.js": `{1:"accordion.0123456789abcdef0123.bundle.min.js"}`,
		chunk:                            "chunk",
		// Shaped like Elementor's asset list. The lightbox's copy in uploads is only used with custom breakpoints.
		el + "js/frontend.min.js": "a={script:{swiper:{src:`${n}lib/swiper/v8/swiper${r}.js?ver=8.4.5`}}," +
			"style:{swiper:{src:`${n}lib/swiper/v8/css/swiper${r}.css?ver=8.4.5`}," +
			"lightbox:{src:c?`${e.uploadUrl}/elementor/css/custom-lightbox.min.css?ver=${o}`:`${n}css/conditionals/lightbox${r}.css?ver=${o}`}}}",
		el + "lib/swiper/v8/css/swiper.min.css": "swiper css",
	})
	writeFiles(t, extra, map[string]string{
		el + "lib/swiper/v8/swiper.min.js":       "swiper js",
		el + "css/conditionals/lightbox.min.css": "lightbox css",
		"favicon.ico":                            "icon",
	})
	// The site's own copy of the font stylesheet is in the site folder already.
	writeFiles(t, site, map[string]string{"assets/vendor/fonts/roboto.css": "our copy"})
	refs := []string{"/favicon.ico", "/wp-content/a.css", "/wp-content/x.js", "/" + el + "js/frontend.min.js", "/" + el + "js/webpack.runtime.min.js", "/wp-content/gone.js"}

	c, err := CopyFiles([]string{export, extra}, site, refs)
	if err != nil {
		t.Fatal(err)
	}
	// Besides the six asked for (one missing): the stylesheet's two images (one named by its live address), the
	// runtime's chunk and the frontend's three libraries, found in either folder.
	want := map[string]string{
		"favicon.ico": "icon",
		"wp-content/a.css": `@import url('/assets/vendor/fonts/roboto.css');` +
			`.a{background:url(img/b.png)}.c{background:url("/wp-content/img/c.png")}`,
		"wp-content/x.js":                        "a();b();",
		"wp-content/img/b.png":                   "png",
		"wp-content/img/c.png":                   "png c",
		chunk:                                    "chunk",
		el + "lib/swiper/v8/swiper.min.js":       "swiper js",
		el + "lib/swiper/v8/css/swiper.min.css":  "swiper css",
		el + "css/conditionals/lightbox.min.css": "lightbox css",
		"assets/vendor/fonts/roboto.css":         "our copy",
	}
	for p, body := range want {
		b, err := os.ReadFile(filepath.Join(site, filepath.FromSlash(p)))
		if err != nil || string(b) != body {
			t.Errorf("%s: got %q, %v; want %q", p, b, err, body)
		}
	}
	if c.Files != 11 {
		t.Errorf("copied %d files, want 11", c.Files)
	}
	wantEdited := "/wp-content/a.css: 2 address(es) to other sites changed to the site's own | /wp-content/x.js: AOS call removed"
	if got := strings.Join(c.Edited, " | "); got != wantEdited {
		t.Errorf("edited = %s\nwant %s", got, wantEdited)
	}
	if got := strings.Join(c.Missing, " "); got != "/wp-content/gone.js" {
		t.Errorf("missing = %s, want /wp-content/gone.js", got)
	}
}

// A change to a copied file whose text isn't there stops the copy, so a changed export is noticed.
func TestCopyFilesStopsWhenAnEditDoesNotFit(t *testing.T) {
	export, site := t.TempDir(), t.TempDir()
	saved := fileEdits
	fileEdits = map[string][]fileEdit{"/wp-content/x.js": {{Old: "AOS.init();", New: ""}}}
	t.Cleanup(func() { fileEdits = saved })
	writeFiles(t, export, map[string]string{"wp-content/x.js": "a();"})
	if _, err := CopyFiles([]string{export}, site, []string{"/wp-content/x.js"}); err == nil || !strings.Contains(err.Error(), "0 times") {
		t.Errorf("err = %v, want one saying the text is there 0 times", err)
	}
}

// The blog's list holds site file addresses as the pages' own references are written, once each and in order.
func TestBlogFiles(t *testing.T) {
	if got := readList("# a note\n\n/a.png\r\n  /b.png  \n"); strings.Join(got, " ") != "/a.png /b.png" {
		t.Errorf("readList = %q, want /a.png and /b.png", got)
	}
	if len(BlogFiles) == 0 {
		t.Fatal("blog-files.txt lists no files")
	}
	for i, p := range BlogFiles {
		if f, ok := filePath(p); !ok || f != p {
			t.Errorf("%q isn't a site file address as the clean-up writes them (%q, %v)", p, f, ok)
		}
		if i > 0 && p <= BlogFiles[i-1] {
			t.Errorf("%q comes after %q: the list should be sorted, each file once", p, BlogFiles[i-1])
		}
	}
}
