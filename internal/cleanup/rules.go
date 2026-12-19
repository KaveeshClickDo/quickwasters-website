package cleanup

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// Scripts whose src contains one of these are removed, with their -extra, -before and -after companions.
var dropScriptSrc = []string{
	"/forminator/",                // the form plugin: it sends forms to WordPress; our forms post to the CMS
	"recaptcha",                   // checked by WordPress; the CMS has its own spam checks
	"cookie-law-info",             // the cookie plugin; our own banner replaces it
	"captcha-for-contact-form-7",  // a captcha plugin that calls wp-json
	"honeypot/includes/js/wpa.js", // a spam plugin for WordPress forms
	"apps.elfsight.com",           // a widget platform with no widget on any page
	"uppy",                        // an upload library from a CDN that no script uses
	"sweetalert2",                 // an alert library from a CDN that no script uses
	"embed.tawk.to",               // live chat, replaced by the AI chat
	"googletagmanager.com",        // tracking: added back after consent
	"google-analytics.com",        //
	"connect.facebook.net",        //
	"getclicky",                   //
	// The privacy policy's tab and form-check scripts, named relative to the page: they answer 404 on the live site
	// too (checked 2026-12-10), so its three sections already show one after another.
	"asset/js/privacy-policy.js", "asset/form-validation/",
}

// Inline scripts that contain one of these are removed.
var dropInlineScript = []string{
	"forminator",          // the form plugin's set-up, including its nonce call to admin-ajax.php
	"wp-json/elementskit", // ElementsKit's WordPress API address
	"Tawk_API", "fbq(", "gtag(", "clicky",
	"_gaq", // the old Google Analytics tag, on the live pages
}

// Scripts loaded from a public CDN that the theme also has locally, byte for byte the same version: the local copy is
// used, so no page loads a script from another site.
var localCopy = map[string]string{
	"https://ajax.googleapis.com/ajax/libs/jquery/3.3.1/jquery.min.js": "/wp-content/themes/clickdo-main-theme/js/jquery-3.3.1.min.js",
}

var dropLinkHref = []string{
	"cookie-law-info", "captcha-for-contact-form-7", "honeypot/includes/css/wpa.css", "apps.elfsight.com",
}

// WordPress's own links in the head.
var dropLinkRel = map[string]bool{"https://api.w.org/": true, "edituri": true, "wlwmanifest": true, "shortlink": true, "pingback": true}

var dropAlternateType = map[string]bool{
	"application/json": true, "application/rss+xml": true, "application/json+oembed": true, "text/xml+oembed": true,
}

var dropMetaName = map[string]bool{"ti-site-data": true, "generator": true}

// Comments about tracking that was taken out of the export.
var dropComment = []string{"Tawk.to", "Facebook Pixel", "google analytics", "Google tag (gtag.js)", "MonsterInsights", "No tracking code set"}

// removeWordPress removes what only works with WordPress or what tracks visitors before consent.
func removeWordPress(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	drop := func(i, j int, what string) { // remove tokens i..j
		edits = append(edits, htmlscan.Edit{Start: toks[i].Start, End: toks[j].End})
		log.Add(what, 1)
	}

	// Scripts first: which ids are dropped, so their companions go too.
	droppedIDs := map[string]bool{}
	for _, t := range toks {
		if t.Kind != htmlscan.StartTag || t.Name != "script" {
			continue
		}
		s, _ := t.Attr("src")
		if s != "" && containsAny(s, dropScriptSrc) {
			if id, ok := t.Attr("id"); ok {
				droppedIDs[strings.TrimSuffix(id, "-js")] = true
			}
		}
	}

	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch t.Kind {
		case htmlscan.Comment:
			c := string(src[t.Start:t.End])
			if strings.HasPrefix(c, "<!--googleoff") {
				// The cookie plugin's bar and settings sit between googleoff and googleon.
				end := next(toks, i+1, func(u htmlscan.Token) bool {
					return u.Kind == htmlscan.Comment && bytes.HasPrefix(src[u.Start:u.End], []byte("<!--googleon"))
				})
				if end > 0 && bytes.Contains(src[t.Start:toks[end].End], []byte("cookie-law-info-bar")) {
					drop(i, end, "removed: cookie plugin bar")
					i = end
				}
				continue
			}
			if containsAny(c, dropComment) {
				drop(i, i, "removed: comment about old tracking")
			}
		case htmlscan.StartTag:
			end := htmlscan.MatchingEnd(toks, i)
			if end < 0 {
				end = i
			}
			switch t.Name {
			case "script":
				s, hasSrc := t.Attr("src")
				id, _ := t.Attr("id")
				body := ""
				if end > i+1 {
					body = string(src[toks[i+1].Start:toks[end-1].End])
				}
				typ, _ := t.Attr("type")
				switch {
				case hasSrc && containsAny(s, dropScriptSrc):
					drop(i, end, "removed: plugin or tracking script")
				case hasSrc && localCopy[s] != "":
					for _, a := range t.Attrs {
						if a.Name == "src" {
							edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: localCopy[s]})
							log.Add("scripts: CDN copy swapped for the theme's own copy", 1)
						}
					}
				case !hasSrc && companionOf(id, droppedIDs):
					drop(i, end, "removed: settings of a removed script")
				case !hasSrc && typ != "application/ld+json" && containsAny(body, dropInlineScript):
					drop(i, end, "removed: inline plugin or tracking script")
					log.Note("removed inline script %s", describeScript(id, body))
				case !hasSrc && strings.TrimSpace(body) == "":
					drop(i, end, "removed: empty script")
				}
				i = end
			case "link":
				h, _ := t.Attr("href")
				rel, _ := t.Attr("rel")
				typ, _ := t.Attr("type")
				rel = strings.ToLower(rel)
				if containsAny(h, dropLinkHref) || dropLinkRel[rel] || (rel == "alternate" && dropAlternateType[strings.ToLower(typ)]) {
					drop(i, i, "removed: WordPress or plugin link")
				}
			case "meta":
				if n, _ := t.Attr("name"); dropMetaName[strings.ToLower(n)] {
					drop(i, i, "removed: plugin meta tag")
				}
			case "img":
				if s, _ := t.Attr("src"); strings.Contains(s, "facebook.com/tr") {
					drop(i, i, "removed: Facebook pixel image")
				}
			case "noscript":
				// The live pages wrap the Facebook pixel image in a noscript of its own.
				if bytes.Contains(src[t.Start:toks[end].End], []byte("facebook.com/tr")) {
					drop(i, end, "removed: Facebook pixel image")
					i = end
				}
			case "a":
				if h, _ := t.Attr("href"); h == "/imunify-bot-check" {
					drop(i, end, "removed: hosting bot-check link")
					i = end
				}
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// companionOf reports whether an inline script's id (x-js-extra, x-js-before, x-js-after) belongs to a dropped script.
func companionOf(id string, dropped map[string]bool) bool {
	for _, s := range []string{"-js-extra", "-js-before", "-js-after"} {
		if strings.HasSuffix(id, s) && dropped[strings.TrimSuffix(id, s)] {
			return true
		}
	}
	return false
}

func describeScript(id, body string) string {
	if id != "" {
		return "#" + id
	}
	b := strings.Join(strings.Fields(body), " ")
	if len(b) > 60 {
		b = b[:60] + "…"
	}
	return "«" + b + "»"
}

// Forminator forms by their WordPress id, and the CMS address each one now posts to.
var formNames = map[string]string{"189": "quote", "270": "contact"}

// The theme's own forms by their id, and the CMS address each one now posts to. The privacy policy's data request
// form posted to WordPress's /index.php.
var themeForms = map[string]string{"mail_form": "data-request"}

// Hidden fields that only WordPress used.
var dropHidden = map[string]bool{
	"forminator_nonce": true, "_wp_http_referer": true, "form_id": true, "page_id": true, "form_type": true,
	"current_url": true, "render_id": true, "action": true, "referer_url": true, "forminator-multifile-hidden": true,
}

// forms points each Forminator form at the CMS: the form is shown (the plugin hid it until its script ran), posts to
// /api/forms/<name> without JavaScript, loses the fields only WordPress used and the reCAPTCHA box, and gets fixed ids
// ending in "-page" (the theme's header once carried a copy of the quote form, whose ids ended without it).
func forms(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	uids := map[string]string{}
	seen := map[string]int{}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.Kind != htmlscan.StartTag || t.Name != "form" {
			continue
		}
		id, _ := t.Attr("id")
		if name, ok := themeForms[id]; ok {
			for _, a := range t.Attrs {
				if a.Name == "action" && a.ValStart >= 0 {
					edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: "/api/forms/" + name})
					log.Add("forms: theme form now posts to the CMS", 1)
				}
			}
			continue
		}
		fid, ok := strings.CutPrefix(id, "forminator-module-")
		if !ok {
			continue
		}
		end := htmlscan.MatchingEnd(toks, i)
		if end < 0 {
			log.Note("form #%s has no end tag: left as it is", id)
			continue
		}
		name := formNames[fid]
		if name == "" {
			name = "form-" + fid
			log.Note("Forminator form %s has no name yet: it posts to /api/forms/%s", fid, name)
		}
		suffix := name + "-page"
		seen[suffix]++
		if seen[suffix] > 1 {
			suffix += strings.Repeat("x", seen[suffix]-1)
		}
		if uid, _ := t.Attr("data-uid"); uid != "" {
			uids[uid] = suffix
		}

		// The form tag: no hiding style, no plugin data, an action on the CMS.
		var tag strings.Builder
		tag.WriteString("<form")
		for _, a := range t.Attrs {
			switch a.Name {
			case "action", "data-uid", "data-forminator-render":
				continue
			case "style":
				if strings.Contains(strings.ReplaceAll(a.Value, " ", ""), "display:none") {
					continue
				}
			}
			tag.WriteString(" ")
			tag.Write(src[a.Start:a.End])
		}
		tag.WriteString(` action="/api/forms/` + name + `">`)
		edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End, New: tag.String()})
		log.Add("forms: Forminator form now posts to the CMS", 1)

		for k := i + 1; k < end; k++ {
			u := toks[k]
			if u.Kind != htmlscan.StartTag {
				continue
			}
			typ, _ := u.Attr("type")
			nm, _ := u.Attr("name")
			switch {
			case u.Name == "input" && typ == "hidden" && dropHidden[nm]:
				edits = append(edits, htmlscan.Edit{Start: u.Start, End: u.End})
				log.Add("forms: WordPress-only hidden field removed", 1)
			case u.Name == "div" && u.HasClass("forminator-field-captcha"):
				e := htmlscan.MatchingEnd(toks, k)
				if e > 0 {
					edits = append(edits, htmlscan.Edit{Start: u.Start, End: toks[e].End})
					log.Add("forms: reCAPTCHA box removed", 1)
					k = e
				}
			case u.Name == "input" || u.Name == "select" || u.Name == "textarea":
				ar, _ := u.Attr("aria-required")
				_, req := u.Attr("required")
				if ar == "true" && !req {
					at := u.End - 1
					if u.SelfClosing {
						at = u.End - 2
					}
					edits = append(edits, htmlscan.Edit{Start: at, End: at, New: " required"})
					log.Add("forms: required field marked for the browser", 1)
				}
			}
		}
		i = end
	}
	out := htmlscan.Apply(src, edits)
	for uid, suffix := range uids {
		out = bytes.ReplaceAll(out, []byte(uid), []byte(suffix))
	}
	return out
}

// The site's numbers. Links are written one way (E.164), and so is the text, in the usual UK format: the London
// number is "020 3538 0765".
var telLinks = map[string]string{ // national digits → link
	"02035380765": "tel:+442035380765",
	"08005677755": "tel:+448005677755",
}

const whatsappLink = "https://wa.me/447554002511"

var whatsappNumbers = map[string]bool{"447554002511": true}

// How the text writes each number. The pages also wrote "0203 538 0765", "0203 5380765", "+44 7554 002511" and
// "0755 400 2511".
var phoneText = []struct {
	text string
	re   *regexp.Regexp
}{
	{"020 3538 0765", spacedNumber("02035380765")},
	{"0800 567 7755", spacedNumber("08005677755")},
	{"07554 002511", spacedNumber("07554002511")},
}

// spacedNumber matches a UK number in text, however it's spaced: its digits after 0, +44 or +44 (0), with a space,
// a dash or a no-break space anywhere between them.
func spacedNumber(national string) *regexp.Regexp {
	const sep = `(?:[ -]|&nbsp;|\x{a0})?`
	var b strings.Builder
	b.WriteString(`(?:\+` + sep + `44` + sep + `(?:\(0\)` + sep + `)?|0)`)
	for _, d := range national[1:] {
		b.WriteString(sep)
		b.WriteRune(d)
	}
	return regexp.MustCompile(b.String())
}

// spellNumbers writes the site's numbers in a piece of text the usual way, and returns how many it changed. A match
// with a digit right before or after it is part of another number, and stays.
func spellNumbers(s string) (string, int) {
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	n := 0
	for _, p := range phoneText {
		var b strings.Builder
		last := 0
		for _, m := range p.re.FindAllStringIndex(s, -1) {
			if m[0] > 0 && digit(s[m[0]-1]) || m[1] < len(s) && digit(s[m[1]]) || s[m[0]:m[1]] == p.text {
				continue
			}
			b.WriteString(s[last:m[0]] + p.text)
			last = m[1]
			n++
		}
		if last > 0 {
			s = b.String() + s[last:]
		}
	}
	return s, n
}

var nonDigit = regexp.MustCompile(`\D`)

// PhonesLeft counts what phones would still change in a cleaned page or part, and the numbers it doesn't know.
func PhonesLeft(src []byte) int {
	log := NewLog()
	phones(src, log)
	n := len(log.Notes)
	for _, c := range log.Counts {
		n += c
	}
	return n
}

// phones writes every phone and WhatsApp link one way, and every number in the text. Unknown numbers are left and
// reported.
func phones(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	prev := ""
	for _, t := range toks {
		switch t.Kind {
		case htmlscan.StartTag:
			prev = t.Name
			if t.Name != "a" {
				continue
			}
			for _, a := range t.Attrs {
				if a.Name != "href" {
					continue
				}
				v := a.Value
				switch {
				case strings.HasPrefix(strings.ToLower(v), "tel:"):
					raw, err := url.PathUnescape(v[4:])
					if err != nil {
						raw = v[4:]
					}
					d := nationalDigits(raw)
					link, ok := telLinks[d]
					if !ok {
						log.Note("unknown phone link left as it is: %s", v)
						continue
					}
					if link != v {
						edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: link})
						log.Add("phones: phone link written one way", 1)
					}
				case strings.Contains(v, "api.whatsapp.com/send") || strings.Contains(v, "wa.me/"):
					d := whatsappDigits(v)
					if !whatsappNumbers[d] {
						log.Note("unknown WhatsApp link left as it is: %s", v)
						continue
					}
					if v != whatsappLink {
						edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: whatsappLink})
						log.Add("phones: WhatsApp link written one way", 1)
					}
				}
			}
		case htmlscan.EndTag:
			prev = ""
		case htmlscan.Text:
			if prev == "script" || prev == "style" {
				continue
			}
			if s, n := spellNumbers(string(src[t.Start:t.End])); n > 0 {
				edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End, New: s})
				log.Add("phones: number spelled the usual way", n)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// nationalDigits turns "+44 203…", "0203 …" or "+0800 …" into "0203…".
func nationalDigits(s string) string {
	s = strings.TrimSpace(s)
	plus := strings.HasPrefix(s, "+")
	d := nonDigit.ReplaceAllString(s, "")
	switch {
	case plus && strings.HasPrefix(d, "44"):
		return "0" + d[2:]
	case strings.HasPrefix(d, "44") && len(d) == 12:
		return "0" + d[2:]
	}
	return d
}

// whatsappDigits returns the international digits of a WhatsApp link. "+44 0755…" (the 0 kept after +44, which
// WhatsApp can't open) counts as "44755…".
func whatsappDigits(link string) string {
	var d string
	if i := strings.Index(link, "wa.me/"); i >= 0 {
		p, err := url.PathUnescape(strings.SplitN(link[i+6:], "?", 2)[0])
		if err != nil {
			return ""
		}
		d = nonDigit.ReplaceAllString(p, "")
	} else {
		u, err := url.Parse(strings.ReplaceAll(link, "&amp;", "&"))
		if err != nil {
			return ""
		}
		d = nonDigit.ReplaceAllString(u.Query().Get("phone"), "")
	}
	if rest, ok := strings.CutPrefix(d, "440"); ok {
		d = "44" + rest
	}
	return d
}

// The brand is spelled "Quick Wasters". The pages also spelled it "Quickwasters": in titles, share tags,
// descriptions, headings, the logo's alternative text and the structured data.
const (
	Brand    = "Quick Wasters"
	oldBrand = "Quickwasters"
)

// Meta tags whose content names the page or the site, or describes the page.
var brandTags = map[string]bool{
	"description": true, "og:title": true, "og:description": true, "og:site_name": true,
	"twitter:title": true, "twitter:description": true,
}

// Attributes whose words people read: alternative text, tooltips and labels.
var brandAttrs = map[string]bool{"alt": true, "title": true, "aria-label": true}

// brand spells the brand one way in a page or a part: in its title, its title, description and site name tags, its
// text, and the alt, title and aria-label attributes. Addresses and handles keep the old spelling, and so do the
// reviews (the old reviews widget, and each review card of the new design), which show customers' own words and the
// business's name on Google. schema does the same in the structured data.
func brand(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	fix := func(start, end int, s string) {
		if s, n := brandName(s); n > 0 {
			edits = append(edits, htmlscan.Edit{Start: start, End: end, New: s})
			log.Add("brand: spelled Quick Wasters", n)
		}
	}
	prev := ""
	for i := 0; i < len(toks); i++ {
		switch t := toks[i]; t.Kind {
		case htmlscan.StartTag:
			if t.HasClass("wp-gr") || t.HasClass("qw-review-card") { // the reviews
				if e := htmlscan.MatchingEnd(toks, i); e > i {
					i = e
				}
				prev = ""
				continue
			}
			prev = t.Name
			name, _ := t.Attr("name")
			prop, _ := t.Attr("property")
			meta := t.Name == "meta" && (brandTags[strings.ToLower(name)] || brandTags[prop])
			for _, a := range t.Attrs {
				if a.ValStart >= 0 && (brandAttrs[a.Name] || meta && a.Name == "content") {
					fix(a.ValStart, a.ValEnd, a.Value)
				}
			}
		case htmlscan.EndTag:
			prev = ""
		case htmlscan.Text:
			if prev != "script" && prev != "style" {
				fix(t.Start, t.End, string(src[t.Start:t.End]))
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// LongDash is the "—" the site's text doesn't use (the user, 2026-12-14). The old pages' own text has it; dashes
// writes a spaced hyphen instead.
const LongDash = "—"

var longDash = regexp.MustCompile(`\s*—\s*`)

// dashes writes " - " for every long dash in a page: in its text, its attributes (descriptions, alt text) and its
// structured data alike, so a page's FAQ markup still says what the page shows. Scripts and styles are left alone.
func dashes(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	fix := func(start, end int) {
		s := string(src[start:end])
		if n := strings.Count(s, LongDash); n > 0 {
			edits = append(edits, htmlscan.Edit{Start: start, End: end, New: longDash.ReplaceAllString(s, " - ")})
			log.Add("dashes: long dash written as a hyphen", n)
		}
	}
	inside := ""
	for _, t := range toks {
		switch t.Kind {
		case htmlscan.StartTag:
			inside = t.Name
			if typ, _ := t.Attr("type"); t.Name == "script" && strings.EqualFold(typ, "application/ld+json") {
				inside = "structured data"
			}
			for _, a := range t.Attrs {
				if a.ValStart >= 0 {
					fix(a.ValStart, a.ValEnd)
				}
			}
		case htmlscan.EndTag:
			inside = ""
		case htmlscan.Text:
			if inside != "script" && inside != "style" {
				fix(t.Start, t.End)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// LongDashes counts the long dashes in a page, a part or a text file.
func LongDashes(src []byte) int { return bytes.Count(src, []byte(LongDash)) }

// OldBrand counts the places in a cleaned page or part that still spell the brand "Quickwasters": the ones brand
// would change, and the same in its JSON-LD.
func OldBrand(src []byte) int {
	log := NewLog()
	brand(src, log)
	n := log.Counts["brand: spelled Quick Wasters"]
	toks := htmlscan.Scan(src)
	for i, t := range toks {
		if typ, _ := t.Attr("type"); t.Kind == htmlscan.StartTag && t.Name == "script" && strings.EqualFold(typ, "application/ld+json") &&
			i+1 < len(toks) && toks[i+1].Kind == htmlscan.Text {
			_, k := brandName(string(src[toks[i+1].Start:toks[i+1].End]))
			n += k
		}
	}
	return n
}

// brandName spells the brand "Quick Wasters" in s, and returns how many it changed. Addresses, handles and file
// names that contain the old spelling keep it: "@Quickwasters_uk", "/pages/Quickwasters/", "%20Quickwasters",
// "Quickwasters.co.uk". A title that now names the brand twice, as "… By Quick Wasters - Quick Wasters", loses the
// ending.
func brandName(s string) (string, int) {
	var b strings.Builder
	n := 0
	rest := s
	for {
		i := strings.Index(rest, oldBrand)
		if i < 0 {
			break
		}
		j := i + len(oldBrand)
		before, after := byte(' '), byte(' ')
		if i > 0 {
			before = rest[i-1]
		}
		if j < len(rest) {
			after = rest[j]
		}
		if wordByte(before) || strings.IndexByte("/@.%", before) >= 0 || wordByte(after) || after == '/' || strings.HasPrefix(rest[j:], ".co") {
			b.WriteString(rest[:j])
		} else {
			b.WriteString(rest[:i] + Brand)
			n++
		}
		rest = rest[j:]
	}
	b.WriteString(rest)
	out := b.String()
	if n > 0 && strings.Count(out, Brand) > 1 {
		for _, end := range []string{" - " + Brand, " | " + Brand, " ~ " + Brand} {
			if strings.HasSuffix(out, end) {
				out = strings.TrimSuffix(out, end)
				break
			}
		}
	}
	return out, n
}

func wordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// TrapField names the forms' spam trap, a field people leave empty and bots fill in. The CMS reads it by this name
// and keeps a form that fills it as spam. It is no name that autofill or a password manager fills: a browser that
// filled the old one ("website") sent a person's message to spam.
const TrapField = "qw-extra"

// FormGuard goes right after the start tag of each form that posts to the CMS: its spam checks. The CMS's signed
// time stamp, which nginx writes in as it sends the page (nothing when the CMS doesn't answer), and the trap. The
// trap is out of the page's layout (hidden, and display: none in qw-parts.css), where autofill doesn't reach it and
// people never see it, while a bot reading the page's HTML still finds it. The attribute is in single quotes, so the
// include's double quotes leave it whole for the tools that read the page files.
const FormGuard = `<!--# block name="qw-no-stamp" --><!--# endblock -->` +
	`<input type="hidden" name="t" value='<!--# include virtual="/api/forms/stamp" stub="qw-no-stamp" -->'>` +
	`<div class="qw-hp" hidden aria-hidden="true"><label>Leave this empty <input type="text" name="` + TrapField + `" value="" tabindex="-1" autocomplete="off"></label></div>`

// formGuards adds FormGuard to each form that posts to the CMS.
func formGuards(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || t.Name != "form" {
			continue
		}
		if action, _ := t.Attr("action"); strings.HasPrefix(action, "/api/forms/") {
			edits = append(edits, htmlscan.Edit{Start: t.End, End: t.End, New: FormGuard})
			log.Add("forms: spam checks added", 1)
		}
	}
	return htmlscan.Apply(src, edits)
}

// PhotoScript makes customers' photos smaller in their browser before a form sends them (site/assets/js/qw-photos.js).
const PhotoScript = `<script src="/assets/js/qw-photos.js" defer></script>`

// photoScripts loads PhotoScript right after each form that posts to the CMS with a file input, so only the pages
// that take photos load it.
func photoScripts(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag || t.Name != "form" {
			continue
		}
		if action, _ := t.Attr("action"); !strings.HasPrefix(action, "/api/forms/") {
			continue
		}
		end := htmlscan.MatchingEnd(toks, i)
		if end < 0 {
			continue
		}
		for _, u := range toks[i:end] {
			if typ, _ := u.Attr("type"); u.Kind == htmlscan.StartTag && u.Name == "input" && strings.EqualFold(typ, "file") {
				edits = append(edits, htmlscan.Edit{Start: toks[end].End, End: toks[end].End, New: PhotoScript})
				log.Add("forms: photos made smaller before they're sent", 1)
				break
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// pageForms sends the forms that open a page of the site with GET. The old theme's postcode boxes post to the quote
// page, which WordPress answered with a redirect to it; nginx serves pages as files and answers a POST with 405.
func pageForms(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || t.Name != "form" {
			continue
		}
		action, _ := t.Attr("action")
		if !strings.HasPrefix(action, "/") || strings.HasPrefix(action, "//") || strings.HasPrefix(action, "/api/") {
			continue
		}
		for _, a := range t.Attrs {
			if a.Name == "method" && a.ValStart >= 0 && strings.EqualFold(a.Value, "post") {
				edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: "get"})
				log.Add("forms: form that opens a page sent with GET (a page can't take a POST)", 1)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// googleKey is a Google API key: "AIza" and 35 more characters.
var googleKey = regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}`)

// apiKeys blanks the Google API keys written into the pages. The home page's video
// strip calls the YouTube API from the browser with one; this repo is public, so
// the key stays out of it. Until the CMS fetches the videos itself, the strip
// shows its own "could not load" message.
func apiKeys(src []byte, log *Log) []byte {
	n := 0
	src = googleKey.ReplaceAllFunc(src, func([]byte) []byte { n++; return nil })
	log.Add("Google API keys removed", n)
	return src
}

func containsAny(s string, subs []string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
