package cleanup

import (
	"strings"
	"testing"
)

func TestSelfHost(t *testing.T) {
	in := strings.Join([]string{
		`<head>`,
		`  <link rel="preconnect" href="https://fonts.googleapis.com">`,
		"\t<link rel=\"preconnect\" href=\"https://fonts.gstatic.com\" crossorigin>\r",
		`<title>Page</title><link rel="dns-prefetch" href="//fonts.bunny.net">`,
		`<link rel="preconnect" href="https://www.youtube.com">`,
		// Written three ways: the export's &amp;, the saved live pages' &#038;, and a plain &.
		`<link href="https://fonts.googleapis.com/css2?family=Poppins:wght@400;700&amp;display=swap" rel="stylesheet">`,
		`<link rel='stylesheet' href='https://fonts.bunny.net/css?family=Roboto&#038;ver=1.0' />`,
		`<link href="https://fonts.googleapis.com/css2?family=Poppins:wght@400;700&display=swap" rel="stylesheet">`,
		`<link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/animate.css/4.1.1/animate.min.css"/>`,
		`<img decoding="async" src="https://cdn-icons-png.flaticon.com/512/1384/1384060.png" alt="YouTube Logo">`,
		`<link rel="stylesheet" href="https://fonts.googleapis.com/css?family=Lato">`, // not in the list: left for the checks to find
		`<iframe src="https://www.youtube.com/embed/x"></iframe>`,
	}, "\n")
	// A tag alone on its line goes with its line (and a CRLF line break); one beside other tags goes alone.
	want := strings.Join([]string{
		`<head>`,
		`<title>Page</title>`,
		`<link rel="preconnect" href="https://www.youtube.com">`,
		`<link href="/assets/vendor/fonts/poppins.css" rel="stylesheet">`,
		`<link rel='stylesheet' href='/assets/vendor/fonts/roboto-bunny.css' />`,
		`<link href="/assets/vendor/fonts/poppins.css" rel="stylesheet">`,
		`<link rel="stylesheet" href="/assets/vendor/animate.css/4.1.1/animate.min.css"/>`,
		`<img decoding="async" src="/assets/vendor/flaticon/1384060.png" alt="YouTube Logo">`,
		`<link rel="stylesheet" href="https://fonts.googleapis.com/css?family=Lato">`,
		`<iframe src="https://www.youtube.com/embed/x"></iframe>`,
	}, "\n")
	log := NewLog()
	if got := string(selfHost([]byte(in), log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["removed: early connection to a font service"] != 3 || log.Counts["files from other sites: the site's own copy used"] != 5 {
		t.Errorf("log = %v", log.Counts)
	}
}

func TestFixCSS(t *testing.T) {
	in := `@import url('https://fonts.googleapis.com/css?family=Roboto');
@import "https://fonts.googleapis.com/css?family=Karla";
.a{background:url(https://www.quickwasters.co.uk/wp-content/a.png)}
.b{background:url("http://quickwasters.co.uk/wp-content/b.png")}
.c{background:url(//www.quickwasters.co.uk/wp-content/c.png)}
.d{background:url(../img/d.png)}
.e{background:url(https://example.com/e.png)}
.f{background:url(data:image/svg+xml;base64,AAAA)}
.g{background:url(https://www.quickwasters.co.uk.example.com/g.png)}`
	want := `@import url('/assets/vendor/fonts/roboto.css');
@import "/assets/vendor/fonts/karla.css";
.a{background:url(/wp-content/a.png)}
.b{background:url("/wp-content/b.png")}
.c{background:url(/wp-content/c.png)}
.d{background:url(../img/d.png)}
.e{background:url(https://example.com/e.png)}
.f{background:url(data:image/svg+xml;base64,AAAA)}
.g{background:url(https://www.quickwasters.co.uk.example.com/g.png)}`
	got, n := fixCSS([]byte(in))
	if string(got) != want || n != 5 {
		t.Errorf("got (%d changed)\n%s\nwant (5 changed)\n%s", n, got, want)
	}
}

func TestLocalFontCSS(t *testing.T) {
	in := `@font-face{font-family:'Poppins';src:url(https://fonts.gstatic.com/s/poppins/v24/a.woff2) format('woff2')}
@font-face{font-family:'Roboto';src:url(https://fonts.bunny.net/roboto/files/roboto-latin-400-normal.woff2) format('woff2'), url(https://fonts.bunny.net/roboto/files/roboto-latin-400-normal.woff) format('woff')}`
	out, files, err := LocalFontCSS([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	want := `@font-face{font-family:'Poppins';src:url(/assets/vendor/fonts/fonts.gstatic.com/s/poppins/v24/a.woff2) format('woff2')}
@font-face{font-family:'Roboto';src:url(/assets/vendor/fonts/fonts.bunny.net/roboto/files/roboto-latin-400-normal.woff2) format('woff2'), url(/assets/vendor/fonts/fonts.bunny.net/roboto/files/roboto-latin-400-normal.woff) format('woff')}`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	if len(files) != 3 || files["https://fonts.gstatic.com/s/poppins/v24/a.woff2"] != "/assets/vendor/fonts/fonts.gstatic.com/s/poppins/v24/a.woff2" {
		t.Errorf("files = %v", files)
	}

	for _, bad := range []string{
		`src:url(https://example.com/a.woff2)`,             // another host
		`src:url(http://fonts.gstatic.com/s/a/v1/a.woff2)`, // not https
		`src:url(https://fonts.gstatic.com/s/a/../../b.woff2)`,
		`body{color:red}`, // no fonts at all
	} {
		if _, _, err := LocalFontCSS([]byte(bad)); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

func TestSelfHostedCopiesAreInTheVendorFolder(t *testing.T) {
	seen := map[string]string{}
	for addr, local := range SelfHosted {
		if !strings.HasPrefix(local, VendorDir) || strings.Contains(local, "..") {
			t.Errorf("%s → %s: not under %s", addr, local, VendorDir)
		}
		if other, ok := seen[local]; ok {
			t.Errorf("%s and %s share the copy %s", addr, other, local)
		}
		seen[local] = addr
	}
}
