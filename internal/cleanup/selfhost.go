package cleanup

import (
	"fmt"
	"html"
	"net/url"
	"path"
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// VendorDir holds the site's own copies of files its pages used to load from other sites.
const VendorDir = "/assets/vendor/"

// SelfHosted maps each file the pages loaded from another site to the site's own copy, saved by cmd/selfhost: the
// font stylesheets of Google Fonts and Bunny Fonts (saved with their font files) and animate.css from cdnjs. A visit
// then asks no other site for fonts or styles, which is faster and sends visitors' addresses to no one. Keys are the
// addresses with HTML entities decoded.
var SelfHosted = map[string]string{
	"https://fonts.googleapis.com/css?family=Open+Sans:400,600,700|Oswald:400,700|Raleway:400,700": VendorDir + "fonts/open-sans-oswald-raleway.css",
	"https://fonts.googleapis.com/css?family=Karla":                                                VendorDir + "fonts/karla.css",
	"https://fonts.googleapis.com/css2?family=Poppins:wght@400;700&display=swap":                   VendorDir + "fonts/poppins.css",
	"https://fonts.bunny.net/css?family=Roboto&ver=1.0":                                            VendorDir + "fonts/roboto-bunny.css",
	"https://cdnjs.cloudflare.com/ajax/libs/animate.css/4.1.1/animate.min.css":                     VendorDir + "animate.css/4.1.1/animate.min.css",
	// The pages in the new design (the home page first) use Roboto from regular to bold.
	"https://fonts.googleapis.com/css2?family=Roboto:wght@400;500;600;700&display=swap": VendorDir + "fonts/roboto-400-700.css",
	// The design's narrow headings show in Arial Narrow Bold; devices without it get Archivo Narrow Bold, which has
	// the same widths, so the headings break their lines in the same places.
	"https://fonts.googleapis.com/css2?family=Archivo+Narrow:wght@700&display=swap": VendorDir + "fonts/archivo-narrow-700.css",
}

// fontHosts serve the font files named by the font stylesheets in SelfHosted.
var fontHosts = map[string]bool{"fonts.gstatic.com": true, "fonts.bunny.net": true}

// FontFilePath returns where the site keeps its copy of a font file from one of the font services:
// "https://fonts.gstatic.com/s/poppins/v24/x.woff2" is kept at "/assets/vendor/fonts/fonts.gstatic.com/s/poppins/v24/x.woff2".
func FontFilePath(addr string) (string, bool) {
	u, err := url.Parse(addr)
	if err != nil || u.Scheme != "https" || !fontHosts[u.Host] || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	p := path.Clean(u.Path)
	if p != u.Path || !strings.HasPrefix(p, "/") || strings.Contains(p, "..") {
		return "", false
	}
	return VendorDir + "fonts/" + u.Host + p, true
}

// cssAddress finds the address in each url(…) and quoted @import of a stylesheet: group 1 is what comes before it,
// group 2 the address.
var cssAddress = regexp.MustCompile(`(url\(\s*['"]?|@import\s+['"])([^'")\s]+)`)

// replaceCSSAddresses calls change on every address in a stylesheet and puts back what it returns.
func replaceCSSAddresses(css []byte, change func(string) string) []byte {
	return cssAddress.ReplaceAllFunc(css, func(m []byte) []byte {
		g := cssAddress.FindSubmatch(m)
		return append(append([]byte{}, g[1]...), change(string(g[2]))...)
	})
}

// LocalFontCSS points a font stylesheet's font files at the site's own copies. It returns the stylesheet and each font
// file's address with the path of its copy, or an error if the stylesheet names a file the site can't keep a copy of.
func LocalFontCSS(css []byte) ([]byte, map[string]string, error) {
	files := map[string]string{}
	var other []string
	out := replaceCSSAddresses(css, func(addr string) string {
		local, ok := FontFilePath(addr)
		if !ok {
			other = append(other, addr)
			return addr
		}
		files[addr] = local
		return local
	})
	if len(other) > 0 {
		return nil, nil, fmt.Errorf("the stylesheet names files the site can't keep a copy of: %s", strings.Join(other, ", "))
	}
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("the stylesheet names no font files")
	}
	return out, files, nil
}

// liveOrigin is the live site's own address at the start of a link, in any spelling.
var liveOrigin = regexp.MustCompile(`(?i)^(?:https?:)?//(?:www\.)?quickwasters\.co\.uk(?:/|$)`)

// fixCSS changes the addresses in a copied stylesheet that lead to other sites: the live site's own address becomes a
// root-relative path (a stylesheet saved from the live site names one image so), and a file the site now keeps its
// own copy of becomes that copy's path. It returns the stylesheet and the number of addresses changed.
func fixCSS(css []byte) ([]byte, int) {
	n := 0
	out := replaceCSSAddresses(css, func(addr string) string {
		if local, ok := SelfHosted[addr]; ok {
			n++
			return local
		}
		if m := liveOrigin.FindString(addr); m != "" {
			n++
			return "/" + strings.TrimPrefix(addr[len(m):], "/")
		}
		return addr
	})
	return out, n
}

// fileEdit is a change to one copied file: Old, found exactly once, becomes New.
type fileEdit struct{ Old, New, Why string }

// fileEdits are the changes made to copied scripts. If a text isn't found exactly once, the clean-up stops, so a
// changed export is noticed.
var fileEdits = map[string][]fileEdit{
	"/wp-content/themes/clickdo-main-theme/js/hm-script.js": {{
		Old: "\n\t\tAOS.init();\n",
		New: "\n",
		Why: "AOS.init() removed: no page loads AOS any more (the newer-template pages took it from unpkg, in the scripts the shared footer replaced) and no element uses it",
	}, popupGuard[0], popupGuard[1]},
	"/js/main.js": popupGuard,
}

// popupGuard makes the theme's scripts work without the quote pop-up, which went with the theme's header: they set
// its buttons' click handlers first, and stopped at the first missing one.
var popupGuard = []fileEdit{{
	Old: "btn.onclick = function() {",
	New: "if (btn && modal) btn.onclick = function() {",
	Why: "the quote pop-up's button handler set only when the pop-up is there",
}, {
	Old: "span.onclick = function() {",
	New: "if (span && modal) span.onclick = function() {",
	Why: "the quote pop-up's close handler set only when the pop-up is there",
}}

// editFile makes the fileEdits for the file at p.
func editFile(p string, b []byte) ([]byte, []string, error) {
	var why []string
	for _, e := range fileEdits[p] {
		if n := strings.Count(string(b), e.Old); n != 1 {
			return nil, nil, fmt.Errorf("%s: the text to change is there %d times, not once: %q", p, n, e.Old)
		}
		b = []byte(strings.Replace(string(b), e.Old, e.New, 1))
		why = append(why, e.Why)
	}
	return b, why, nil
}

// earlyConnection is a link that opens a connection to another site before anything asks for it.
var earlyConnection = map[string]bool{"preconnect": true, "dns-prefetch": true}

// fontServices are the hosts the pages connected to early for fonts.
var fontServices = []string{"fonts.googleapis.com", "fonts.gstatic.com", "fonts.bunny.net"}

// selfHost points the pages' links, scripts and images at the site's own copies (SelfHosted), and removes the early
// connections to the font services, which nothing asks for any more.
func selfHost(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	swap := func(t htmlscan.Token, attr string) {
		for _, a := range t.Attrs {
			if a.Name != attr || a.ValStart < 0 {
				continue
			}
			if local, ok := SelfHosted[html.UnescapeString(strings.TrimSpace(a.Value))]; ok {
				edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: local})
				log.Add("files from other sites: the site's own copy used", 1)
			}
		}
	}
	for _, t := range toks {
		if t.Kind != htmlscan.StartTag {
			continue
		}
		switch t.Name {
		case "link":
			rel, _ := t.Attr("rel")
			if h, _ := t.Attr("href"); earlyConnection[strings.ToLower(strings.TrimSpace(rel))] && containsAny(h, fontServices) {
				start, end := wholeLine(src, t.Start, t.End)
				edits = append(edits, htmlscan.Edit{Start: start, End: end})
				log.Add("removed: early connection to a font service", 1)
				continue
			}
			swap(t, "href")
		case "img", "script":
			swap(t, "src")
		}
	}
	return htmlscan.Apply(src, edits)
}

// wholeLine widens src[start:end] to its whole line, line break included, when nothing else is on that line, so
// removing a tag leaves no empty line behind.
func wholeLine(src []byte, start, end int) (int, int) {
	s := start
	for s > 0 && (src[s-1] == ' ' || src[s-1] == '\t') {
		s--
	}
	if s > 0 && src[s-1] != '\n' {
		return start, end
	}
	e := end
	for e < len(src) && (src[e] == ' ' || src[e] == '\t') {
		e++
	}
	switch {
	case e+1 < len(src) && src[e] == '\r' && src[e+1] == '\n':
		return s, e + 2
	case e < len(src) && src[e] == '\n':
		return s, e + 1
	}
	return start, end
}
