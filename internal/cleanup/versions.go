package cleanup

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// nginx lets browsers keep the site's stylesheets and scripts for a week. So that a changed file still reaches every
// browser at once, each link to one of the site's own (under /assets/) carries a version taken from the file's
// content: "/assets/css/qw-home.css?v=1a2b3c4d". A changed file has a new address, and an unchanged one stays cached.

// OwnAsset returns the path of one of the site's own stylesheets or scripts that addr links to (a path under
// /assets/ ending in .css or .js, with or without a query), and whether addr is one.
func OwnAsset(addr string) (string, bool) {
	path, _, _ := strings.Cut(addr, "?")
	return path, strings.HasPrefix(path, "/assets/") && (strings.HasSuffix(path, ".css") || strings.HasSuffix(path, ".js"))
}

// FileVersion returns the version of a file's content: the first 8 hex digits of its SHA-256.
func FileVersion(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:4])
}

// VersionLinks gives every <link> and <script> in an HTML file that loads one of the site's own stylesheets or
// scripts the version that version returns for its path. It returns the file and how many links it changed. A link
// whose version isn't known (version returns false) is left alone.
func VersionLinks(src []byte, version func(path string) (string, bool)) ([]byte, int) {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || (t.Name != "link" && t.Name != "script") {
			continue
		}
		for _, a := range t.Attrs {
			if (a.Name != "href" && a.Name != "src") || a.ValStart < 0 {
				continue
			}
			path, ok := OwnAsset(a.Value)
			if !ok {
				continue
			}
			v, ok := version(path)
			if !ok {
				continue
			}
			if want := path + "?v=" + v; a.Value != want {
				edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: want})
			}
		}
	}
	return htmlscan.Apply(src, edits), len(edits)
}

// SiteVersions returns a function giving the version of a file in the site folder by its path ("/assets/…"), read
// once, and false for a file that isn't there.
func SiteVersions(site string) func(path string) (string, bool) {
	seen := map[string]string{}
	return func(path string) (string, bool) {
		if v, ok := seen[path]; ok {
			return v, v != ""
		}
		b, err := os.ReadFile(filepath.Join(site, filepath.FromSlash(strings.TrimPrefix(path, "/"))))
		if err == nil {
			seen[path] = FileVersion(b)
		} else {
			seen[path] = ""
		}
		return seen[path], err == nil
	}
}

// VersionSite writes the versions into every HTML file of the site folder (the pages, the parts and the error
// pages), and returns how many links it changed and in how many files.
func VersionSite(site string) (links, files int, err error) {
	version := SiteVersions(site)
	err = filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out, n := VersionLinks(b, version)
		if n == 0 {
			return nil
		}
		links += n
		files++
		return os.WriteFile(p, out, 0o644)
	})
	return links, files, err
}
