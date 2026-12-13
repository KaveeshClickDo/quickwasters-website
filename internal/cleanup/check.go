package cleanup

import (
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// Check is one leftover check. Later names the task that clears it; empty means it must be zero now.
type Check struct {
	Name  string
	Re    *regexp.Regexp
	Later string
}

// Checks run on cleaned pages and parts. The same list as tools/export-check/leftovers.mjs in the planning folder,
// for the rows that must reach zero.
var Checks = []Check{
	{"admin-ajax.php (WordPress back-end calls)", regexp.MustCompile(`admin-ajax\.php`), ""},
	{"wp-json (WordPress API addresses)", regexp.MustCompile(`wp-json`), ""},
	{"xmlrpc.php", regexp.MustCompile(`xmlrpc\.php`), ""},
	{"WordPress security tokens (nonces)", regexp.MustCompile(`_wpnonce|forminator_nonce|"[^"]*nonce[^"]*"\s*:\s*"[^"]+"|"nonces"\s*:\s*\{\s*"`), ""},
	{"Forminator scripts", regexp.MustCompile(`forminator[\w./-]*\.js|forminatorFront|Forminator_Cform|ForminatorFront`), ""},
	{"tawk.to live chat", regexp.MustCompile(`tawk\.to`), ""},
	{"reCAPTCHA", regexp.MustCompile(`recaptcha|data-sitekey`), ""},
	{"cookie plugin", regexp.MustCompile(`cookie-law-info|cliSettingsPopup|Cli_Data`), ""},
	{"tracking (Facebook, Google tag, Clicky)", regexp.MustCompile(`facebook\.com/tr|fbq\(|googletagmanager\.com|google-analytics\.com|gtag\(|getclicky`), ""},
	// The fonts and files the pages took from these are the site's own copies now (SelfHosted).
	{"Google Fonts", regexp.MustCompile(`fonts\.googleapis\.com|fonts\.gstatic\.com`), ""},
	{"other font service (fonts.bunny.net)", regexp.MustCompile(`fonts\.bunny\.net`), ""},
	{"files from public CDNs", regexp.MustCompile(`cdnjs\.cloudflare\.com|cdn\.jsdelivr\.net|unpkg\.com|ajax\.googleapis\.com`), ""},
}

var liveHost = regexp.MustCompile(`(?i)quickwasters\.co\.uk`)

// The site's own copies of font files sit in folders named after the service they came from
// ("/assets/vendor/fonts/fonts.gstatic.com/s/…"); a page that names one (to preload it) doesn't load from the service.
var ownFontCopies = regexp.MustCompile(regexp.QuoteMeta(VendorDir+"fonts/") + `[\w.-]+/`)

// Leftovers counts each check in a cleaned page or part, plus the live-site addresses left outside the places that
// must keep them (canonical, og:url, og:image, twitter:image and the schema).
func Leftovers(src []byte) map[string]int {
	out := map[string]int{}
	scan := ownFontCopies.ReplaceAll(src, []byte(VendorDir+"fonts/"))
	for _, c := range Checks {
		if n := len(c.Re.FindAllIndex(scan, -1)); n > 0 {
			out[c.Name] = n
		}
	}
	if n := liveAddresses(src); n > 0 {
		out[LiveAddressCheck] = n
	}
	if n := formsNotToCMS(src); n > 0 {
		out[FormCheck] = n
	}
	return out
}

// Names of the checks that aren't simple patterns.
const (
	LiveAddressCheck = "live-site addresses (outside canonical, og and schema)"
	FormCheck        = "forms that send anywhere but the CMS or a page of the site, or POST to a page"
)

// formsNotToCMS counts forms that would still send to WordPress or fail: no action, an action outside the site, one
// that isn't the CMS's form address (/api/…) or a page of the site ("/quote-price/"; WordPress took "/index.php"), or
// a POST to a page, which nginx answers with 405 because pages are files.
func formsNotToCMS(src []byte) int {
	n := 0
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || t.Name != "form" {
			continue
		}
		a, _ := t.Attr("action")
		if i := strings.IndexAny(a, "?#"); i >= 0 {
			a = a[:i]
		}
		method, _ := t.Attr("method")
		api := strings.HasPrefix(a, "/api/")
		page := !api && strings.HasPrefix(a, "/") && !strings.HasPrefix(a, "//") && strings.HasSuffix(a, "/")
		if !(api || page) || strings.Contains(a, "wp-") || page && strings.EqualFold(method, "post") {
			n++
		}
	}
	return n
}

func liveAddresses(src []byte) int {
	n := 0
	prev, prevType := "", ""
	for _, t := range htmlscan.Scan(src) {
		switch t.Kind {
		case htmlscan.StartTag:
			prev, prevType = t.Name, ""
			if v, ok := t.Attr("type"); ok {
				prevType = strings.ToLower(v)
			}
			rel, _ := t.Attr("rel")
			prop, _ := t.Attr("property")
			name, _ := t.Attr("name")
			if strings.EqualFold(rel, "canonical") || strings.HasPrefix(prop, "og:") || strings.HasPrefix(name, "twitter:") {
				continue
			}
			for _, a := range t.Attrs {
				if a.Name == "href" && t.Name == "a" && strings.HasPrefix(a.Value, "mailto:") {
					continue // the email address, not a link to the site
				}
				n += len(liveHost.FindAllStringIndex(a.Value, -1))
			}
		case htmlscan.EndTag:
			prev = ""
		case htmlscan.Text:
			if prev == "script" && prevType != "application/ld+json" {
				n += len(liveHost.FindAllIndex(src[t.Start:t.End], -1))
			}
		}
	}
	return n
}
