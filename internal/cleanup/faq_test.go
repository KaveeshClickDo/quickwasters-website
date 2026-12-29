package cleanup

import (
	"encoding/json"
	"strings"
	"testing"
)

// A page in faqFixes gets its page's words in place: only its answers, or its list of questions, change, and the rest
// of the block, and every other page's FAQ markup, stay byte for byte.
func TestFAQMarkup(t *testing.T) {
	const q = "Do you recycle the waste you collect?"
	harrow := "<script type=\"application/ld+json\">\n{\n\"@context\": \"https://schema.org\",\n\"@type\": \"FAQPage\",\n" +
		"\"mainEntity\": [\n{\n\"@type\": \"Question\",\n\"name\": \"" + q + "\",\n\"acceptedAnswer\": {\n\"@type\": \"Answer\",\n" +
		"\"text\": \"Yes, we aim to recycle as much waste as possible.\"\n}\n}\n]\n}\n</script>"
	want := strings.Replace(harrow, `"Yes, we aim to recycle as much waste as possible."`, `"`+faqFixes["/harrow/"].answers[q]+`"`, 1)
	if got := string(faqMarkup([]byte(harrow), Page{Path: "/harrow/"}, NewLog())); got != want {
		t.Errorf("harrow:\ngot  %q\nwant %q", got, want)
	}
	if got := string(faqMarkup([]byte(want), Page{Path: "/harrow/"}, NewLog())); got != want {
		t.Errorf("harrow, with the page's words already: %q", got)
	}
	if got := string(faqMarkup([]byte(harrow), Page{Path: "/ealing/"}, NewLog())); got != harrow {
		t.Errorf("a page not in faqFixes changed: %q", got)
	}

	const head = "<script type=\"application/ld+json\">\n{\n  \"@context\": \"https://schema.org\",\n  \"@type\": \"FAQPage\",\n  \"mainEntity\": "
	small := head + "{\n    \"@type\": \"Question\",\n    \"name\": \"Q\",\n    \"acceptedAnswer\": {\n      \"@type\": \"Answer\",\n      \"text\": \"A\"\n    }\n  }\n}\n</script>"
	got := string(faqMarkup([]byte(small), Page{Path: "/small-business-waste-collection/"}, NewLog()))
	qs := faqFixes["/small-business-waste-collection/"].questions
	first := "[\n    {\n      \"@type\": \"Question\",\n      \"name\": \"" + qs[0][0] + "\",\n      \"acceptedAnswer\": {\n" +
		"        \"@type\": \"Answer\",\n        \"text\": \"" + qs[0][1] + "\"\n      }\n    },\n"
	if !strings.HasPrefix(got, head+first) || !strings.HasSuffix(got, "\n  ]\n}\n</script>") {
		t.Errorf("small business: the list isn't in the block's own style:\n%s", got)
	}
	var doc struct {
		MainEntity []struct {
			Name   string `json:"name"`
			Answer struct {
				Text string `json:"text"`
			} `json:"acceptedAnswer"`
		} `json:"mainEntity"`
	}
	body := strings.TrimSuffix(strings.TrimPrefix(got, `<script type="application/ld+json">`), "</script>")
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("small business: the block isn't JSON: %v", err)
	}
	if len(doc.MainEntity) != len(qs) {
		t.Fatalf("small business: %d questions, want %d", len(doc.MainEntity), len(qs))
	}
	for i, m := range doc.MainEntity {
		if m.Name != qs[i][0] || m.Answer.Text != qs[i][1] {
			t.Errorf("small business, question %d: %q %q", i+1, m.Name, m.Answer.Text)
		}
	}
}
