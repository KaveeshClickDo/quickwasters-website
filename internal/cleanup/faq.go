package cleanup

import (
	"bytes"
	"encoding/json"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// faqFix is how a page's FAQ markup comes to say what the page shows: answers gives the page's words for the
// questions it names, and questions, when set, is the page's whole list of questions and answers, in its order, for
// markup that lists too few.
type faqFix struct {
	answers   map[string]string
	questions [][2]string
}

// FAQ markup that says other things than its page shows, keyed by page. Search engines ask that FAQ markup carry the
// questions and answers the page shows, so it takes the page's words.
var faqFixes = map[string]faqFix{
	// Two answers in an older wording than the page's.
	"/harrow/": {answers: map[string]string{
		"Do you offer same day rubbish removal in Harrow?": "Yes, we offer same-day rubbish removal in Harrow, subject to our team’s availability. Our team aims to provide fast waste collection services across Harrow to help clear unwanted rubbish quickly.",
		"Do you recycle the waste you collect?":            "Yes, we prioritise responsible waste management and recycle as much collected waste as possible. Many materials such as wood, metal, and green waste are separated and sent to authorised recycling facilities.",
	}},
	// Only the first of the page's ten questions.
	"/small-business-waste-collection/": {questions: [][2]string{
		{"Can you collect waste outside business hours?", "Yes, we offer early morning, evening, and weekend slots to suit your operating hours."},
		{"Is there a contract or monthly fee?", "No contracts are required simply book and pay per collection as needed."},
		{"What if I have limited space or access?", "We specialise in navigating narrow streets, basements, and compact high street locations. Just let us know in advance."},
		{"Do I get documentation for compliance?", "Yes. Every collection comes with a Waste Transfer Note to support your business’s legal obligations."},
		{"Can I set up regular collections?", "Yes. We offer flexible weekly, fortnightly, or monthly plans based on your waste volume."},
		{"Is there a minimum charge?", "Starting from £90 + VAT, our base fee includes all loading, transportation, and waste processing costs."},
		{"What types of waste do you collect from small businesses?", "We collect mixed general waste, packaging, old stock, furniture, electronics, and non-hazardous materials."},
		{"Can I add electronic waste like computers or printers?", "Yes, WEEE items can be added to your collection and will be handled in line with data protection and recycling regulations."},
		{"Do you provide emergency or same-day collections?", "Yes, we offer same-day clear-outs for inspections, last-minute renovations, or urgent bin overflows."},
		{"How do I know what load size I need?", "Send us a photo via WhatsApp or email, and our team will estimate your load size for a fast, accurate quote."},
	}},
}

// faqMarkup gives a page in faqFixes its fix. Only the answers or the list of questions change, in place, written as
// the block writes the rest of its JSON; every other page's FAQ markup is left as it is.
func faqMarkup(src []byte, p Page, log *Log) []byte {
	fix, ok := faqFixes[p.Path]
	if !ok {
		return src
	}
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	done := 0
	for i, t := range toks {
		if typ, _ := t.Attr("type"); t.Kind != htmlscan.StartTag || t.Name != "script" || typ != "application/ld+json" ||
			t.HasClass("aioseo-schema") || i+1 >= len(toks) || toks[i+1].Kind != htmlscan.Text {
			continue
		}
		body := toks[i+1]
		raw := src[body.Start:body.End]
		var doc struct {
			Type       string          `json:"@type"`
			MainEntity json.RawMessage `json:"mainEntity"`
		}
		if json.Unmarshal(raw, &doc) != nil || doc.Type != "FAQPage" {
			continue
		}
		if fix.questions != nil {
			start, end, ok := valueSpan(raw, "mainEntity")
			if !ok {
				log.Note("%s: its FAQ markup has no list of questions to replace; left", p.Path)
				continue
			}
			list, err := questionList(fix.questions, lineIndent(raw, start))
			if err != nil {
				log.Note("%s: its FAQ questions couldn't be written (%v); left", p.Path, err)
				continue
			}
			edits = append(edits, htmlscan.Edit{Start: body.Start + start, End: body.Start + end, New: list})
			done += len(fix.questions)
			continue
		}
		var qs []struct {
			Name   string `json:"name"`
			Answer struct {
				Text string `json:"text"`
			} `json:"acceptedAnswer"`
		}
		if json.Unmarshal(doc.MainEntity, &qs) != nil {
			continue
		}
		for _, q := range qs {
			text, named := fix.answers[q.Name]
			if !named || q.Answer.Text == text {
				continue
			}
			start, end, ok := stringSpan(raw, q.Answer.Text)
			if !ok {
				log.Note("%s: the FAQ answer to %q isn't once in its markup; left", p.Path, q.Name)
				continue
			}
			edits = append(edits, htmlscan.Edit{Start: body.Start + start, End: body.Start + end, New: jsonString(text)})
			done++
		}
	}
	if want := len(fix.answers) + len(fix.questions); done < want {
		log.Note("%s: %d of the %d FAQ fixes made; the rest found nothing to change", p.Path, done, want)
	}
	if done > 0 {
		log.Add("FAQ markup: questions and answers as the page shows them", done)
	}
	return htmlscan.Apply(src, edits)
}

// stringSpan returns where the one JSON string in raw that decodes to s starts and ends, quotes included.
func stringSpan(raw []byte, s string) (start, end int, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	n := 0
	for {
		before := dec.InputOffset()
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if v, isString := tok.(string); isString && v == s {
			start, end = int(before)+bytes.IndexByte(raw[before:dec.InputOffset()], '"'), int(dec.InputOffset())
			n++
		}
	}
	return start, end, n == 1
}

// valueSpan returns where the value of the top-level key in raw's object starts and ends.
func valueSpan(raw []byte, key string) (start, end int, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return 0, 0, false
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return 0, 0, false
		}
		var v json.RawMessage // the value's own bytes, as written
		if err := dec.Decode(&v); err != nil {
			return 0, 0, false
		}
		if k == key {
			end = int(dec.InputOffset())
			return end - len(v), end, true
		}
	}
	return 0, 0, false
}

// lineIndent returns the white space that starts the line holding raw[at].
func lineIndent(raw []byte, at int) string {
	s := raw[bytes.LastIndexByte(raw[:at], '\n')+1 : at]
	return string(s[:len(s)-len(bytes.TrimLeft(s, " \t"))])
}

// questionList writes qas as a JSON list of Questions, as a block indented by indent writes its JSON: one key a
// line, each line after the first starting with indent and nested by indent. With no indent it's one line.
func questionList(qas [][2]string, indent string) (string, error) {
	type answer struct {
		Type string `json:"@type"`
		Text string `json:"text"`
	}
	type question struct {
		Type   string `json:"@type"`
		Name   string `json:"name"`
		Answer answer `json:"acceptedAnswer"`
	}
	list := make([]question, len(qas))
	for i, qa := range qas {
		list[i] = question{"Question", qa[0], answer{"Answer", qa[1]}}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent(indent, indent)
	if err := enc.Encode(list); err != nil {
		return "", err
	}
	return strings.ReplaceAll(strings.TrimSpace(b.String()), "</", `<\/`), nil
}

// jsonString writes s as a JSON string, as the blocks write theirs.
func jsonString(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes
	return strings.ReplaceAll(strings.TrimSpace(b.String()), "</", `<\/`)
}
