// Command selfhost saves the site's own copies of the files its pages used to load from other sites (font
// stylesheets with their fonts, animate.css and one icon) under site/assets/vendor/, at the paths the clean-up points
// the pages to (cleanup.SelfHosted). A font stylesheet is saved as the font service sends it to a current browser,
// with the address of each font file changed to the site's copy.
//
//	go run ./cmd/selfhost [-to site]
//
// It overwrites what's there, so run it again only to refresh the copies or after the list changes.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"quickwasters-website/internal/cleanup"
)

// Font services choose the font format by the browser asking: this one gets WOFF2, as every current browser does.
const browser = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"

func main() {
	to := flag.String("to", "site", "the website folder")
	flag.Parse()
	if err := run(*to); err != nil {
		fmt.Fprintln(os.Stderr, "selfhost:", err)
		os.Exit(1)
	}
}

func run(to string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	var files, bytes int
	save := func(local string, b []byte) error {
		out := filepath.Join(to, filepath.FromSlash(local))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		files++
		bytes += len(b)
		return os.WriteFile(out, b, 0o644)
	}
	fetched := map[string]bool{}
	for _, addr := range sortedKeys(cleanup.SelfHosted) {
		local := cleanup.SelfHosted[addr]
		b, err := get(client, addr)
		if err != nil {
			return err
		}
		if strings.HasPrefix(local, cleanup.VendorDir+"fonts/") && strings.HasSuffix(local, ".css") {
			css, fonts, err := cleanup.LocalFontCSS(b)
			if err != nil {
				return fmt.Errorf("%s: %w", addr, err)
			}
			for _, f := range sortedKeys(fonts) {
				if fetched[f] {
					continue
				}
				fetched[f] = true
				fb, err := get(client, f)
				if err != nil {
					return err
				}
				if err := save(fonts[f], fb); err != nil {
					return err
				}
			}
			b = css
		}
		if err := save(local, b); err != nil {
			return err
		}
		fmt.Printf("%s\n  → %s\n", addr, local)
	}
	fmt.Printf("saved %d files, %d KB, under %s\n", files, bytes/1024, filepath.Join(to, filepath.FromSlash(cleanup.VendorDir)))
	return nil
}

func get(c *http.Client, addr string) ([]byte, error) {
	time.Sleep(100 * time.Millisecond) // gently, one file at a time
	req, err := http.NewRequest(http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browser)
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", addr, res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", addr, err)
	}
	if len(b) == 0 {
		return nil, fmt.Errorf("%s: empty", addr)
	}
	return b, nil
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
