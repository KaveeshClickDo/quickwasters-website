package cleanup

import (
	"strings"
	"testing"
)

// A listed picture gets its words where it has none or alt="", decoration gets alt="" where it has no alt, and a
// picture with words of its own, or not in the list, is left alone.
func TestAltText(t *testing.T) {
	const bed = "/wp-content/uploads/2025/04/Old-Bed-Removal-Services-in-London.png"
	const icon = "/images/Rubbish-Removal-Camden-Widget.png"
	src := `<img src="` + bed + `" class="attachment-large" alt="">` + "\n" +
		`<img class="x" src="` + bed + `">` + "\n" +
		`<img src="` + bed + `" alt="Ours">` + "\n" +
		`<img src="` + icon + `">` + "\n" +
		`<img src="` + icon + `" alt="">` + "\n" +
		`<img src="/images/not-listed.png" alt="">`
	words := altTexts[bed]
	if words == "" || altTexts[icon] != "" {
		t.Fatalf("the list: %q for the bed, %q for the icon", words, altTexts[icon])
	}
	want := `<img src="` + bed + `" class="attachment-large" alt="` + words + `">` + "\n" +
		`<img alt="` + words + `" class="x" src="` + bed + `">` + "\n" +
		`<img src="` + bed + `" alt="Ours">` + "\n" +
		`<img alt="" src="` + icon + `">` + "\n" +
		`<img src="` + icon + `" alt="">` + "\n" +
		`<img src="/images/not-listed.png" alt="">`
	log := NewLog()
	if got := string(altText([]byte(src), log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["images: alt text given"] != 2 || log.Counts[`images: alt="" given to decoration`] != 1 {
		t.Errorf("log: %v", log.Counts)
	}
	// Words with a quote or an apostrophe are written as an attribute can hold them.
	altTexts["/x.png"] = `A "big" cooker's burner`
	defer delete(altTexts, "/x.png")
	if got := string(altText([]byte(`<img src="/x.png">`), NewLog())); got != `<img alt="A &#34;big&#34; cooker&#39;s burner" src="/x.png">` {
		t.Errorf("escaped: %s", got)
	}
}

// The words are short, plain and without a long dash, and none says "image of".
func TestAltTextWords(t *testing.T) {
	for addr, words := range altTexts {
		if len(words) > 125 || strings.Contains(words, LongDash) || strings.Contains(strings.ToLower(words), "image of") ||
			strings.Contains(strings.ToLower(words), "picture of") || strings.TrimSpace(words) != words {
			t.Errorf("%s: %q", addr, words)
		}
	}
}
