package cleanup

import (
	"strings"
	"testing"
)

// The old theme's banner page (/about-us/ and 7 more): the banner's H1 is hidden on phones, and a copy shows on
// phones only, below the postcode box.
func TestTitlesBannerPage(t *testing.T) {
	const src = `<main><div class="page-banner"><img class="page-banner-img" src="/images/a.jpg">
<div class="banner-content hidden-xs"><div class="container"><form class="hidden-xs animated zoomIn"></form></div>
<div class="banner-ribbon"><div class="container text-center"><h1>About Quick Wasters</h1></div></div></div></div>
<div class="mobile-form visible-xs"><form></form></div>
<div class="page-mobile-title visible-xs">
  <div class="container"><h2>About Quick Wasters</h2></div>
</div>
<p>Text</p></main>`
	const want = `<main><div class="page-banner"><img class="page-banner-img" src="/images/a.jpg">
<div class="banner-content qw-title-banner"><div class="container"><form class="hidden-xs animated zoomIn"></form></div>
<div class="banner-ribbon"><div class="container text-center"><h1>About Quick Wasters</h1></div></div></div></div>
<div class="mobile-form visible-xs"><form></form></div>

<p>Text</p></main>`
	if p := TitleProblems([]byte(src)); len(p) != 2 {
		t.Errorf("problems before: %q", p)
	}
	log := NewLog()
	got := string(titles([]byte(src), Page{Path: "/about-us/"}, log))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if p := TitleProblems([]byte(got)); len(p) != 0 {
		t.Errorf("problems after: %q", p)
	}
	if log.Counts["titles: the banner's title shown on phones too"] != 1 || log.Counts["titles: phone copy of the title removed"] != 1 || len(log.Notes) != 0 {
		t.Errorf("log: %v %q", log.Counts, log.Notes)
	}
}

// /chelsea/'s phone copy names another area: it goes too, and the log says so.
func TestTitlesWrongCopy(t *testing.T) {
	const src = `<div class="banner-content hidden-xs"><div class="banner-ribbon"><h1>Rubbish Removal in Chelsea </h1></div></div>
<div class="page-mobile-title visible-xs"><h2>Rubbish Removal in Fulham</h2></div>`
	log := NewLog()
	got := string(titles([]byte(src), Page{Path: "/chelsea/"}, log))
	if strings.Contains(got, "Fulham") || !strings.Contains(got, `<div class="banner-content qw-title-banner">`) {
		t.Errorf("got\n%s", got)
	}
	if len(log.Notes) != 1 || !strings.Contains(log.Notes[0], "«Rubbish Removal in Fulham» wasn't its H1 «Rubbish Removal in Chelsea»") {
		t.Errorf("notes: %q", log.Notes)
	}
}

// /contact-us/: its H1 shows at every size already, and phones showed the title twice.
func TestTitlesShownTwice(t *testing.T) {
	const src = `<div class="banner-ribbon"><h1>CONTACT US</h1></div>
<div class="mobile-form visible-xs"></div>
<div class="page-mobile-title visible-xs"><div class="container"><h2>CONTACT US</h2></div></div>
<div class="page-banner"><div class="banner-content hidden-xs"><form></form></div></div>`
	const want = `<div class="banner-ribbon"><h1>CONTACT US</h1></div>
<div class="mobile-form visible-xs"></div>

<div class="page-banner"><div class="banner-content hidden-xs"><form></form></div></div>`
	log := NewLog()
	if got := string(titles([]byte(src), Page{Path: "/contact-us/"}, log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["titles: the banner's title shown on phones too"] != 0 {
		t.Errorf("a banner without the H1 was shown on phones: %v", log.Counts)
	}
}

// /coverage/ and /view-clients/: the phone title is the page's H1 (headings made it so), and desktops showed none.
func TestTitlesPhoneTitleIsTheH1(t *testing.T) {
	const src = `<div class="page-mobile-title visible-xs"><div class="container"><h1>Our Clients</h1></div></div>
<div class="all-clients"><h3>Our Clients</h3></div>`
	const want = `<div class="page-mobile-title"><div class="container"><h1>Our Clients</h1></div></div>
<div class="all-clients"><h3>Our Clients</h3></div>`
	if p := TitleProblems([]byte(src)); len(p) != 2 {
		t.Errorf("problems before: %q", p) // the H1 inside visible-xs, and a phone title only phones show
	}
	log := NewLog()
	got := string(titles([]byte(src), Page{Path: "/view-clients/"}, log))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if p := TitleProblems([]byte(got)); len(p) != 0 {
		t.Errorf("problems after: %q", p)
	}
}

// Pages without the old theme's titles don't change, and a page without an H1 is left alone.
func TestTitlesOtherPages(t *testing.T) {
	for _, src := range []string{
		`<section class="qw-hero"><h1>Same-Day Rubbish Removal in London</h1></section><div class="hidden-xs"><h2>x</h2></div>`,
		`<div class="page-mobile-title visible-xs"><h2>No H1</h2></div>`,
	} {
		if got := string(titles([]byte(src), Page{Path: "/x/"}, NewLog())); got != src {
			t.Errorf("changed:\n%s\n→\n%s", src, got)
		}
	}
}

func TestTitleProblemsSizeClasses(t *testing.T) {
	for src, want := range map[string]int{
		`<div class="col-md-12"><h1>Shown</h1></div>`:                                    0,
		`<div class="hidden-print"><h1>Shown on screens</h1></div>`:                      0,
		`<div class="row"><div class="hidden-sm"><h1>Hidden on tablets</h1></div></div>`: 1,
		`<div class="elementor-hidden-mobile"><h1>Hidden on phones</h1></div>`:           1,
		`<h1 class="visible-lg">Large screens only</h1>`:                                 1,
		`<p>closed</p></div><h1>Misnested markup before it</h1>`:                         0,
	} {
		if got := len(TitleProblems([]byte(src))); got != want {
			t.Errorf("TitleProblems(%s) = %d problems, want %d", src, got, want)
		}
	}
}
