package cleanup

import (
	"bytes"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// The site's language: British English.
const (
	Lang     = "en-GB"
	ogLocale = "en_GB"
)

// The business and the website in the structured data. They're described once, in the shared schema part
// (SchemaInclude), and each page's own nodes point to them by these ids, which the pages already used.
const (
	OrganizationID = LiveSite + "/#organization"
	WebSiteID      = LiveSite + "/#website"
)

// seo fixes what search engines and share previews read wrong, and nothing else: the page's language, its share
// tags, whether it may be indexed, its main heading (one, shown at every screen size) and its structured data.
// Titles, descriptions and text stay as they are.
func seo(src []byte, p Page, log *Log) []byte {
	src = language(src, log)
	src = shareTags(src, log)
	src = sharePicture(src, log)
	src = description(src, p, log)
	src = robots(src, p, log)
	src = headings(src, p, log)
	src = titles(src, p, log)
	src = faqMarkup(src, p, log)
	return schema(src, p, log)
}

// Pages that search engines may index, although the export marks them noindex. /prices/ was hidden because of its
// prices, which come off the site.
var indexed = map[string]bool{"/contact-us/": true, "/prices/": true, "/privacy-policy/": true}

// robots lets search engines index the pages in indexed: noindex and nofollow go from their robots tag, and its
// other values stay.
func robots(src []byte, p Page, log *Log) []byte {
	if !indexed[p.Path] {
		return src
	}
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if name, _ := t.Attr("name"); t.Kind != htmlscan.StartTag || t.Name != "meta" || !strings.EqualFold(name, "robots") {
			continue
		}
		for _, a := range t.Attrs {
			if a.Name != "content" || a.ValStart < 0 {
				continue
			}
			var keep []string
			for _, v := range strings.Split(a.Value, ",") {
				if v = strings.TrimSpace(v); v != "" && !strings.EqualFold(v, "noindex") && !strings.EqualFold(v, "nofollow") {
					keep = append(keep, v)
				}
			}
			if len(keep) == 0 {
				keep = []string{"max-image-preview:large"} // what the site's other pages say
			}
			if v := strings.Join(keep, ", "); v != a.Value {
				edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: v})
				log.Add("robots: noindex and nofollow removed", 1)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// language sets <html lang> to British English. The pages said "en".
func language(src []byte, log *Log) []byte {
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || t.Name != "html" {
			continue
		}
		for _, a := range t.Attrs {
			if a.Name == "lang" && a.ValStart >= 0 {
				if a.Value == Lang {
					return src
				}
				log.Add("language: lang en-GB", 1)
				return htmlscan.Apply(src, []htmlscan.Edit{{Start: a.ValStart, End: a.ValEnd, New: Lang}})
			}
		}
		log.Add("language: lang en-GB", 1)
		return htmlscan.Apply(src, []htmlscan.Edit{{Start: t.End - 1, End: t.End - 1, New: ` lang="` + Lang + `"`}})
	}
	return src
}

// Open Graph tags that only an article has. These pages are a business's pages, not articles.
var articleTags = map[string]bool{
	"article:published_time": true, "article:modified_time": true, "article:publisher": true,
	"article:author": true, "article:section": true, "article:tag": true,
}

// shareTags fixes the Open Graph tags that share previews read: every page is "website", not "article" (only blog
// posts are articles, and the CMS writes those), the locale is British English, and the site's name loses the dash
// the SEO plugin left after it ("Quickwasters -").
func shareTags(src []byte, log *Log) []byte {
	var edits []htmlscan.Edit
	for _, t := range htmlscan.Scan(src) {
		if t.Kind != htmlscan.StartTag || t.Name != "meta" {
			continue
		}
		prop, _ := t.Attr("property")
		if articleTags[prop] {
			edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End})
			log.Add("share tags: article-only tag removed", 1)
			continue
		}
		for _, a := range t.Attrs {
			if a.Name != "content" || a.ValStart < 0 {
				continue
			}
			v, what := a.Value, ""
			switch prop {
			case "og:type":
				v, what = "website", "share tags: og:type website, not article"
			case "og:locale":
				v, what = ogLocale, "share tags: og:locale en_GB"
			case "og:site_name":
				v, what = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "-")), "share tags: dash removed from the site name"
			}
			if what != "" && v != a.Value {
				edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: v})
				log.Add(what, 1)
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// SharePicture is the picture a link's preview shows for a page with none of its own: the home page's, from the
// live site (768 by 432), until the business sends a share photo for the whole site. The pages rebuilt by hand that
// have no picture of their own name it too.
const (
	SharePicture       = LiveSite + "/wp-content/uploads/2025/04/Quick-Wasters-Rubbish-Removal-London.jpg"
	sharePictureWidth  = "768"
	sharePictureHeight = "432"
)

// sharePicture gives a page with no share picture (og:image) SharePicture: its Open Graph tags after the page's
// og:url, and twitter:image after the page's last Twitter tag, each on a line of its own, written as the page writes
// its tags. A page with a picture of its own keeps it.
func sharePicture(src []byte, log *Log) []byte {
	toks := htmlscan.Scan(src)
	ogURL, lastTwitter := -1, -1
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag || t.Name != "meta" {
			continue
		}
		prop, _ := t.Attr("property")
		name, _ := t.Attr("name")
		switch {
		case prop == "og:image":
			return src
		case prop == "og:url":
			ogURL = i
		case strings.HasPrefix(name, "twitter:"):
			lastTwitter = i
		}
	}
	if ogURL < 0 {
		return src
	}
	edits := []htmlscan.Edit{tagsAfter(src, toks[ogURL],
		`<meta property="og:image" content="`+SharePicture+`"`,
		`<meta property="og:image:secure_url" content="`+SharePicture+`"`,
		`<meta property="og:image:width" content="`+sharePictureWidth+`"`,
		`<meta property="og:image:height" content="`+sharePictureHeight+`"`,
	)}
	if lastTwitter >= 0 {
		edits = append(edits, tagsAfter(src, toks[lastTwitter], `<meta name="twitter:image" content="`+SharePicture+`"`))
	}
	log.Add("share tags: the site's share picture added", 1)
	return htmlscan.Apply(src, edits)
}

// Descriptions for the pages that have none, in each page's own words and with no new claims: what search results
// show under a page's title, and share previews under its picture.
var descriptions = map[string]string{
	"/privacy-policy/": "Quick Wasters privacy policy and website terms of use: how our website uses cookies, and how to request the export or deletion of your data.",
}

// description gives a page in descriptions the description tags it lacks, as the other pages carry them: a
// description tag before its robots tag, og:description after og:title and twitter:description after
// twitter:title, each on a line of its own, written as the page writes its tags. Tags the page has stay as they are.
func description(src []byte, p Page, log *Log) []byte {
	text, ok := descriptions[p.Path]
	if !ok {
		return src
	}
	v := html.EscapeString(text)
	wanted := []struct {
		attr, key, by string // by: the tag it goes next to
		before        bool
	}{
		{"name", "description", "robots", true},
		{"property", "og:description", "og:title", false},
		{"name", "twitter:description", "twitter:title", false},
	}
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	for _, w := range wanted {
		has, by := false, -1
		for i, t := range toks {
			if t.Kind != htmlscan.StartTag || t.Name != "meta" {
				continue
			}
			if a, _ := t.Attr(w.attr); strings.EqualFold(a, w.key) {
				has = true
			}
			if n, _ := t.Attr("name"); strings.EqualFold(n, w.by) {
				by = i
			} else if pr, _ := t.Attr("property"); pr == w.by {
				by = i
			}
		}
		switch tag := `<meta ` + w.attr + `="` + w.key + `" content="` + v + `"`; {
		case has:
		case by < 0:
			log.Note("%s: no %s tag to put its %s by; left", p.Path, w.by, w.key)
		case w.before:
			edits = append(edits, tagsBefore(src, toks[by], tag))
		default:
			edits = append(edits, tagsAfter(src, toks[by], tag))
		}
	}
	if len(edits) > 0 {
		log.Add("descriptions: a description for a page with none", 1)
	}
	return htmlscan.Apply(src, edits)
}

// tagsAfter inserts tags, each written without its closing ">", after the tag t: each on a line of its own, with t's
// indent, line ending and close (">", "/>" or " />").
func tagsAfter(src []byte, t htmlscan.Token, tags ...string) htmlscan.Edit {
	indent, nl, end := tagStyle(src, t)
	var sb strings.Builder
	for _, s := range tags {
		sb.WriteString(nl)
		sb.Write(indent)
		sb.WriteString(s + end)
	}
	return htmlscan.Edit{Start: t.End, End: t.End, New: sb.String()}
}

// tagsBefore inserts tags as tagsAfter does, but before the tag t.
func tagsBefore(src []byte, t htmlscan.Token, tags ...string) htmlscan.Edit {
	indent, nl, end := tagStyle(src, t)
	var sb strings.Builder
	for _, s := range tags {
		sb.WriteString(s + end + nl)
		sb.Write(indent)
	}
	return htmlscan.Edit{Start: t.Start, End: t.Start, New: sb.String()}
}

// tagStyle returns how the tag t is written: the indent of its line (none if it doesn't start the line), the line
// ending before it, and its close.
func tagStyle(src []byte, t htmlscan.Token) (indent []byte, nl, end string) {
	line := bytes.LastIndexByte(src[:t.Start], '\n') + 1
	indent = src[line:t.Start]
	if len(bytes.TrimLeft(indent, " \t")) != 0 {
		indent = nil
	}
	nl = "\n"
	if line >= 2 && src[line-2] == '\r' {
		nl = "\r\n"
	}
	end, tag := ">", src[t.Start:t.End]
	switch {
	case bytes.HasSuffix(tag, []byte(" />")):
		end = " />"
	case bytes.HasSuffix(tag, []byte("/>")):
		end = "/>"
	}
	return indent, nl, end
}

// h1Fix gives an H1 to a page whose main heading isn't its first H2. The words are the page's own, from its title
// tag. It either replaces an H2 or opens the first element with a class.
type h1Fix struct {
	text      string
	replaceH2 string // the words of the H2 it replaces
	inClass   string // or: the class of the element it goes into, first
}

var h1Fixes = map[string]h1Fix{
	// The only heading is the phone-only title, which still names the page it was copied from.
	"/coverage/": {text: "London Rubbish Removal Coverage", replaceH2: "Commercial Waste Clearance"},
	// No heading at all: the H1 goes above the policy.
	"/privacy-policy/": {text: "Privacy Policy", inClass: "privacy_policy"},
}

// headings gives every page one H1, the page's main heading. Most pages without one have their main heading as the
// first H2, which becomes the H1 (classes kept, so it keeps its look where the theme styles it by class). A second
// H1 with the same words becomes an H2.
func headings(src []byte, p Page, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var h1s, h2s []int
	for i, t := range toks {
		if t.Kind == htmlscan.StartTag && (t.Name == "h1" || t.Name == "h2") {
			if t.Name == "h1" {
				h1s = append(h1s, i)
			} else {
				h2s = append(h2s, i)
			}
		}
	}
	if len(h1s) == 0 {
		if fix, ok := h1Fixes[p.Path]; ok {
			return newH1(src, toks, h2s, fix, p, log)
		}
		if len(h2s) == 0 {
			log.Note("%s: no H1 and no H2, so no H1", p.Path)
			return src
		}
		i := h2s[0]
		e := htmlscan.MatchingEnd(toks, i)
		if e < 0 {
			log.Note("%s: its first H2 has no end tag, so no H1", p.Path)
			return src
		}
		log.Add("headings: first H2 made the H1 (the page had none)", 1)
		log.Note("%s: H1 is now «%s» (its first H2)", p.Path, innerText(src, toks, i, e))
		return htmlscan.Apply(src, renameTag(toks, i, e, "h1"))
	}
	var edits []htmlscan.Edit
	first := innerText(src, toks, h1s[0], htmlscan.MatchingEnd(toks, h1s[0]))
	for _, i := range h1s[1:] {
		e := htmlscan.MatchingEnd(toks, i)
		if e < 0 || innerText(src, toks, i, e) != first {
			log.Note("%s: a second H1 with other words, left: «%s»", p.Path, innerText(src, toks, i, e))
			continue
		}
		edits = append(edits, renameTag(toks, i, e, "h2")...)
		log.Add("headings: repeated H1 made an H2", 1)
		log.Note("%s: the repeated H1 «%s» is now an H2", p.Path, first)
	}
	return htmlscan.Apply(src, edits)
}

// newH1 puts in the H1 a fix describes.
func newH1(src []byte, toks []htmlscan.Token, h2s []int, fix h1Fix, p Page, log *Log) []byte {
	h1 := "<h1>" + html.EscapeString(fix.text) + "</h1>"
	if fix.replaceH2 != "" {
		for _, i := range h2s {
			e := htmlscan.MatchingEnd(toks, i)
			if e > 0 && innerText(src, toks, i, e) == fix.replaceH2 {
				log.Add("headings: H1 added from the title tag", 1)
				log.Note("%s: H1 «%s» in place of the H2 «%s»", p.Path, fix.text, fix.replaceH2)
				return htmlscan.Apply(src, []htmlscan.Edit{{Start: toks[i].Start, End: toks[e].End, New: h1}})
			}
		}
	}
	if fix.inClass != "" {
		for _, t := range toks {
			if t.Kind == htmlscan.StartTag && t.HasClass(fix.inClass) {
				log.Add("headings: H1 added from the title tag", 1)
				log.Note("%s: H1 «%s» added", p.Path, fix.text)
				return htmlscan.Apply(src, []htmlscan.Edit{{Start: t.End, End: t.End, New: "\n" + h1}})
			}
		}
	}
	log.Note("%s: the place for its H1 wasn't found, so no H1", p.Path)
	return src
}

// renameTag changes the element toks[i]…toks[e] to another tag name, keeping its attributes and content.
func renameTag(toks []htmlscan.Token, i, e int, name string) []htmlscan.Edit {
	s, end := toks[i], toks[e]
	return []htmlscan.Edit{
		{Start: s.Start + 1, End: s.Start + 1 + len(s.Name), New: name},
		{Start: end.Start + 2, End: end.Start + 2 + len(end.Name), New: name},
	}
}

// innerText returns the words inside the element toks[i]…toks[e]: tags dropped (a <br> counts as a space), entities
// decoded, runs of white space made one space.
func innerText(src []byte, toks []htmlscan.Token, i, e int) string {
	if e < 0 {
		return ""
	}
	var b strings.Builder
	for k := i + 1; k < e; k++ {
		switch t := toks[k]; {
		case t.Kind == htmlscan.Text:
			b.Write(src[t.Start:t.End])
		case t.Kind == htmlscan.StartTag && t.Name == "br":
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(html.UnescapeString(b.String())), " ")
}

// Pages that don't offer one service, and the type of page each is. Every other page offers a service: it gets a
// Service node, and its WebPage is about that service.
var notService = map[string]string{
	"/":                 "WebPage",
	"/about-us/":        "AboutPage",
	"/contact-us/":      "ContactPage",
	"/coverage/":        "WebPage",
	"/prices/":          "WebPage",
	"/quote-price/":     "WebPage",
	"/clients-reviews/": "WebPage",
	"/view-clients/":    "WebPage",
	"/privacy-policy/":  "WebPage",
}

// Area pages: their service is rubbish removal in that area.
var areas = map[string]string{
	"/camden/": "Camden", "/chelsea/": "Chelsea", "/ealing/": "Ealing", "/fulham/": "Fulham",
	"/hackney/": "Hackney", "/hammersmith/": "Hammersmith", "/harrow/": "Harrow", "/kilburn/": "Kilburn",
}

// schema edits the page's structured data, the SEO plugin's graph:
//   - the business and the website nodes go, because the shared schema part describes them once for every page
//     (its include line goes in the head, before the page's own graph);
//   - addresses become the live addresses: the export had made them relative file names ("../index.html#website");
//   - text is decoded (the plugin wrote "&#8211;" inside the JSON) and the language is British English;
//   - a page that offers a service gets a Service node, provided by the business, and its WebPage is about it.
//
// Other JSON-LD on the page (the FAQs) is left as it is here; faqMarkup fixes the FAQs that say other things than
// their page.
func schema(src []byte, p Page, log *Log) []byte {
	toks := htmlscan.Scan(src)
	for i, t := range toks {
		if t.Kind != htmlscan.StartTag || t.Name != "script" || !t.HasClass("aioseo-schema") {
			continue
		}
		if i+1 >= len(toks) || toks[i+1].Kind != htmlscan.Text {
			break
		}
		body := toks[i+1]
		graph, err := editGraph(src[body.Start:body.End], p, firstH1(src, toks), metaDescription(toks))
		if err != nil {
			log.Note("%s: its structured data couldn't be read (%v): left as it is", p.Path, err)
			graph = bytes.TrimSpace(src[body.Start:body.End])
		} else {
			log.Add("schema: graph edited (business and website from the shared part)", 1)
		}
		return htmlscan.Apply(src, []htmlscan.Edit{
			{Start: t.Start, End: t.Start, New: SchemaInclude + "\n\t\t"},
			{Start: body.Start, End: body.End, New: "\n\t\t\t" + string(graph) + "\n\t\t"},
		})
	}
	// No graph of its own: the shared part still goes in.
	for _, t := range toks {
		if t.Kind == htmlscan.EndTag && t.Name == "head" {
			log.Note("%s: no structured data of its own", p.Path)
			return htmlscan.Apply(src, []htmlscan.Edit{{Start: t.Start, End: t.Start, New: SchemaInclude + "\n"}})
		}
	}
	log.Note("%s: no </head>, so no schema part", p.Path)
	return src
}

// editGraph returns the page's graph, edited as schema describes.
func editGraph(raw []byte, p Page, h1, description string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	nodes, ok := doc["@graph"].([]any)
	if !ok {
		return nil, errors.New("no @graph")
	}
	base := p.base()
	pageURL := LiveSite + p.Path
	var keep []any
	var webPage map[string]any
	for _, n := range nodes {
		m, ok := fixValues(n, "", base).(map[string]any)
		if !ok {
			continue
		}
		switch {
		case hasType(m, "Organization"), hasType(m, "LocalBusiness"), hasType(m, "WebSite"), hasType(m, "Person"):
			continue
		case hasType(m, "WebPage"):
			webPage = m
		}
		if _, ok := m["inLanguage"]; ok {
			m["inLanguage"] = Lang
		}
		keep = append(keep, m)
	}
	if webPage != nil {
		webPage["inLanguage"] = Lang
		if typ := notService[p.Path]; typ != "" {
			webPage["@type"] = typ
		}
		if p.Path == "/" {
			webPage["about"] = map[string]any{"@id": OrganizationID}
		}
	}
	if _, info := notService[p.Path]; !info {
		svc := map[string]any{
			"@type":       "Service",
			"@id":         pageURL + "#service",
			"serviceType": serviceType(p.Path),
			"provider":    map[string]any{"@id": OrganizationID},
			"areaServed":  "London",
			"url":         pageURL,
		}
		if h1 != "" {
			svc["name"] = h1
		}
		if description != "" {
			svc["description"] = description
		}
		if area, ok := areas[p.Path]; ok {
			svc["serviceType"] = "Rubbish removal"
			svc["areaServed"] = map[string]any{"@type": "Place", "name": area + ", London"}
		}
		keep = append(keep, svc)
		if webPage != nil {
			webPage["about"] = map[string]any{"@id": pageURL + "#service"}
		}
	}
	doc["@graph"] = keep
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	// "</" can't appear inside a script element; "<\/" is the same text in JSON.
	return bytes.ReplaceAll(bytes.TrimSpace(b.Bytes()), []byte("</"), []byte(`<\/`)), nil
}

// Keys whose value is one address.
var addressKeys = map[string]bool{"@id": true, "url": true, "item": true, "contentUrl": true, "mainEntityOfPage": true}

// fixValues decodes the text in a JSON value, makes the addresses in it live addresses, and spells the brand
// "Quick Wasters" in the rest.
func fixValues(v any, key string, base *url.URL) any {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			x[k] = fixValues(val, k, base)
		}
		return x
	case []any:
		for i := range x {
			x[i] = fixValues(x[i], key, base)
		}
		return x
	case string:
		s := html.UnescapeString(x)
		if addressKeys[key] {
			return liveAddress(base, s)
		}
		s, _ = brandName(s)
		return s
	}
	return v
}

// liveAddress returns the live address of an address on the site: "../house-clearance/index.html#webpage" on
// /house-clearance/ is "https://www.quickwasters.co.uk/house-clearance/#webpage". Other sites' addresses stay as
// they are.
func liveAddress(base *url.URL, s string) string {
	u, err := base.Parse(s)
	if err != nil {
		return s
	}
	if h := strings.ToLower(u.Hostname()); h != "www.quickwasters.co.uk" && h != "quickwasters.co.uk" {
		return s
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	out := LiveSite + pageAddress(path)
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		out += "#" + u.EscapedFragment()
	}
	return out
}

func hasType(m map[string]any, typ string) bool {
	switch t := m["@type"].(type) {
	case string:
		return t == typ
	case []any:
		for _, x := range t {
			if x == typ {
				return true
			}
		}
	}
	return false
}

// serviceType names a page's service from its address: "/house-clearance/" is "House clearance".
func serviceType(path string) string {
	s := strings.ReplaceAll(strings.Trim(path, "/"), "-", " ")
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// firstH1 returns the words of the page's first H1.
func firstH1(src []byte, toks []htmlscan.Token) string {
	for i, t := range toks {
		if t.Kind == htmlscan.StartTag && t.Name == "h1" {
			return innerText(src, toks, i, htmlscan.MatchingEnd(toks, i))
		}
	}
	return ""
}

// metaDescription returns the page's meta description, decoded.
func metaDescription(toks []htmlscan.Token) string {
	for _, t := range toks {
		if n, _ := t.Attr("name"); t.Kind == htmlscan.StartTag && t.Name == "meta" && strings.EqualFold(n, "description") {
			c, _ := t.Attr("content")
			return strings.Join(strings.Fields(html.UnescapeString(c)), " ")
		}
	}
	return ""
}
