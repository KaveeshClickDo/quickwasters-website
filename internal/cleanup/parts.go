package cleanup

import (
	"bytes"
	"slices"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// PartsStyles are the stylesheets the new design's header and footer need. They go last in every page's head, so
// where an old page's stylesheet and the parts' style the same thing, the parts' win.
var PartsStyles = []string{"/assets/vendor/fonts/open-sans-400-700.css", "/assets/vendor/fonts/anton.css", "/assets/vendor/fonts/roboto-400-700.css", "/assets/css/qw-parts.css"}

// OldPageStyles fixes the exported pages' own layout (pages that ran past the screen's edge) until each page type is
// rebuilt in the new design. It goes right before PartsStyles, after the pages' own stylesheets.
const OldPageStyles = "/assets/css/old-pages.css"

// OldHeaderFiles are the files of the theme's header, which no page needs once the new design's header replaces it:
// Max Mega Menu (its script, hoverIntent, which it needs, its stylesheet and the Genericons it offered), the theme's
// two older menus (jQueryNav and navik), its menu stylesheet and script, and WordPress's Dashicons, which only the
// mega menu used. The mega menu's Font Awesome 6 stays: ten pages' own icons use it.
var OldHeaderFiles = []string{
	"/wp-includes/js/hoverIntent.min.js",
	"/wp-content/plugins/megamenu/js/maxmegamenu.js",
	"/wp-content/plugins/megamenu-pro/assets/public.js",
	"/wp-content/uploads/maxmegamenu/style.css",
	"/wp-content/plugins/megamenu-pro/icons/genericons/genericons/genericons.css",
	"/wp-includes/css/dashicons.min.css",
	"/wp-content/themes/clickdo-main-theme/css/jQueryNav.css",
	"/wp-content/themes/clickdo-main-theme/js/jQueryNav.js",
	"/wp-content/themes/clickdo-main-theme/css/navik.menu.css",
	"/wp-content/themes/clickdo-main-theme/css/menu.css",
	"/wp-content/themes/clickdo-main-theme/js/menu.js",
}

// UnusedScripts are scripts that came back into the pages with the theme's scripts after the footer, which nothing
// uses: AOS, which the newer-template pages took from unpkg (no element is animated with it, and hm-script.js no
// longer starts it).
var UnusedScripts = []string{"https://unpkg.com/aos@2.3.1/dist/aos.js"}

// popupStyle reports whether a stylesheet link, by the id WordPress gave it, is one of the quote pop-up's: Forminator's
// stylesheets (with the WordPress buttons and the font they load), which every page loaded for the pop-up form in the
// theme's header.
func popupStyle(id string) bool {
	return strings.HasPrefix(id, "forminator-") || id == "intlTelInput-forminator-css-css" || id == "buttons-css"
}

// bodyStyles returns the <style> and <noscript> elements at the top level of the theme's header. WordPress printed
// them at the top of the body, and they're the page's: its Additional CSS (the centred page headings and the postcode
// boxes on phones), Elementor's lazy backgrounds and WPBakery's animations without JavaScript.
func bodyStyles(header []byte) [][]byte {
	toks := htmlscan.Scan(header)
	var out [][]byte
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.Kind != htmlscan.StartTag {
			continue
		}
		end := htmlscan.MatchingEnd(toks, i)
		if end < 0 {
			continue
		}
		if t.Name == "style" || t.Name == "noscript" {
			out = append(out, header[t.Start:toks[end].End])
		}
		i = end
	}
	return out
}

// oldFiles removes the files a page no longer needs: the links and scripts of OldHeaderFiles and UnusedScripts, and the
// quote pop-up's stylesheets, unless the page has a Forminator form of its own (the quote and contact pages).
func oldFiles(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	hasForm := slices.ContainsFunc(toks, func(t htmlscan.Token) bool {
		return t.Kind == htmlscan.StartTag && t.HasClass("forminator-ui")
	})
	var edits []htmlscan.Edit
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag || t.Name != "link" && t.Name != "script" {
			continue
		}
		attr := "href"
		if t.Name == "script" {
			attr = "src"
		}
		addr, _ := t.Attr(attr)
		path, _, _ := strings.Cut(addr, "?")
		id, _ := t.Attr("id")
		switch {
		case slices.Contains(OldHeaderFiles, path):
			log.Add("parts: the theme header's files removed", 1)
		case t.Name == "script" && slices.Contains(UnusedScripts, addr):
			log.Add("parts: unused scripts removed", 1)
		case t.Name == "link" && !hasForm && popupStyle(id):
			log.Add("parts: the quote pop-up's stylesheets removed", 1)
		default:
			continue
		}
		end := t.End
		if t.Name == "script" {
			if e := htmlscan.MatchingEnd(toks, i); e > i {
				end = toks[e].End
			}
		}
		start, end := wholeLine(src, t.Start, end)
		edits = append(edits, htmlscan.Edit{Start: start, End: end})
	}
	return htmlscan.Apply(src, edits)
}

// partsStyles links OldPageStyles and PartsStyles at the end of the page's head.
func partsStyles(src []byte, log *Log) []byte {
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.EndTag || t.Name != "head" {
			continue
		}
		var b bytes.Buffer
		if t.Start > 0 && src[t.Start-1] != '\n' {
			b.WriteString("\n")
		}
		for _, s := range append([]string{OldPageStyles}, PartsStyles...) {
			b.WriteString(`<link rel="stylesheet" href="` + s + `">` + "\n")
		}
		log.Add("parts: the new header and footer's stylesheets linked", 1)
		return htmlscan.Apply(src, []htmlscan.Edit{{Start: t.Start, End: t.Start, New: b.String()}})
	}
	log.Note("a page has no </head>: the new header and footer's stylesheets aren't linked")
	return src
}
