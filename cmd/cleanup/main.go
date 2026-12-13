// Command cleanup turns the WordPress export into the website: each page with include lines in place of its own
// header and footer, the shared parts themselves, and the files the pages and the blog posts use.
//
//	go run ./cmd/cleanup -from EXPORT -saved SAVED_PAGES -extra EXTRA_FILES -report out/cleanup-report.md
//
// Until the content freeze, every change to the pages is a rule in internal/cleanup, so this can run again on a
// fresh export. It writes pages, the header and footer, and files, and never deletes anything in the site folder. The
// pages rebuilt by hand in the new design (cleanup.HandBuilt) aren't written.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"quickwasters-website/internal/cleanup"
)

func main() {
	from := flag.String("from", "../quickwasters-static", "the WordPress export")
	saved := flag.String("saved", "", "the folder of pages saved from the live site (name.html), for the pages the export lacks")
	extra := flag.String("extra", "", "more folders to take files from when the export lacks them, separated by commas")
	to := flag.String("to", "site", "the website folder to write into")
	only := flag.String("pages", "", "pages to write, separated by commas: home,house-clearance,contact-us (default: every page)")
	reportFile := flag.String("report", "", "also write the report to this file")
	flag.StringVar(&copiesDir, "copies", "", "write each page's own copy of the header and footer here, to compare them")
	flag.Parse()
	if err := run(*from, *saved, *extra, *to, *only, *reportFile); err != nil {
		fmt.Fprintln(os.Stderr, "cleanup:", err)
		os.Exit(1)
	}
}

var copiesDir string

func run(from, saved, extra, to, only, reportFile string) error {
	pages, err := cleanup.ExportPages(from)
	if err != nil {
		return fmt.Errorf("reading %s: %w", from, err)
	}
	if saved != "" {
		more, err := cleanup.SavedPages(saved)
		if err != nil {
			return fmt.Errorf("reading the saved pages: %w", err)
		}
		pages = append(pages, more...)
	}
	if only != "" {
		pages, err = pick(pages, strings.Split(only, ","))
		if err != nil {
			return err
		}
	}

	var rep strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&rep, format, args...) }
	w("# Clean-up report\n\nExport: `%s` · pages: %d\n\n", filepath.ToSlash(from), len(pages))
	if saved == "" {
		w("No `-saved` folder: the %d live pages the export lacks aren't written.\n\n", len(cleanup.NotExported))
	}

	log := cleanup.NewLog()
	var results []*cleanup.Result
	for _, p := range pages {
		src, err := os.ReadFile(p.Src)
		if err != nil {
			return err
		}
		r, err := cleanup.Clean(p, src)
		if err != nil {
			w("- **Not cleaned:** %v\n", err)
			continue
		}
		results = append(results, r)
		log.Merge(r.Log)
		if copiesDir != "" {
			name := strings.Trim(strings.ReplaceAll(r.Page.Path, "/", "_"), "_")
			if name == "" {
				name = "home"
			}
			if err := os.MkdirAll(copiesDir, 0o755); err != nil {
				return err
			}
			for kind, b := range map[string][]byte{"header": r.Header, "footer": r.Footer} {
				if err := os.WriteFile(filepath.Join(copiesDir, name+"."+kind+".html"), b, 0o644); err != nil {
					return err
				}
			}
		}
	}
	if len(results) == 0 {
		return fmt.Errorf("no page could be cleaned")
	}

	// One header and one footer: the copy most pages have. Pages whose copy differs are listed for a look by hand.
	header, hOdd := common(results, func(r *cleanup.Result) []byte { return r.Header })
	footer, fOdd := common(results, func(r *cleanup.Result) []byte { return r.Footer })
	w("## Shared parts\n")
	describeOdd(w, "header", header, hOdd, func(r *cleanup.Result) []byte { return r.Header })
	describeOdd(w, "footer", footer, fOdd, func(r *cleanup.Result) []byte { return r.Footer })

	// Write the pages and the parts. The pages rebuilt by hand stay as they are.
	files := map[string][]byte{"parts/header.html": header, "parts/footer.html": footer}
	var written []*cleanup.Result
	for _, r := range results {
		if cleanup.IsHandBuilt(r.Page.File) {
			continue
		}
		files[r.Page.File] = r.HTML
		written = append(written, r)
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		out := filepath.Join(to, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(out, files[n], 0o644); err != nil {
			return err
		}
	}
	w("\n## Pages written (%d)\n", len(written))
	for _, r := range written {
		w("- `%s` → `%s`\n", r.Page.Path, r.Page.File)
	}
	w("\nRebuilt by hand in the new design, so not written: `%s`.\n", strings.Join(cleanup.HandBuilt, "`, `"))

	// The files they use, the files the pages and parts written by hand name (the new design's pictures, stylesheets
	// and scripts, the schema's logo, and the stylesheets, scripts and picture of the pages the CMS draws), the files
	// the blog posts use (the CMS draws the posts, and nginx serves their files from here), and /favicon.ico, which
	// browsers ask every site for when a page names no icon.
	set := map[string]bool{"/favicon.ico": true}
	for _, f := range cleanup.BlogFiles {
		set[f] = true
	}
	for _, n := range names {
		for _, ref := range cleanup.Refs(files[n]) {
			set[ref] = true
		}
	}
	byHand := append([]string(nil), cleanup.HandBuilt...)
	for _, p := range cleanup.OwnParts {
		byHand = append(byHand, "parts/"+p)
	}
	for _, f := range byHand {
		b, err := os.ReadFile(filepath.Join(to, filepath.FromSlash(f)))
		if err != nil {
			return fmt.Errorf("a file written by hand: %w", err)
		}
		for _, ref := range cleanup.Refs(b) {
			set[ref] = true
		}
	}
	refs := make([]string, 0, len(set))
	for r := range set {
		refs = append(refs, r)
	}
	sort.Strings(refs)
	sources := []string{from}
	for _, e := range strings.Split(extra, ",") {
		if e = strings.TrimSpace(e); e != "" {
			sources = append(sources, e)
		}
	}
	c, err := cleanup.CopyFiles(sources, to, refs)
	if err != nil {
		return err
	}
	w("\n## Files\n%d files the pages and the blog posts use were copied (stylesheets followed to their fonts and images; the blog's %d files are listed in `internal/cleanup/blog-files.txt`).\n", c.Files, len(cleanup.BlogFiles))
	if len(c.Edited) > 0 {
		w("\n**Changed on the way (%d):**\n", len(c.Edited))
		for _, e := range c.Edited {
			p, why, _ := strings.Cut(e, ": ")
			w("- `%s`: %s\n", p, why)
		}
	}
	if len(c.Missing) > 0 {
		w("\n**In no source folder (%d):** they 404 until they're found.\n", len(c.Missing))
		for _, m := range c.Missing {
			w("- `%s`\n", m)
		}
	}

	// What the rules did.
	w("\n## What the rules did\n| Rule | Times |\n|---|---|\n")
	for _, k := range log.Keys() {
		w("| %s | %d |\n", k, log.Counts[k])
	}
	if len(log.Notes) > 0 {
		w("\nNotes:\n")
		for _, n := range log.Notes {
			w("- %s\n", n)
		}
	}

	// What's left.
	totals := map[string][2]int{} // check → pages, times
	for _, n := range names {
		for k, v := range cleanup.Leftovers(files[n]) {
			t := totals[k]
			totals[k] = [2]int{t[0] + 1, t[1] + v}
		}
	}
	w("\n## Left over (files = pages and parts)\n")
	if len(totals) == 0 {
		w("Nothing.\n")
	} else {
		w("| Check | Files | Times | Cleared by |\n|---|---|---|---|\n")
		for _, c := range cleanup.Checks {
			if t, ok := totals[c.Name]; ok {
				w("| %s | %d | %d | %s |\n", c.Name, t[0], t[1], orDash(c.Later))
			}
		}
		for _, k := range []string{cleanup.LiveAddressCheck, cleanup.FormCheck} {
			if t, ok := totals[k]; ok {
				w("| %s | %d | %d | – |\n", k, t[0], t[1])
			}
		}
	}

	var out io.Writer = os.Stdout
	if reportFile != "" {
		if err := os.MkdirAll(filepath.Dir(reportFile), 0o755); err != nil {
			return err
		}
		f, err := os.Create(reportFile)
		if err != nil {
			return err
		}
		defer f.Close()
		out = io.MultiWriter(os.Stdout, f)
	}
	_, err = io.WriteString(out, rep.String())
	return err
}

// pick keeps the pages with the given addresses.
func pick(pages []cleanup.Page, want []string) ([]cleanup.Page, error) {
	byPath := map[string]cleanup.Page{}
	for _, p := range pages {
		byPath[p.Path] = p
	}
	var out []cleanup.Page
	for _, w := range want {
		// "home" or "/" is the home page; "house-clearance" and "/house-clearance/" are the same page. (Git Bash
		// on Windows rewrites arguments that start with "/", so the short form is easier there.)
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		w = strings.Trim(w, "/")
		if w == "" || w == "home" {
			w = "/"
		} else {
			w = "/" + w + "/"
		}
		p, ok := byPath[w]
		if !ok {
			return nil, fmt.Errorf("no page %s in the export (or it's left out on purpose)", w)
		}
		out = append(out, p)
	}
	return out, nil
}

// common returns the copy most results share, and the results whose copy differs. Copies are compared with runs of
// white space made one space, because the theme's page templates indent the same header differently.
func common(results []*cleanup.Result, part func(*cleanup.Result) []byte) ([]byte, []*cleanup.Result) {
	count := map[string]int{}
	first := map[string][]byte{}
	for _, r := range results {
		k := string(squash(part(r)))
		count[k]++
		if _, ok := first[k]; !ok {
			first[k] = part(r)
		}
	}
	best, bestN := "", -1
	for k, n := range count {
		if n > bestN || (n == bestN && k < best) {
			best, bestN = k, n
		}
	}
	var odd []*cleanup.Result
	for _, r := range results {
		if string(squash(part(r))) != best {
			odd = append(odd, r)
		}
	}
	return first[best], odd
}

func squash(b []byte) []byte { return []byte(strings.Join(strings.Fields(string(b)), " ")) }

func describeOdd(w func(string, ...any), name string, chosen []byte, odd []*cleanup.Result, part func(*cleanup.Result) []byte) {
	if len(odd) == 0 {
		w("- The %s is the same on every page after clean-up, apart from white space (%d bytes).\n", name, len(chosen))
		return
	}
	w("- The %s differs on %d page(s); the most common copy is used (%d bytes):\n", name, len(odd), len(chosen))
	for _, r := range odd {
		w("  - `%s`: %s\n", r.Page.Path, firstDiff(squash(chosen), squash(part(r))))
	}
}

// firstDiff shows where two copies first differ.
func firstDiff(a, b []byte) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	clip := func(s []byte) string {
		lo, hi := max(i-40, 0), min(i+60, len(s))
		if lo > len(s) {
			return ""
		}
		return strings.ReplaceAll(string(bytes.ToValidUTF8(s[lo:hi], nil)), "\n", "⏎")
	}
	return fmt.Sprintf("at byte %d: shared «%s» / this page «%s»", i, clip(a), clip(b))
}

func orDash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}
