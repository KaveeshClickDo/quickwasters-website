package cleanup

import "testing"

// The prices the pages show stay as they are; the old ones left in comments go.
func TestOldPrices(t *testing.T) {
	const src = `<table><tr><th>Item</th><th>Price (Ex-VAT)</th></tr>
<tr><td>Bed</td><td>Starting From £70–£100</td></tr>
<!--<td>£84.00</td>--><!-- no price here -->
<tr><td>Fridge</td><td><strong>£50.00</strong> - <strong>£80.00</strong> each</td></tr>
</table>
<p>£2 million public liability insurance</p>`
	const want = `<table><tr><th>Item</th><th>Price (Ex-VAT)</th></tr>
<tr><td>Bed</td><td>Starting From £70–£100</td></tr>
<!-- no price here -->
<tr><td>Fridge</td><td><strong>£50.00</strong> - <strong>£80.00</strong> each</td></tr>
</table>
<p>£2 million public liability insurance</p>`
	log := NewLog()
	if got := string(oldPrices([]byte(src), log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["prices: old price left in a comment removed"] != 1 {
		t.Errorf("log: %v", log.Counts)
	}
}

func TestHasPrice(t *testing.T) {
	for in, want := range map[string]bool{
		"from £60":                              true,
		"from £ 60":                             true,
		"from &pound;60":                        true,
		"from &#163;60":                         true,
		`"from \u00a360"`:                       true,
		"£2 million public liability insurance": false,
		"Estimated Cost (£)":                    false,
		"Free quote":                            false,
	} {
		if got := hasPrice([]byte(in)); got != want {
			t.Errorf("hasPrice(%q) = %v, want %v", in, got, want)
		}
	}
}
