// Command sitemap writes the website's sitemaps after its pages change. From the quickwasters-website folder:
//
//	go run ./cmd/sitemap
//
// It writes site/sitemap.xml (the index, which lists this sitemap and the CMS's blog sitemap), site/sitemap-pages.xml
// (every page search engines may index, with when its content last changed) and internal/sitemap/dates.csv, which
// keeps those dates. A page's date moves only when its title or visible text changes. The tests fail while any of
// the three is out of date.
//
// The first run took the old site's dates: -seed reads a CSV with address, sitemap_lastmod and wp_modified columns,
// and starts the dates over from it.
package main

import (
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"quickwasters-website/internal/sitemap"
)

const (
	siteDir   = "site"
	datesFile = "internal/sitemap/dates.csv"
)

func main() {
	seed := flag.String("seed", "", "start the dates over from the old site's: a CSV with address, sitemap_lastmod and wp_modified columns")
	flag.Parse()
	if err := run(*seed, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "sitemap:", err)
		os.Exit(1)
	}
}

func run(seed string, now time.Time) error {
	pages, err := sitemap.Pages(siteDir)
	if err != nil {
		return err
	}
	if len(pages) == 0 {
		return errors.New("no pages in site/: run this from the quickwasters-website folder")
	}
	dates := map[string]sitemap.Date{}
	if seed != "" {
		old, err := readSeed(seed)
		if err != nil {
			return err
		}
		for _, p := range pages {
			if t, ok := old[p.Path]; ok {
				dates[p.Path] = sitemap.Date{Path: p.Path, LastMod: t, Fingerprint: p.Fingerprint}
			}
		}
	} else {
		f, err := os.Open(datesFile)
		if err != nil {
			return err
		}
		dates, err = sitemap.ReadDates(f)
		f.Close()
		if err != nil {
			return err
		}
	}
	list, changed := sitemap.Update(dates, pages, now)

	var b strings.Builder
	if err := sitemap.WriteDates(&b, list); err != nil {
		return err
	}
	for name, data := range map[string][]byte{
		datesFile: []byte(b.String()),
		filepath.Join(siteDir, "sitemap-pages.xml"): sitemap.PagesXML(list),
		filepath.Join(siteDir, "sitemap.xml"):       sitemap.IndexXML(),
	} {
		if err := os.WriteFile(name, data, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("%d pages in the sitemap; %d with a new date %s\n", len(list), len(changed), strings.Join(changed, " "))
	return nil
}

// readSeed reads the old site's date for each page: its sitemap's lastmod, or else WordPress's modified time (the
// first, when an address had two items), taken as UTC.
func readSeed(file string) (map[string]time.Time, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("seed: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("seed: the file is empty")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[h] = i
	}
	for _, h := range []string{"address", "sitemap_lastmod", "wp_modified"} {
		if _, ok := col[h]; !ok {
			return nil, fmt.Errorf("seed: no %s column", h)
		}
	}
	out := map[string]time.Time{}
	for _, r := range rows[1:] {
		path, ok := strings.CutPrefix(r[col["address"]], sitemap.SiteURL)
		if !ok {
			continue
		}
		if t, err := time.Parse(time.RFC3339, r[col["sitemap_lastmod"]]); err == nil {
			out[path] = t.UTC()
		} else if f := strings.Fields(r[col["wp_modified"]]); len(f) > 0 {
			if t, err := time.Parse("2006-01-02T15:04:05", f[0]); err == nil {
				out[path] = t
			}
		}
	}
	return out, nil
}
