package cleanup

import (
	"strings"
	"testing"
)

// The markup rule: an end tag that closes nothing goes (not </p>), as do empty IDs and spans; an accordion link is
// pointed at its panel; a link to nowhere stops being one; a field named only by its placeholder gets it as its
// aria-label, unless a label or an aria attribute names it already. Well-formed markup is left as it is.
func TestMarkup(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`<p>Look <b>here</b>.</b></p>`, `<p>Look <b>here</b>.</p>`},
		{`<div><p class="t">Form</title></div>`, `<div><p class="t">Form</div>`},
		{`<p>a</p></p>`, `<p>a</p></p>`}, // a stray </p> makes an element: left for a person to look at
		{`<table><tr><th class="" id="" colspan="">A</th><td colspan="2" rowspan=" " id="x">B</td></tr></table>`,
			`<table><tr><th class="">A</th><td colspan="2" id="x">B</td></tr></table>`},
		{`<a href="#collapse-1ab" data-target="#Collapse-1ab" aria-controls="Collapse-1ab">Q</a>`,
			`<a href="#Collapse-1ab" data-target="#Collapse-1ab" aria-controls="Collapse-1ab">Q</a>`},
		{`<a class="elementor-icon" href=""><i></i></a>`, `<a class="elementor-icon"><i></i></a>`},
		{`<input type="text" placeholder="What&#039;s your postcode?" />`, `<input type="text" placeholder="What&#039;s your postcode?" aria-label="What&#39;s your postcode?" />`},
		{`<textarea placeholder="Your request" id="r"></textarea>`, `<textarea placeholder="Your request" id="r" aria-label="Your request"></textarea>`},
		{`<label for="e">Email</label><input type="email" id="e" placeholder="Email">`, `<label for="e">Email</label><input type="email" id="e" placeholder="Email">`},
		{`<label>Email <input type="email" placeholder="Email"></label>`, `<label>Email <input type="email" placeholder="Email"></label>`},
		{`<input type="search" placeholder="Search" aria-label="Search the blog">`, `<input type="search" placeholder="Search" aria-label="Search the blog">`},
		{`<input type="submit" placeholder="x" value="Go">`, `<input type="submit" placeholder="x" value="Go">`},
	} {
		if got := string(markup([]byte(c.in), NewLog())); got != c.want {
			t.Errorf("markup(%s)\n = %s\nwant %s", c.in, got, c.want)
		}
	}
	if errs := MarkupErrors([]byte(`<ul><li>a<li>b</ul><p>x<div>y</div></span><a href="/"><button>z</button></a>`)); len(errs) != 3 ||
		!strings.Contains(errs[0].Msg, "<div> inside the <p>") || !strings.Contains(errs[1].Msg, "</span> closes nothing") ||
		!strings.Contains(errs[2].Msg, "<button> inside the <a>") {
		t.Errorf("MarkupErrors: %+v", errs)
	}
}
