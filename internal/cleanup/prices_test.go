package cleanup

import (
	"strings"
	"testing"
)

func TestPriceTables(t *testing.T) {
	const src = `<table><tr><th>Item</th><th>Price (Ex-VAT)</th></tr>
<tr><td>Bed</td><td><div class="td-content">
	Starting From £70–£100	</div></td></tr>
<tr><td>Fridge</td><td><strong>£50.00</strong> - <strong>£80.00</strong> each</td></tr>
<tr><td>More waste</td><td>Send Us a Picture for a Quote</td></tr>
<!--<td>£60.00</td>--><!-- no price here -->
</table>`
	const want = `<table><tr><th>Item</th><th>Price (Ex-VAT)</th></tr>
<tr><td>Bed</td><td><div class="td-content">Free quote</div></td></tr>
<tr><td>Fridge</td><td><strong>Free quote</strong><strong></strong></td></tr>
<tr><td>More waste</td><td>Send Us a Picture for a Quote</td></tr>
<!-- no price here -->
</table>`
	log := NewLog()
	if got := string(prices([]byte(src), Page{Path: "/bed-removal/"}, log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["prices: price in a table"] != 2 || log.Counts["prices: comment with a price removed"] != 1 {
		t.Errorf("log: %v", log.Counts)
	}
}

func TestPriceWords(t *testing.T) {
	const src = `<title>Loft Clearance Services in London Starting From £60 - Quick Wasters</title>
<meta name="description" content="Loft clearance by Quick Wasters from £60. Call now.">
<h1>Loft Clearance Services in London Starting From £60</h1>
<script type="application/ld+json">{"name":"Loft Clearance Services in London Starting From £60","text":"Yes, our pricing starts at £20 for small clearances."}</script>
<p>Yes, our pricing starts at £20 for small clearances.</p>`
	log := NewLog()
	got := string(prices([]byte(src), Page{Path: "/loft-clearance/"}, log))
	for _, want := range []string{
		`<title>Loft Clearance Services in London - Quick Wasters</title>`,
		`content="Loft clearance by Quick Wasters. Call now."`,
		`<h1>Loft Clearance Services in London</h1>`,
		`{"name":"Loft Clearance Services in London","text":"Yes, there is a minimum charge for small clearances. Ask us for a free quote."}`,
		`<p>Yes, there is a minimum charge for small clearances. Ask us for a free quote.</p>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	if n := PricesLeft([]byte(got)); n != 0 {
		t.Errorf("%d prices left:\n%s", n, got)
	}
	// Words the page doesn't have are reported.
	if len(log.Notes) != 1 || !strings.Contains(log.Notes[0], "Starting at just £60") {
		t.Errorf("notes: %q", log.Notes)
	}
	if left := PriceWordsLeft("/loft-clearance/", []byte(src)); len(left) != 3 {
		t.Errorf("PriceWordsLeft on the old page: %q", left)
	}
}

func TestPricesLeft(t *testing.T) {
	for in, want := range map[string]int{
		"from £60":                              1,
		"from £ 60 to £100":                     2,
		"from &pound;60":                        1,
		"from &#163;60":                         1,
		`"from \u00a360"`:                       1,
		"£2 million public liability insurance": 0,
		"Estimated Cost (£)":                    0,
		"Free quote":                            0,
	} {
		if got := PricesLeft([]byte(in)); got != want {
			t.Errorf("PricesLeft(%q) = %d, want %d", in, got, want)
		}
	}
}
