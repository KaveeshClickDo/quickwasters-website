package cleanup

import (
	"strings"
	"testing"
)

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

// "Starting from" goes before the prices in /prices/'s table of loads, and nowhere else.
func TestStartingFrom(t *testing.T) {
	const src = `<table><tr><!--<th>Load Size</th>--><th>Cubic Yards</th><th>Price (Ex-VAT)</th></tr>
<tr><!--<td>Min</td>--><td>1</td><td>£60.00 </td></tr>
<tr><td>2</td><td> &pound;80.00</td></tr>
<tr><td>3</td><td>Starting from £100.00</td></tr>
</table>
<table><tr><th>Task</th><th>Price (Ex-VAT)</th></tr>
<tr><td>Mattress</td><td>£25 each</td></tr></table>`
	const want = `<table><tr><!--<th>Load Size</th>--><th>Cubic Yards</th><th>Price (Ex-VAT)</th></tr>
<tr><!--<td>Min</td>--><td>1</td><td>Starting from £60.00 </td></tr>
<tr><td>2</td><td> Starting from &pound;80.00</td></tr>
<tr><td>3</td><td>Starting from £100.00</td></tr>
</table>
<table><tr><th>Task</th><th>Price (Ex-VAT)</th></tr>
<tr><td>Mattress</td><td>£25 each</td></tr></table>`
	log := NewLog()
	if got := string(startingFrom([]byte(src), Page{Path: "/prices/"}, log)); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if n := log.Counts[`prices: "Starting from" written before a price in /prices/'s table of loads`]; n != 2 {
		t.Errorf("log: %v", log.Counts)
	}
	if got := string(startingFrom([]byte(src), Page{Path: "/house-clearance/"}, NewLog())); got != src {
		t.Errorf("another page changed:\n%s", got)
	}
	got, wantCells := LoadPrices([]byte(want)), []string{"Starting from £60.00", "Starting from &pound;80.00", "Starting from £100.00"}
	if strings.Join(got, "|") != strings.Join(wantCells, "|") {
		t.Errorf("LoadPrices = %q, want %q", got, wantCells)
	}
}
