package cleanup

import (
	"net/url"
	"strings"
	"testing"
)

// A page shaped like the export: the theme's header up to the menu, the page, the footer and the theme's scripts,
// then the scripts WordPress adds.
const samplePage = `<!DOCTYPE html><html><head>
<link rel="canonical" href="https://www.quickwasters.co.uk/house-clearance/">
<meta property="og:image" content="../wp-content/uploads/a.jpg">
<meta name="ti-site-data" content="x">
<script id="cookie-law-info-js-extra">var Cli_Data = {};</script>
<script id="cookie-law-info-js" src="../wp-content/plugins/cookie-law-info/a.js"></script>
</head><body class="page"><img src="https://www.facebook.com/tr?id=1">
<!-- Facebook Pixel Code -->
<div class="top"><a href="tel:0203 538 0765">0203 5380765</a></div>
<form id="forminator-module-189" class="forminator-ui" method="post" style="display: none;" data-uid="abc123def4567">
<input type="text" name="name-1" id="field-name_abc123def4567" aria-required="true">
<div id="captcha-1" class="forminator-field-captcha"><div class="forminator-g-recaptcha" data-sitekey="k"></div></div>
<input type="hidden" name="forminator_nonce" value="n">
<input type="hidden" name="page_id" value="6093">
<button>Send</button></form>
<div id="mega-menu-wrap-primary"><ul><li class="mega-menu-item mega-current-menu-item"><a aria-current="page" href="../house-clearance/index.html">House clearance</a></li></ul></div>
<article><h1>House clearance</h1><a href="https://www.quickwasters.co.uk/flat-clearance/">Flat</a>
<img src="../wp-content/uploads/b.png" srcset="../wp-content/uploads/b.png 1x, ../wp-content/uploads/b2.png 2x">
<a href="https://api.whatsapp.com/send?phone=+44 7554 002511">WhatsApp</a><a href="tel:+0800 567 7755">0800 567 7755</a>
</article>
<footer><p><a href="Licensed_Waste_Disposal_Company.php">Licensed</a></p></footer>
<script src="../js/main.js"></script>
<script type="speculationrules">{}</script>
<script id="eael-general-js-extra">var localize = {"ajaxurl":"https:\/\/www.quickwasters.co.uk\/wp-admin\/admin-ajax.php","nonce":"081842f232"};</script>
<script type="application/ld+json">{"url":"https://www.quickwasters.co.uk/house-clearance/"}</script>
</body></html>`

func clean(t *testing.T) *Result {
	t.Helper()
	r, err := Clean(Page{Path: "/house-clearance/", File: "house-clearance/index.html"}, []byte(samplePage))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPartsAreCutOut(t *testing.T) {
	r := clean(t)
	page, header, footer := string(r.HTML), string(r.Header), string(r.Footer)
	if !strings.Contains(page, `<body class="page">`+"\n"+HeaderInclude) || !strings.Contains(page, FooterInclude) {
		t.Fatalf("include lines missing:\n%s", page)
	}
	if strings.Contains(page, "mega-menu-wrap-primary") || strings.Contains(page, "<footer>") {
		t.Error("the page still has its own header or footer")
	}
	if !strings.Contains(header, `id="mega-menu-wrap-primary"`) || !strings.HasSuffix(header, MenuScript+"\n") {
		t.Error("the header part is incomplete")
	}
	if !strings.Contains(footer, "<footer>") || !strings.Contains(footer, `<script src="/js/main.js"></script>`) {
		t.Errorf("the footer part should hold the footer and the theme's scripts:\n%s", footer)
	}
	if strings.Contains(footer, "speculationrules") {
		t.Error("scripts WordPress adds must stay in the page")
	}
}

func TestWordPressRemoved(t *testing.T) {
	r := clean(t)
	all := string(r.HTML) + string(r.Header) + string(r.Footer)
	for _, gone := range []string{"facebook.com/tr", "Facebook Pixel", "ti-site-data", "cookie-law-info", "Cli_Data",
		"forminator_nonce", `name="page_id"`, "recaptcha", "data-sitekey", "admin-ajax.php", "081842f232", "display: none"} {
		if strings.Contains(all, gone) {
			t.Errorf("%q is still there", gone)
		}
	}
	if left := Leftovers([]byte(all)); len(left) > 0 {
		t.Errorf("leftovers: %v", left)
	}
}

// A page may name the site's own copy of a font file, kept in a folder named after the service it came from.
func TestLeftoversKnowOwnFontCopies(t *testing.T) {
	own := `<link rel="preload" href="/assets/vendor/fonts/fonts.gstatic.com/s/roboto/v51/a.woff2" as="font" type="font/woff2" crossorigin>`
	if left := Leftovers([]byte(own)); len(left) > 0 {
		t.Errorf("the site's own copy: %v", left)
	}
	for _, s := range []string{
		`<link rel="preload" href="https://fonts.gstatic.com/s/roboto/v51/a.woff2" as="font">`,
		`<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Roboto">`,
		`<script>var f = "https:\/\/fonts.googleapis.com\/css";</script>`,
	} {
		if Leftovers([]byte(s))["Google Fonts"] != 1 {
			t.Errorf("not counted: %s", s)
		}
	}
}

func TestAPIKeysRemoved(t *testing.T) {
	key := "AIza" + strings.Repeat("0", 35) // made here, so this file holds no key for a scanner to find
	log := NewLog()
	got := string(apiKeys([]byte(`const API_KEY = "`+key+`"; const CHANNEL_ID = "UC1";`), log))
	if got != `const API_KEY = ""; const CHANNEL_ID = "UC1";` || log.Counts["Google API keys removed"] != 1 {
		t.Fatalf("got %q, log %v", got, log.Counts)
	}
}

func TestFormPostsToCMS(t *testing.T) {
	h := string(clean(t).Header)
	if !strings.Contains(h, `action="/api/forms/quote"`) {
		t.Errorf("form action missing:\n%s", h)
	}
	if !strings.Contains(h, `id="field-name_quote" aria-required="true" required>`) {
		t.Errorf("fixed ids and required mark missing:\n%s", h)
	}
}

func TestPageFormsUseGET(t *testing.T) {
	log := NewLog()
	src := `<form id="a" action="/quote-price/#jump-here" method="POST"><form id="b" action="/api/forms/quote" method="post">` +
		`<form id="c" action="/quote-price/"><form id="d" action="https://example.com/" method="post">`
	want := `<form id="a" action="/quote-price/#jump-here" method="get"><form id="b" action="/api/forms/quote" method="post">` +
		`<form id="c" action="/quote-price/"><form id="d" action="https://example.com/" method="post">`
	if got := string(pageForms([]byte(src), log)); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if n := log.Counts["forms: form that opens a page sent with GET (a page can't take a POST)"]; n != 1 {
		t.Errorf("logged %d, want 1", n)
	}
}

func TestAddresses(t *testing.T) {
	r := clean(t)
	page := string(r.HTML)
	for _, want := range []string{
		`<link rel="canonical" href="https://www.quickwasters.co.uk/house-clearance/">`, // stays absolute
		`content="https://www.quickwasters.co.uk/wp-content/uploads/a.jpg"`,             // og:image made absolute
		`<a href="/flat-clearance/">`,
		`src="/wp-content/uploads/b.png" srcset="/wp-content/uploads/b.png 1x, /wp-content/uploads/b2.png 2x"`,
		`{"url":"https://www.quickwasters.co.uk/house-clearance/"}`, // schema untouched
		`"ajaxurl":""`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
	if f := string(r.Footer); !strings.Contains(f, `<a href="/">Licensed</a>`) {
		t.Errorf("the licence link should go where its old address redirects, the home page:\n%s", f)
	}
}

func TestPhones(t *testing.T) {
	r := clean(t)
	page, header := string(r.HTML), string(r.Header)
	if !strings.Contains(header, `<a href="tel:+442035380765">020 3538 0765</a>`) {
		t.Errorf("phone link or text not written one way:\n%s", header)
	}
	if !strings.Contains(page, `href="https://wa.me/447554002511"`) || !strings.Contains(page, `href="tel:+448005677755"`) {
		t.Errorf("WhatsApp or broken 0800 link not fixed")
	}
	for in, want := range map[string]string{"+44 20 3538 0765": "02035380765", "+0800 567 7755": "08005677755", "0203 538 0765": "02035380765"} {
		if got := nationalDigits(in); got != want {
			t.Errorf("nationalDigits(%q) = %q, want %q", in, got, want)
		}
	}
	if whatsappDigits("https://wa.me/+440755%20400%202511") != "447554002511" {
		t.Error("a WhatsApp link with +44 0… should be read as +44 7…")
	}
}

func TestSpellNumbers(t *testing.T) {
	for in, want := range map[string]string{
		"Call 0203 538 0765 today":     "Call 020 3538 0765 today",
		"0203 5380765":                 "020 3538 0765",
		"Call 02035380765.":            "Call 020 3538 0765.",
		"+44 (0)20 3538 0765":          "020 3538 0765",
		"020&nbsp;3538&nbsp;0765":      "020 3538 0765",
		"+44 7554 002511":              "07554 002511",
		"0755 400 2511":                "07554 002511",
		"0800 567 7755 or 08005677755": "0800 567 7755 or 0800 567 7755",
		"020 3538 0765":                "020 3538 0765",
		"1020 3538 07651":              "1020 3538 07651", // part of another number
		"Open 24/7 from £60":           "Open 24/7 from £60",
	} {
		if got, _ := spellNumbers(in); got != want {
			t.Errorf("spellNumbers(%q) = %q, want %q", in, got, want)
		}
	}
	if PhonesLeft([]byte(`<p><a href="tel:+442035380765">020 3538 0765</a> <a href="https://wa.me/447554002511">07554 002511</a></p>`)) != 0 {
		t.Error("numbers written the usual way were counted")
	}
	if n := PhonesLeft([]byte(`<p><a href="tel:0203 538 0765">0203 538 0765</a> <a href="tel:01234567890">x</a></p>`)); n != 3 {
		t.Errorf("PhonesLeft = %d, want 3 (a link, a spelling and an unknown number)", n)
	}
}

func TestBrandName(t *testing.T) {
	for in, want := range map[string]string{
		"House Clearance London - Quickwasters":                          "House Clearance London - Quick Wasters",
		"Cheap Rubbish Removal Prices in London | Quickwasters":          "Cheap Rubbish Removal Prices in London | Quick Wasters",
		"Expert Rubbish Removal in Harrow HA1 by Quickwasters. We Offer": "Expert Rubbish Removal in Harrow HA1 by Quick Wasters. We Offer",
		"Collection Services in London By Quick Wasters - Quickwasters":  "Collection Services in London By Quick Wasters",
		"Quickwasters":     "Quick Wasters",
		"@Quickwasters_uk": "@Quickwasters_uk",
		"https://www.facebook.com/pages/Quickwasters/293": "https://www.facebook.com/pages/Quickwasters/293",
		"London%20-%20Quickwasters":                       "London%20-%20Quickwasters",
		"Quickwasters.co.uk":                              "Quickwasters.co.uk",
		"Quick Wasters":                                   "Quick Wasters",
	} {
		if got, _ := brandName(in); got != want {
			t.Errorf("brandName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBrandInTagsAndSchema(t *testing.T) {
	page := string(cleanSEO(t, "/house-clearance/", "house-clearance/index.html").HTML)
	for _, want := range []string{
		`<title>House Clearance London - Quick Wasters</title>`,
		`<meta property="og:site_name" content="Quick Wasters">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page, "Quickwasters") {
		t.Errorf("the old spelling is left: %s", page)
	}
}

func TestBrandInTextAndParts(t *testing.T) {
	const src = `<a href="/"><img src="/logo.jpg" alt="Quickwasters"></a>
<h1>About Quickwasters</h1><p title="Quickwasters team">Call Quickwasters today.</p>
<a href="https://x.com/Quickwasters1">X</a><!-- <a href="https://plus.google.com/+QuickwastersLondon"></a> -->
<script>var site = "Quickwasters";</script>
<div class="wp-gr rpi"><img alt="Quickwasters place picture"><a href="https://maps.google.com/">Quickwasters</a><div><span class="wp-google-text">Thank you Quickwasters!</span></div></div>
<p>Quickwasters again</p>`
	const want = `<a href="/"><img src="/logo.jpg" alt="Quick Wasters"></a>
<h1>About Quick Wasters</h1><p title="Quick Wasters team">Call Quick Wasters today.</p>
<a href="https://x.com/Quickwasters1">X</a><!-- <a href="https://plus.google.com/+QuickwastersLondon"></a> -->
<script>var site = "Quickwasters";</script>
<div class="wp-gr rpi"><img alt="Quickwasters place picture"><a href="https://maps.google.com/">Quickwasters</a><div><span class="wp-google-text">Thank you Quickwasters!</span></div></div>
<p>Quick Wasters again</p>`
	log := NewLog()
	if got := string(brand([]byte(src), log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if n := log.Counts["brand: spelled Quick Wasters"]; n != 5 {
		t.Errorf("logged %d, want 5", n)
	}
}

func TestMenuMarksRemoved(t *testing.T) {
	h := string(clean(t).Header)
	if strings.Contains(h, "current-menu") || strings.Contains(h, "aria-current") {
		t.Errorf("current-page marks left in the shared header:\n%s", h)
	}
	if !strings.Contains(h, `<li class="mega-menu-item"><a href="/house-clearance/">`) {
		t.Errorf("menu item damaged:\n%s", h)
	}
}

func TestLocalURL(t *testing.T) {
	base, _ := url.Parse(LiveSite + "/house-clearance/index.html")
	cases := map[string]string{
		"../index.html":                   "/",
		"../index.html#top":               "/#top",
		"../quote-price.html":             "/quote-price/",
		"htts://www.quickwasters.co.uk/":  "/",
		"https://quickwasters.co.uk/a/b/": "/a/b/",
		"../wp-content/x.css?ver=1&amp;b": "/wp-content/x.css?ver=1&amp;b",
		"https://example.com/x":           "https://example.com/x",
		"mailto:info@quickwasters.co.uk":  "mailto:info@quickwasters.co.uk",
		"#":                               "#",
		"../wp-content/uploads/a%20b.png": "/wp-content/uploads/a%20b.png",
		"//fonts.googleapis.com/css?x=1":  "//fonts.googleapis.com/css?x=1",
		"/commercial-cleaning/Licensed_Waste_Disposal_Company.php":  "/",
		"../same-day-rubbish-removal/index.html":                    "/",
		"../office-waste-clearance/index.html":                      "/office-clearance/",
		"view-clients.php":                                          "/view-clients/",
		"www.quickwasters.co.uk":                                    "/",
		"https://www.quickwasters.co.uk/quote-price.php?":           "/quote-price/",
		"https://www.quickwasters.co.uk/quote-price.php?#jump-here": "/quote-price/#jump-here",
	}
	for in, want := range cases {
		if got, _ := localURL(base, in); got != want {
			t.Errorf("localURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRefsAndFilePath(t *testing.T) {
	refs := Refs([]byte(`<link href="/wp-content/a.css?ver=2"><img src="/wp-content/uploads/a%20b.png" srcset="/x/1.png 1x, /x/2.png 2x">` +
		`<div style="background:url('/img/bg.jpg')"></div><a href="/house-clearance/">page</a>` +
		`<script>var c = {"assets":"\/wp-content\/plugins\/elementor\/assets\/js\/frontend.min.js"};</script>`))
	want := "/img/bg.jpg /wp-content/a.css /wp-content/plugins/elementor/assets/js/frontend.min.js /wp-content/uploads/a b.png /x/1.png /x/2.png"
	if got := strings.Join(refs, " "); got != want {
		t.Errorf("Refs = %s\nwant   %s", got, want)
	}
	if got := cssRefs([]byte(`@import "b.css"; .a{background:url(../img/c.png)} .b{src:url(data:x)}`), "/css/a.css"); strings.Join(got, " ") != "/css/b.css /img/c.png" {
		t.Errorf("cssRefs = %v", got)
	}
}
