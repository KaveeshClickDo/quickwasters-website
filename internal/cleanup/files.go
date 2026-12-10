package cleanup

import (
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

var (
	// Site files named inside scripts and JSON attributes, with plain or escaped slashes.
	scriptPath = regexp.MustCompile(`(?:\\?/)(?:wordpress(?:\\?/))?wp-(?:content|includes)(?:\\?/)[^"'\s)<>,;]+`)
	cssImport  = regexp.MustCompile(`@import\s+(?:url\()?\s*['"]?([^'")\s;]+)`)
	// Elementor loads its widget scripts (accordion, video…) from this folder by name, not by a tag on the page.
	elementorChunk = regexp.MustCompile(`"([a-z0-9-]*\.?[0-9a-f]{20}\.bundle\.min\.js)"`)
	// Elementor's frontend also loads some libraries itself when a widget needs them (Swiper for carousels, the
	// lightbox's dialog and share scripts and styles), building each address from its assets folder and ".min":
	// `${assets}lib/swiper/v8/swiper${min}.js?ver=8.4.5`.
	elementorLib = regexp.MustCompile("`\\$\\{\\w+\\}((?:lib|css)/[\\w./-]+?)\\$\\{\\w+\\}\\.(js|css)\\?")
)

const (
	elementorAssets = "/wp-content/plugins/elementor/assets/"
	elementorJS     = elementorAssets + "js/"
)

// Refs lists the site files (root-relative paths, decoded, without query or fragment) that a cleaned page or part
// uses: links, scripts, images, srcset lists, inline styles and file addresses inside scripts.
func Refs(src []byte) []string {
	set := map[string]bool{}
	add := func(raw string) {
		if p, ok := filePath(raw); ok {
			set[p] = true
		}
	}
	toks := htmlscan.Scan(src)
	prev := ""
	for _, t := range toks {
		switch t.Kind {
		case htmlscan.StartTag:
			prev = t.Name
			for _, a := range t.Attrs {
				switch {
				case urlAttrs[a.Name] || a.Name == "content":
					add(a.Value)
				case srcsetAttrs[a.Name]:
					for _, part := range strings.Split(a.Value, ",") {
						if f := strings.Fields(part); len(f) > 0 {
							add(f[0])
						}
					}
				case a.Name == "style":
					for _, m := range cssURL.FindAllStringSubmatch(a.Value, -1) {
						add(m[2])
					}
				default:
					for _, m := range scriptPath.FindAllString(a.Value, -1) {
						add(strings.ReplaceAll(m, `\/`, "/"))
					}
				}
			}
		case htmlscan.EndTag:
			prev = ""
		case htmlscan.Text:
			text := string(src[t.Start:t.End])
			switch prev {
			case "style":
				for _, m := range cssURL.FindAllStringSubmatch(text, -1) {
					add(m[2])
				}
			case "script":
				for _, m := range scriptPath.FindAllString(text, -1) {
					add(strings.ReplaceAll(m, `\/`, "/"))
				}
			}
		}
	}
	return sorted(set)
}

// filePath returns the decoded path of a root-relative address to a file ("/wp-content/a%20b.png?ver=1" gives
// "/wp-content/a b.png"). Page addresses ("/house-clearance/") and other sites' addresses are not files.
func filePath(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if u, ok := strings.CutPrefix(s, LiveSite); ok {
		s = u
	}
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") {
		return "", false
	}
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	base := path.Base(s)
	ext := path.Ext(base)
	if ext == "" || ext == ".html" || ext == ".php" || strings.HasSuffix(s, "/") {
		return "", false
	}
	if d, err := url.PathUnescape(s); err == nil {
		s = d
	}
	return path.Clean(s), true
}

// cssRefs lists the files a stylesheet at cssPath uses: url(…) and @import, resolved against the stylesheet.
func cssRefs(css []byte, cssPath string) []string {
	set := map[string]bool{}
	dir := path.Dir(cssPath) + "/"
	add := func(ref string) {
		ref = strings.TrimSpace(ref)
		if ref == "" || strings.HasPrefix(ref, "data:") || strings.HasPrefix(ref, "#") || strings.Contains(ref, "//") {
			return
		}
		if !strings.HasPrefix(ref, "/") {
			ref = dir + ref
		}
		if p, ok := filePath(ref); ok {
			set[p] = true
		}
	}
	for _, m := range cssURL.FindAllSubmatch(css, -1) {
		add(string(m[2]))
	}
	for _, m := range cssImport.FindAllSubmatch(css, -1) {
		add(string(m[1]))
	}
	return sorted(set)
}

// CopyFiles copies the files the pages use from the source folders (the export first, then any extra folders) into
// the site folder, following stylesheets to the fonts and images they use, Elementor's runtime to the widget scripts
// it loads by name, and Elementor's frontend to the libraries it loads itself. It returns the files found in no
// source folder.
func CopyFiles(sources []string, site string, refs []string) (copied int, missing []string, err error) {
	todo := append([]string(nil), refs...)
	done := map[string]bool{}
	miss := map[string]bool{}
	for len(todo) > 0 {
		p := todo[0]
		todo = todo[1:]
		if done[p] {
			continue
		}
		done[p] = true
		from := ""
		for _, s := range sources {
			f := filepath.Join(s, filepath.FromSlash(p))
			if st, e := os.Stat(f); e == nil && st.Mode().IsRegular() {
				from = f
				break
			}
		}
		if from == "" {
			// Our own files (/assets/…) are in the site folder already.
			if st, e := os.Stat(filepath.Join(site, filepath.FromSlash(p))); e == nil && st.Mode().IsRegular() {
				continue
			}
			miss[p] = true
			continue
		}
		if err := copyFile(from, filepath.Join(site, filepath.FromSlash(p))); err != nil {
			return copied, nil, err
		}
		copied++
		switch {
		case strings.HasSuffix(p, ".css"):
			b, err := os.ReadFile(from)
			if err != nil {
				return copied, nil, err
			}
			todo = append(todo, cssRefs(b, p)...)
		case strings.HasPrefix(p, elementorJS) && strings.HasSuffix(p, "webpack.runtime.min.js"):
			b, err := os.ReadFile(from)
			if err != nil {
				return copied, nil, err
			}
			for _, m := range elementorChunk.FindAllSubmatch(b, -1) {
				todo = append(todo, elementorJS+string(m[1]))
			}
		case strings.HasPrefix(p, elementorJS) && strings.HasSuffix(p, ".js"):
			b, err := os.ReadFile(from)
			if err != nil {
				return copied, nil, err
			}
			for _, m := range elementorLib.FindAllSubmatch(b, -1) {
				todo = append(todo, elementorAssets+string(m[1])+".min."+string(m[2]))
			}
		}
	}
	return copied, sorted(miss), nil
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// ErrNoPages is returned when the export folder has no pages.
var ErrNoPages = errors.New("no pages found")

// Excluded export files, with the reason.
var Excluded = map[string]string{
	"same-day-rubbish-removal/index.html":   "an old address that redirects to /",
	"commercial-waste-clearance/index.html": "an old address that redirects to /commercial-waste-collection/",
	"office-waste-clearance/index.html":     "an old address that redirects to /office-clearance/",
	"quote-price.html":                      "a second copy of /quote-price/ (saved from quote-price.php)",
	"blog/index.html":                       "the blog list is drawn by the CMS",
}

// ExportPages lists the pages in the export: index.html at the top and <folder>/index.html one level down.
func ExportPages(from string) ([]Page, error) {
	var pages []Page
	if _, err := os.Stat(filepath.Join(from, "index.html")); err == nil {
		pages = append(pages, Page{Path: "/", File: "index.html", Src: filepath.Join(from, "index.html")})
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		f := e.Name() + "/index.html"
		if _, err := os.Stat(filepath.Join(from, filepath.FromSlash(f))); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if _, skip := Excluded[f]; skip {
			continue
		}
		pages = append(pages, Page{Path: "/" + e.Name() + "/", File: f, Src: filepath.Join(from, filepath.FromSlash(f))})
	}
	if len(pages) == 0 {
		return nil, ErrNoPages
	}
	return pages, nil
}

// NotExported lists the live pages the export lacks: no exported page linked to them, and the export followed
// links. Their copies were saved from the live site the day the export was made, as <name>.html.
var NotExported = []string{
	"camden", "chelsea", "fulham", "hammersmith", "hackney", "ealing", "kilburn", "harrow",
	"car-battery-disposal", "clients-reviews", "view-clients", "privacy-policy",
}

// SavedPages lists the pages in NotExported, read from the folder of saved live pages. Saved pages are the live HTML
// as WordPress sent it: absolute addresses and tracking scripts still in, which the same rules clean.
func SavedPages(dir string) ([]Page, error) {
	var pages []Page
	for _, name := range NotExported {
		src := filepath.Join(dir, name+".html")
		if _, err := os.Stat(src); err != nil {
			return nil, err
		}
		pages = append(pages, Page{Path: "/" + name + "/", File: name + "/index.html", Src: src})
	}
	return pages, nil
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
