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
	writeFiles(t, export, map[string]string{
		"wp-content/a.css":               `.a{background:url(img/b.png)}`,
		"wp-content/img/b.png":           "png",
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
	refs := []string{"/favicon.ico", "/wp-content/a.css", "/" + el + "js/frontend.min.js", "/" + el + "js/webpack.runtime.min.js", "/wp-content/gone.js"}

	copied, missing, err := CopyFiles([]string{export, extra}, site, refs)
	if err != nil {
		t.Fatal(err)
	}
	// Besides the five asked for (one missing): the stylesheet's image, the runtime's chunk and the frontend's three
	// libraries, found in either folder.
	want := map[string]string{
		"favicon.ico":                            "icon",
		"wp-content/img/b.png":                   "png",
		chunk:                                    "chunk",
		el + "lib/swiper/v8/swiper.min.js":       "swiper js",
		el + "lib/swiper/v8/css/swiper.min.css":  "swiper css",
		el + "css/conditionals/lightbox.min.css": "lightbox css",
	}
	for p, body := range want {
		b, err := os.ReadFile(filepath.Join(site, filepath.FromSlash(p)))
		if err != nil || string(b) != body {
			t.Errorf("%s: got %q, %v; want %q", p, b, err, body)
		}
	}
	if copied != 9 {
		t.Errorf("copied %d files, want 9", copied)
	}
	if got := strings.Join(missing, " "); got != "/wp-content/gone.js" {
		t.Errorf("missing = %s, want /wp-content/gone.js", got)
	}
}
