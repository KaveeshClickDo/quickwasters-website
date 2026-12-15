package cleanup

import (
	"testing"
)

func TestSpelling(t *testing.T) {
	const src = `<input id="sliderSubmitBtn" type="submit" name="" value="Get a Quate">
<h3>Rubish Clearance Service</h3>
<p>No rubish here. <a href="/rubish-removal/" title="Rubish">Rubbish removal</a></p>
<script>var label = "Get a Quate";</script>`
	const want = `<input id="sliderSubmitBtn" type="submit" name="" value="Get a Quote">
<h3>Rubbish Clearance Service</h3>
<p>No rubbish here. <a href="/rubish-removal/" title="Rubbish">Rubbish removal</a></p>
<script>var label = "Get a Quate";</script>`
	log := NewLog()
	got := string(spelling([]byte(src), log))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if log.Counts["spelling: mistake fixed"] != 4 {
		t.Errorf("log: %v", log.Counts)
	}
	// The check counts what's left anywhere, the address and the script too.
	if n := Misspelled([]byte(got)); n != 2 {
		t.Errorf("Misspelled after = %d, want 2", n)
	}
}
