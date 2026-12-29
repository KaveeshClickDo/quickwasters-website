package cleanup

import (
	"encoding/json"
	"html"
	"strings"
	"testing"
)

// A service page shaped like the export: the SEO plugin's tags and graph, with the export's relative addresses, and
// its main heading as the first H2.
const seoPage = `<!doctype html>
<html lang="en"><head>
<title>House Clearance London - Quickwasters</title>
<meta name="description" content="House clearance &amp; junk removal in London.">
<meta property="og:locale" content="en_US">
<meta property="og:site_name" content="Quickwasters -">
<meta property="og:type" content="article">
<meta property="article:published_time" content="2024-07-22T09:22:46+00:00">
<meta property="article:publisher" content="https://www.facebook.com/pages/Quickwasters/293647087429778?fref=ts">
		<script type="application/ld+json" class="aioseo-schema">
			{"@context":"https:\/\/schema.org","@graph":[{"@type":"BreadcrumbList","@id":"..\/house-clearance\/index.html#breadcrumblist","itemListElement":[{"@type":"ListItem","@id":"..\/index.html#listItem","position":1,"name":"Home","item":"..\/index.html"},{"@type":"ListItem","@id":"..\/house-clearance\/index.html#listItem","position":2,"name":"House Clearance London &#8211; Residential"}]},{"@type":"Organization","@id":"..\/index.html#organization","name":"Quick Wasters","url":"..\/index.html"},{"@type":"WebPage","@id":"..\/house-clearance\/index.html#webpage","url":"..\/house-clearance\/index.html","name":"House Clearance","inLanguage":"en-US","isPartOf":{"@id":"..\/index.html#website"},"breadcrumb":{"@id":"..\/house-clearance\/index.html#breadcrumblist"},"image":{"@type":"ImageObject","url":"..\/wp-content\/uploads\/2024\/07\/a.jpg"}},{"@type":"WebSite","@id":"..\/index.html#website","url":"..\/index.html","name":"Quickwasters","inLanguage":"en-US","publisher":{"@id":"..\/index.html#organization"}}]}
		</script>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"FAQPage","mainEntity":[]}</script>
</head><body>
<div id="mega-menu-wrap-primary"><ul><li><a href="../index.html">Home</a></li></ul></div>
<h2 class="elementor-heading-title">House Clearance <span>London</span> &#8211; Residential</h2>
<h2>Why us</h2>
<footer></footer>
</body></html>`

func cleanSEO(t *testing.T, path, file string) *Result {
	t.Helper()
	r, err := Clean(Page{Path: path, File: file}, []byte(seoPage))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestLanguageAndShareTags(t *testing.T) {
	page := string(cleanSEO(t, "/house-clearance/", "house-clearance/index.html").HTML)
	for _, want := range []string{
		`<html lang="en-GB">`,
		`<meta property="og:locale" content="en_GB">`,
		`<meta property="og:site_name" content="Quick Wasters">`,
		`<meta property="og:type" content="website">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page, "article:") {
		t.Error("article-only tags are still there")
	}
}

// A page with no share picture gets the site's, written as the page writes its tags; a page with its own keeps it.
func TestSharePicture(t *testing.T) {
	pic := SharePicture
	for _, c := range []struct{ name, page, want string }{{
		name: "a saved live page: tabs, CRLF and ' />'",
		page: "<head>\r\n\t\t<meta property=\"og:url\" content=\"https://www.quickwasters.co.uk/camden/\" />\r\n" +
			"\t\t<meta name=\"twitter:card\" content=\"summary\" />\r\n\t\t<meta name=\"twitter:creator\" content=\"@Quickwasters_uk\" />\r\n</head>",
		want: "<head>\r\n\t\t<meta property=\"og:url\" content=\"https://www.quickwasters.co.uk/camden/\" />\r\n" +
			"\t\t<meta property=\"og:image\" content=\"" + pic + "\" />\r\n" +
			"\t\t<meta property=\"og:image:secure_url\" content=\"" + pic + "\" />\r\n" +
			"\t\t<meta property=\"og:image:width\" content=\"768\" />\r\n" +
			"\t\t<meta property=\"og:image:height\" content=\"432\" />\r\n" +
			"\t\t<meta name=\"twitter:card\" content=\"summary\" />\r\n\t\t<meta name=\"twitter:creator\" content=\"@Quickwasters_uk\" />\r\n" +
			"\t\t<meta name=\"twitter:image\" content=\"" + pic + "\" />\r\n</head>",
	}, {
		name: "spaces, LF and '>', with a Twitter tag over two lines",
		page: "  <meta property=\"og:url\" content=\"https://www.quickwasters.co.uk/x/\">\n" +
			"  <meta name=\"twitter:description\"\n    content=\"X.\">\n</head>",
		want: "  <meta property=\"og:url\" content=\"https://www.quickwasters.co.uk/x/\">\n" +
			"  <meta property=\"og:image\" content=\"" + pic + "\">\n" +
			"  <meta property=\"og:image:secure_url\" content=\"" + pic + "\">\n" +
			"  <meta property=\"og:image:width\" content=\"768\">\n" +
			"  <meta property=\"og:image:height\" content=\"432\">\n" +
			"  <meta name=\"twitter:description\"\n    content=\"X.\">\n" +
			"  <meta name=\"twitter:image\" content=\"" + pic + "\">\n</head>",
	}, {
		name: "a page with its own picture",
		page: `<meta property="og:url" content="https://www.quickwasters.co.uk/sofa-removal/"><meta property="og:image" content="https://www.quickwasters.co.uk/a.jpg"><meta name="twitter:card" content="summary">`,
		want: `<meta property="og:url" content="https://www.quickwasters.co.uk/sofa-removal/"><meta property="og:image" content="https://www.quickwasters.co.uk/a.jpg"><meta name="twitter:card" content="summary">`,
	}, {
		name: "no og:url to put it after",
		page: `<meta name="twitter:card" content="summary">`,
		want: `<meta name="twitter:card" content="summary">`,
	}} {
		if got := string(sharePicture([]byte(c.page), NewLog())); got != c.want {
			t.Errorf("%s:\ngot  %q\nwant %q", c.name, got, c.want)
		}
	}
}

// A page in descriptions gets the description tags it lacks, where the other pages carry them; a page that has them,
// or isn't in descriptions, keeps its own.
func TestDescription(t *testing.T) {
	text := html.EscapeString(descriptions["/privacy-policy/"])
	page := "\t\t<!-- All in One SEO 5.0.6.1 - aioseo.com -->\r\n" +
		"\t<meta name=\"robots\" content=\"max-image-preview:large\" />\r\n" +
		"\t\t<meta property=\"og:title\" content=\"Privacy Policy - Quick Wasters\" />\r\n" +
		"\t\t<meta name=\"twitter:title\" content=\"Privacy Policy - Quick Wasters\" />\r\n"
	want := "\t\t<!-- All in One SEO 5.0.6.1 - aioseo.com -->\r\n" +
		"\t<meta name=\"description\" content=\"" + text + "\" />\r\n" +
		"\t<meta name=\"robots\" content=\"max-image-preview:large\" />\r\n" +
		"\t\t<meta property=\"og:title\" content=\"Privacy Policy - Quick Wasters\" />\r\n" +
		"\t\t<meta property=\"og:description\" content=\"" + text + "\" />\r\n" +
		"\t\t<meta name=\"twitter:title\" content=\"Privacy Policy - Quick Wasters\" />\r\n" +
		"\t\t<meta name=\"twitter:description\" content=\"" + text + "\" />\r\n"
	if got := string(description([]byte(page), Page{Path: "/privacy-policy/"}, NewLog())); got != want {
		t.Errorf("the privacy policy:\ngot  %q\nwant %q", got, want)
	}
	if got := string(description([]byte(want), Page{Path: "/privacy-policy/"}, NewLog())); got != want {
		t.Errorf("a page with the tags got more:\n%q", got)
	}
	if got := string(description([]byte(page), Page{Path: "/camden/"}, NewLog())); got != page {
		t.Errorf("a page not in descriptions changed:\n%q", got)
	}
	for path, d := range descriptions {
		if n := len([]rune(d)); n < 70 || n > 160 {
			t.Errorf("%s: a description of %d characters; search results show about 150", path, n)
		}
	}
}

func TestRobots(t *testing.T) {
	const page = `<head><meta name="robots" content="noindex, nofollow, max-snippet:-1, max-image-preview:large" /></head>`
	log := NewLog()
	got := string(robots([]byte(page), Page{Path: "/prices/"}, log))
	if want := `<meta name="robots" content="max-snippet:-1, max-image-preview:large" />`; !strings.Contains(got, want) {
		t.Errorf("/prices/: got %s, want %s", got, want)
	}
	if got := string(robots([]byte(`<meta name="robots" content="noindex,nofollow">`), Page{Path: "/contact-us/"}, log)); got != `<meta name="robots" content="max-image-preview:large">` {
		t.Errorf("/contact-us/ with only noindex and nofollow: got %s", got)
	}
	// Any other page keeps its tag as it is.
	if got := string(robots([]byte(page), Page{Path: "/house-clearance/"}, log)); got != page {
		t.Errorf("/house-clearance/ changed: %s", got)
	}
}

func TestFirstH2BecomesTheH1(t *testing.T) {
	page := string(cleanSEO(t, "/house-clearance/", "house-clearance/index.html").HTML)
	if !strings.Contains(page, `<h1 class="elementor-heading-title">House Clearance <span>London</span> &#8211; Residential</h1>`) {
		t.Errorf("the first H2 wasn't made the H1, with its class and content:\n%s", page)
	}
	if strings.Count(page, "<h1") != 1 || !strings.Contains(page, `<h2>Why us</h2>`) {
		t.Errorf("want exactly one H1 and the other H2s left as they are:\n%s", page)
	}
	// On the old template, the only H2 can be the phone-only title, as on /view-clients/.
	got := string(headings([]byte(`<div class="page-mobile-title visible-xs"><h2>Our Clients</h2></div>`), Page{Path: "/view-clients/"}, NewLog()))
	if got != `<div class="page-mobile-title visible-xs"><h1>Our Clients</h1></div>` {
		t.Errorf("view-clients: got %s", got)
	}
}

func TestRepeatedH1BecomesAnH2(t *testing.T) {
	log := NewLog()
	got := string(headings([]byte(`<h1>Clients Reviews</h1><p>x</p><h1>Clients Reviews</h1><h1>Other</h1>`), Page{Path: "/x/"}, log))
	if got != `<h1>Clients Reviews</h1><p>x</p><h2>Clients Reviews</h2><h1>Other</h1>` {
		t.Errorf("got %s", got)
	}
}

func TestH1Fixes(t *testing.T) {
	log := NewLog()
	got := string(headings([]byte(`<div class="page-mobile-title"><h2>Commercial Waste Clearance</h2></div><h3>Map</h3>`), Page{Path: "/coverage/"}, log))
	if got != `<div class="page-mobile-title"><h1>London Rubbish Removal Coverage</h1></div><h3>Map</h3>` {
		t.Errorf("coverage: got %s", got)
	}
	got = string(headings([]byte(`<div class="col-sm-9 privacy_policy"><div>Policy</div></div>`), Page{Path: "/privacy-policy/"}, log))
	if got != "<div class=\"col-sm-9 privacy_policy\">\n<h1>Privacy Policy</h1><div>Policy</div></div>" {
		t.Errorf("privacy policy: got %s", got)
	}
}

// graphOf returns the nodes of the page's edited graph, by type.
func graphOf(t *testing.T, page string) map[string]map[string]any {
	t.Helper()
	start := strings.Index(page, `class="aioseo-schema">`)
	if start < 0 {
		t.Fatal("no graph")
	}
	start += len(`class="aioseo-schema">`)
	end := strings.Index(page[start:], "</script>")
	var doc struct {
		Graph []map[string]any `json:"@graph"`
	}
	if err := json.Unmarshal([]byte(page[start:start+end]), &doc); err != nil {
		t.Fatalf("graph doesn't parse: %v", err)
	}
	out := map[string]map[string]any{}
	for _, n := range doc.Graph {
		out[n["@type"].(string)] = n
	}
	return out
}

func TestSchemaOnAServicePage(t *testing.T) {
	page := string(cleanSEO(t, "/house-clearance/", "house-clearance/index.html").HTML)
	if !strings.Contains(page, SchemaInclude+"\n\t\t<script type=\"application/ld+json\" class=\"aioseo-schema\">") {
		t.Errorf("the schema part's include line should come before the page's graph:\n%s", page)
	}
	g := graphOf(t, page)
	if _, ok := g["Organization"]; ok {
		t.Error("the business is still in the page's graph")
	}
	if _, ok := g["WebSite"]; ok {
		t.Error("the website is still in the page's graph")
	}
	const url = "https://www.quickwasters.co.uk/house-clearance/"
	wp := g["WebPage"]
	if wp["@id"] != url+"#webpage" || wp["url"] != url || wp["inLanguage"] != "en-GB" {
		t.Errorf("WebPage: %v", wp)
	}
	if ref(wp["isPartOf"]) != WebSiteID || ref(wp["about"]) != url+"#service" || ref(wp["breadcrumb"]) != url+"#breadcrumblist" {
		t.Errorf("WebPage references: %v", wp)
	}
	if img := wp["image"].(map[string]any); img["url"] != "https://www.quickwasters.co.uk/wp-content/uploads/2024/07/a.jpg" {
		t.Errorf("image address: %v", img["url"])
	}
	items := g["BreadcrumbList"]["itemListElement"].([]any)
	home, last := items[0].(map[string]any), items[1].(map[string]any)
	if home["item"] != "https://www.quickwasters.co.uk/" || last["name"] != "House Clearance London – Residential" {
		t.Errorf("breadcrumbs: %v", items)
	}
	svc := g["Service"]
	want := map[string]any{
		"@id": url + "#service", "name": "House Clearance London – Residential", "serviceType": "House clearance",
		"description": "House clearance & junk removal in London.", "areaServed": "London", "url": url,
	}
	for k, v := range want {
		if svc[k] != v {
			t.Errorf("Service %s = %v, want %v", k, svc[k], v)
		}
	}
	if ref(svc["provider"]) != OrganizationID {
		t.Errorf("Service provider: %v", svc["provider"])
	}
	if !strings.Contains(page, `{"@context":"https://schema.org","@type":"FAQPage","mainEntity":[]}`) {
		t.Error("the FAQ block should be left as it is")
	}
}

func TestSchemaOnOtherPages(t *testing.T) {
	g := graphOf(t, string(cleanSEO(t, "/camden/", "camden/index.html").HTML))
	area, _ := g["Service"]["areaServed"].(map[string]any)
	if g["Service"]["serviceType"] != "Rubbish removal" || area["name"] != "Camden, London" {
		t.Errorf("area page's Service: %v", g["Service"])
	}
	g = graphOf(t, string(cleanSEO(t, "/", "index.html").HTML))
	if _, ok := g["Service"]; ok || ref(g["WebPage"]["about"]) != OrganizationID {
		t.Errorf("the home page is about the business and has no Service: %v", g)
	}
	if got := liveAddress(Page{Path: "/", File: "index.html"}.base(), "./index.html#webpage"); got != "https://www.quickwasters.co.uk/#webpage" {
		t.Errorf("home page address: %s", got)
	}
	g = graphOf(t, string(cleanSEO(t, "/contact-us/", "contact-us/index.html").HTML))
	if _, ok := g["ContactPage"]; !ok {
		t.Errorf("the contact page should be a ContactPage: %v", g)
	}
}

func ref(v any) string {
	m, _ := v.(map[string]any)
	s, _ := m["@id"].(string)
	return s
}

func TestServiceType(t *testing.T) {
	for in, want := range map[string]string{"/house-clearance/": "House clearance", "/junk-metal-pick-up/": "Junk metal pick up", "/": ""} {
		if got := serviceType(in); got != want {
			t.Errorf("serviceType(%q) = %q, want %q", in, got, want)
		}
	}
}

// A page as the live site sends it, saved for the pages the export lacks: absolute addresses and the tracking the
// export didn't have.
const livePage = `<!doctype html>
<html lang="en"><head>
<link rel="alternate" type="application/rss+xml" href="https://www.quickwasters.co.uk/feed/" />
<!-- This site uses the Google Analytics by MonsterInsights plugin v11.3.0 -->
<script>
	!function(f,b,e,v,n,t,s){}(window, document,'script','https://connect.facebook.net/en_US/fbevents.js');
	fbq('init', '1');
</script>
<noscript><img height="1" width="1" style="display:none" src="https://www.facebook.com/tr?id=1&ev=PageView&noscript=1"/></noscript>
<script type="text/javascript">
	var _gaq = _gaq || [];
	ga.src = 'https://ssl.google-analytics.com/ga.js';
</script>
<script async data-id="101457993" src="//static.getclicky.com/js"></script>
<script id="eael-general-js-extra">var localize = {"page_permalink":"https://www.quickwasters.co.uk/camden/"};</script>
</head><body>
<div id="mega-menu-wrap-primary"><a class="get-free-quaote" href="https://www.quickwasters.co.uk/quote-price.php?">Get Free Quote</a></div>
<h1>Rubbish Removal in Camden</h1>
<img src="https://www.quickwasters.co.uk/images/client-logos/client-logo-01.jpg">
<a href="view-clients.php">view all clients page</a>
<script src="https://ajax.googleapis.com/ajax/libs/jquery/3.3.1/jquery.min.js"></script>
<form method="POST" id="mail_form" action="/index.php"><input name="form-email"></form>
<a href="www.quickwasters.co.uk">Quick Wasters</a>
<a href="https://www.quickwasters.co.uk/same-day-rubbish-removal/">Same Day Rubbish Removal</a>
<footer><a href="https://www.quickwasters.co.uk/same-day-rubbish-removal/">Same Day Rubbish Removal</a></footer>
</body></html>`

func TestSavedLivePage(t *testing.T) {
	r, err := Clean(Page{Path: "/camden/", File: "camden/index.html"}, []byte(livePage))
	if err != nil {
		t.Fatal(err)
	}
	page := string(r.HTML)
	all := page
	for _, gone := range []string{"fbq(", "facebook.com/tr", "<noscript>", "_gaq", "google-analytics", "getclicky",
		"MonsterInsights", "rss+xml", "ajax.googleapis.com", "/index.php"} {
		if strings.Contains(all, gone) {
			t.Errorf("%q is still there", gone)
		}
	}
	for _, want := range []string{
		`"page_permalink":"/camden/"`,
		`src="/images/client-logos/client-logo-01.jpg"`,
		`<a href="/view-clients/">view all clients page</a>`,
		`<script src="/wp-content/themes/clickdo-main-theme/js/jquery-3.3.1.min.js"></script>`,
		`<form method="POST" id="mail_form" action="/api/forms/data-request">`,
		`<a href="/">Quick Wasters</a>`,
		`<a href="/">Same Day Rubbish Removal</a>`, // an old address, linked where it redirects
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page: missing %s", want)
		}
	}
	if left := Leftovers([]byte(all)); len(left) > 0 {
		t.Errorf("leftovers: %v", left)
	}
}

func TestFormsThatPostToWordPress(t *testing.T) {
	for form, want := range map[string]int{
		`<form action="/api/forms/contact">`:                    0,
		`<form action="/api/forms/quote" method="post">`:        0,
		`<form action="/quote-price/">`:                         0,
		`<form action="/quote-price/#jump-here" method="get">`:  0,
		`<form action="/quote-price/#jump-here" method="POST">`: 1,
		`<form action="/index.php">`:                            1,
		`<form action="/wp-admin/x/">`:                          1,
		`<form>`:                                                1,
		`<form action="https://example.com/">`:                  1,
	} {
		if got := formsNotToCMS([]byte(form)); got != want {
			t.Errorf("%s: %d, want %d", form, got, want)
		}
	}
}
