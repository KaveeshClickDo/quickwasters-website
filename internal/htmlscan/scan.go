// Package htmlscan finds the tags, comments and text of an HTML file by their byte positions, so the clean-up can
// change parts of a page and leave every other byte exactly as it was.
//
// It is not a full HTML parser: it doesn't build a tree or fix broken markup. It reads the WordPress export, which
// is machine-written, and the tests show what it handles.
package htmlscan

import (
	"bytes"
	"strings"
)

// Kind is the type of a token.
type Kind int

// Token kinds.
const (
	Text Kind = iota
	StartTag
	EndTag
	Comment
	Doctype // also <?…> and other <!…> declarations
)

// Attr is one attribute of a start tag. Value is as written in the file (entities are not decoded).
type Attr struct {
	Name             string // lower case
	Value            string
	Start, End       int // the whole attribute in the source
	ValStart, ValEnd int // the value without its quotes; both -1 if the attribute has no value
}

// Token is one piece of the file. Start and End are byte offsets into the scanned source.
type Token struct {
	Kind        Kind
	Name        string // lower-case tag name, for StartTag and EndTag
	Start, End  int
	Attrs       []Attr
	SelfClosing bool
}

// Attr returns the value of the named attribute (lower case) and whether the tag has it.
func (t Token) Attr(name string) (string, bool) {
	for _, a := range t.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// HasClass reports whether the tag's class attribute contains the class c.
func (t Token) HasClass(c string) bool {
	v, _ := t.Attr("class")
	for _, f := range strings.Fields(v) {
		if f == c {
			return true
		}
	}
	return false
}

// rawText elements hold text up to their own end tag, even if it looks like markup.
var rawText = map[string]bool{
	"script": true, "style": true, "textarea": true, "title": true,
	"xmp": true, "iframe": true, "noembed": true, "noframes": true,
}

// Void elements never have an end tag.
var Void = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true,
	"link": true, "meta": true, "source": true, "track": true, "wbr": true,
}

// Scan splits src into tokens. Every byte of src belongs to exactly one token, in order.
func Scan(src []byte) []Token {
	var toks []Token
	n := len(src)
	textStart := 0
	flush := func(end int) {
		if end > textStart {
			toks = append(toks, Token{Kind: Text, Start: textStart, End: end})
		}
	}
	i := 0
	for i < n {
		if src[i] != '<' {
			i++
			continue
		}
		switch {
		case bytes.HasPrefix(src[i:], []byte("<!--")):
			flush(i)
			end := n
			if k := bytes.Index(src[i+4:], []byte("-->")); k >= 0 {
				end = i + 4 + k + 3
			}
			toks = append(toks, Token{Kind: Comment, Start: i, End: end})
			i, textStart = end, end
		case i+1 < n && (src[i+1] == '!' || src[i+1] == '?'):
			flush(i)
			end := n
			if k := bytes.IndexByte(src[i:], '>'); k >= 0 {
				end = i + k + 1
			}
			toks = append(toks, Token{Kind: Doctype, Start: i, End: end})
			i, textStart = end, end
		case i+2 < n && src[i+1] == '/' && isLetter(src[i+2]):
			flush(i)
			j := i + 2
			for j < n && isNameChar(src[j]) {
				j++
			}
			name := strings.ToLower(string(src[i+2 : j]))
			end := n
			if k := bytes.IndexByte(src[j:], '>'); k >= 0 {
				end = j + k + 1
			}
			toks = append(toks, Token{Kind: EndTag, Name: name, Start: i, End: end})
			i, textStart = end, end
		case i+1 < n && isLetter(src[i+1]):
			flush(i)
			t := startTag(src, i)
			toks = append(toks, t)
			i, textStart = t.End, t.End
			if rawText[t.Name] && !t.SelfClosing {
				// The content runs to the first matching end tag, whatever it contains.
				close := indexFold(src[i:], "</"+t.Name)
				end := n
				if close >= 0 {
					end = i + close
				}
				if end > i {
					toks = append(toks, Token{Kind: Text, Start: i, End: end})
				}
				i, textStart = end, end
			}
		default:
			i++ // a "<" that doesn't open a tag is text
		}
	}
	flush(n)
	return toks
}

// startTag reads the start tag at src[i] ("<name …>").
func startTag(src []byte, i int) Token {
	n := len(src)
	j := i + 1
	for j < n && isNameChar(src[j]) {
		j++
	}
	t := Token{Kind: StartTag, Name: strings.ToLower(string(src[i+1 : j])), Start: i}
	for j < n {
		for j < n && isSpace(src[j]) {
			j++
		}
		if j >= n {
			break
		}
		if src[j] == '>' {
			t.End = j + 1
			return t
		}
		if src[j] == '/' {
			if j+1 < n && src[j+1] == '>' {
				t.SelfClosing = true
				t.End = j + 2
				return t
			}
			j++
			continue
		}
		a := Attr{Start: j, ValStart: -1, ValEnd: -1}
		k := j
		for k < n && !isSpace(src[k]) && src[k] != '=' && src[k] != '>' && !(src[k] == '/' && k+1 < n && src[k+1] == '>') {
			k++
		}
		if k == j { // a stray "=": skip it
			k++
		}
		a.Name = strings.ToLower(string(src[j:k]))
		m := k
		for m < n && isSpace(src[m]) {
			m++
		}
		if m < n && src[m] == '=' {
			m++
			for m < n && isSpace(src[m]) {
				m++
			}
			if m < n && (src[m] == '"' || src[m] == '\'') {
				q := src[m]
				e := bytes.IndexByte(src[m+1:], q)
				if e < 0 {
					e = n - m - 1
				}
				a.ValStart, a.ValEnd = m+1, m+1+e
				k = min(m+1+e+1, n)
			} else {
				e := m
				for e < n && !isSpace(src[e]) && src[e] != '>' {
					e++
				}
				a.ValStart, a.ValEnd = m, e
				k = e
			}
			a.Value = string(src[a.ValStart:a.ValEnd])
		}
		a.End = k
		t.Attrs = append(t.Attrs, a)
		j = k
	}
	t.End = n
	return t
}

// MatchingEnd returns the index of the end tag that closes the start tag toks[i], counting nested tags of the same
// name, or -1 if there is none. Void elements and self-closed tags close themselves, so they return i.
func MatchingEnd(toks []Token, i int) int {
	t := toks[i]
	if t.Kind != StartTag {
		return -1
	}
	if Void[t.Name] || t.SelfClosing {
		return i
	}
	depth := 0
	for k := i; k < len(toks); k++ {
		switch {
		case toks[k].Kind == StartTag && toks[k].Name == t.Name && !toks[k].SelfClosing:
			depth++
		case toks[k].Kind == EndTag && toks[k].Name == t.Name:
			depth--
			if depth == 0 {
				return k
			}
		}
	}
	return -1
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isNameChar(c byte) bool {
	return isLetter(c) || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' || c == '.'
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// indexFold is bytes.Index with an ASCII case-insensitive match of s (which must be lower case).
func indexFold(b []byte, s string) int {
	for i := 0; i+len(s) <= len(b); i++ {
		ok := true
		for j := 0; j < len(s); j++ {
			c := b[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != s[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}
