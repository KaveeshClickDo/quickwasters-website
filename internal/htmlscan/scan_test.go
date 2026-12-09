package htmlscan

import (
	"strings"
	"testing"
)

func TestScanCoversEveryByte(t *testing.T) {
	src := `<!DOCTYPE html><html><head><title>A <b> title</title>
<script>if (a < b && c > d) { x = "</div>"; }</script><style>p>a{color:red}</style></head>
<body class="x y"><!-- a comment with <div> inside --><div id='a' data-x=1 hidden>text &amp; more < 3</div>
<img src="/a.png" alt="a > b"/><p>end</p></body></html>`
	toks := Scan([]byte(src))
	pos := 0
	var b strings.Builder
	for _, tk := range toks {
		if tk.Start != pos {
			t.Fatalf("gap or overlap at %d (token starts at %d)", pos, tk.Start)
		}
		b.WriteString(src[tk.Start:tk.End])
		pos = tk.End
	}
	if pos != len(src) || b.String() != src {
		t.Fatalf("tokens don't rebuild the source")
	}
}

func TestScanTagsAndRawText(t *testing.T) {
	src := `<div id='a' data-x=1 hidden>x</div><script src="/s.js">var s = "<div>";</script><img src="/a.png" alt="a > b"/>`
	toks := Scan([]byte(src))
	var starts []string
	for _, tk := range toks {
		if tk.Kind == StartTag {
			starts = append(starts, tk.Name)
		}
	}
	if got := strings.Join(starts, ","); got != "div,script,img" {
		t.Fatalf("start tags = %s; the <div> inside the script must be text", got)
	}
	div := toks[0]
	if v, _ := div.Attr("id"); v != "a" {
		t.Errorf("id = %q", v)
	}
	if v, _ := div.Attr("data-x"); v != "1" {
		t.Errorf("data-x = %q", v)
	}
	if _, ok := div.Attr("hidden"); !ok {
		t.Error("hidden attribute missing")
	}
	img := toks[len(toks)-1]
	if v, _ := img.Attr("alt"); v != "a > b" || !img.SelfClosing {
		t.Errorf("img alt = %q, self-closing = %v", v, img.SelfClosing)
	}
	a := img.Attrs[0]
	if src[a.ValStart:a.ValEnd] != "/a.png" {
		t.Errorf("value position wrong: %q", src[a.ValStart:a.ValEnd])
	}
}

func TestMatchingEnd(t *testing.T) {
	src := `<div id="outer"><div><br><img src="a"></div><p>x</p></div><div>after</div>`
	toks := Scan([]byte(src))
	end := MatchingEnd(toks, 0)
	if end < 0 || src[toks[0].Start:toks[end].End] != `<div id="outer"><div><br><img src="a"></div><p>x</p></div>` {
		t.Fatalf("matching end wrong: %d", end)
	}
}

func TestApply(t *testing.T) {
	src := []byte("0123456789")
	got := string(Apply(src, []Edit{
		{Start: 6, End: 6, New: "+"}, // insert
		{Start: 2, End: 5, New: "x"}, // replace 234
		{Start: 3, End: 4, New: "y"}, // inside the edit above: dropped
		{Start: 8, End: 10},          // delete 89
	}))
	if got != "01x5+67" {
		t.Fatalf("got %q", got)
	}
}
