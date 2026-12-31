// Package sitecheck tests the website folder itself: every page calls the shared parts, nothing still needs
// WordPress, every form posts to the CMS, and every file a page or blog post names is there.
package sitecheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"quickwasters-website/internal/cleanup"
	"quickwasters-website/internal/htmlscan"
	"quickwasters-website/internal/sitemap"
)

const site = "../../site"

// Folders that hold files, not pages.
var notPages = sitemap.NotPages

func pages(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		rel, _ := filepath.Rel(site, p)
		rel = filepath.ToSlash(rel)
		for _, n := range notPages {
			if strings.HasPrefix(rel, n) {
				return nil
			}
		}
		b, err := os.ReadFile(p)
		out[rel] = b
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no pages in site/")
	}
	return out
}

func part(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(site, "parts", name))
	if err != nil || len(bytes.TrimSpace(b)) == 0 {
		t.Fatalf("part %s missing or empty: %v", name, err)
	}
	return b
}

// Every picture on every page and part has an alt attribute: words that say what it shows, or alt="" for
// decoration, which screen readers pass over. Without one they read out the file's name.
func TestEveryPictureHasAlt(t *testing.T) {
	files := pages(t)
	for _, p := range cleanup.OwnParts {
		files["parts/"+p] = part(t, p)
	}
	for name, b := range files {
		for _, tok := range htmlscan.Scan(b) {
			if tok.Kind != htmlscan.StartTag || tok.Name != "img" {
				continue
			}
			if _, has := tok.Attr("alt"); !has {
				src, _ := tok.Attr("src")
				t.Errorf("%s: %s has no alt", name, src)
			}
		}
	}
}

// Every page calls the header and the footer once, around one <main id="qw-main"> (the header's "Skip to main
// content" link goes to it), and has no menu or footer of its own.
func TestEveryPageCallsTheSharedParts(t *testing.T) {
	part(t, "header.html")
	part(t, "footer.html")
	for name, b := range pages(t) {
		s := string(b)
		h, f := strings.Count(s, cleanup.HeaderInclude), strings.Count(s, cleanup.FooterInclude)
		if h != 1 || f != 1 {
			t.Errorf("%s: %d header and %d footer include lines, want 1 each", name, h, f)
			continue
		}
		body, header, footer := strings.Index(s, "<body"), strings.Index(s, cleanup.HeaderInclude), strings.Index(s, cleanup.FooterInclude)
		main, mainEnd := strings.Index(s, cleanup.MainStart), strings.Index(s, cleanup.MainEnd)
		if body < 0 || header < body || main < header || mainEnd < main || footer < mainEnd {
			t.Errorf("%s: the include lines and <main id=\"qw-main\"> are out of place", name)
		}
		if strings.Count(s, "<main") != 1 {
			t.Errorf("%s: %d <main> elements, want 1", name, strings.Count(s, "<main"))
		}
		if strings.Contains(s, `id="mega-menu-wrap-primary"`) || strings.Contains(s, "<footer>") || strings.Contains(s, `id="myModal"`) {
			t.Errorf("%s: still has the theme's menu, footer or quote pop-up", name)
		}
	}
}

// Every page links the header and footer's stylesheets last in its head, so they win over the old pages' own (the
// pages rebuilt by hand load no old stylesheets, and link their own after them), the old pages link the fixes to
// their own layout right before them, and none loads the theme header's files.
func TestEveryPageLoadsTheParts(t *testing.T) {
	for name, b := range pages(t) {
		var styles []string
		inHead := true
		for _, tok := range htmlscan.Scan(b) {
			if tok.Kind == htmlscan.EndTag && tok.Name == "head" {
				inHead = false
			}
			if tok.Kind != htmlscan.StartTag {
				continue
			}
			addr := loads(tok)
			path, _, _ := strings.Cut(addr, "?")
			if slices.Contains(cleanup.OldHeaderFiles, path) {
				t.Errorf("%s loads %s, a file of the theme's header", name, path)
			}
			if inHead && tok.Name == "link" && addr != "" {
				styles = append(styles, path) // without its version
			}
		}
		n := len(cleanup.PartsStyles)
		if cleanup.IsHandBuilt(name) {
			if i := slices.Index(styles, cleanup.PartsStyles[0]); i < 0 || i+n > len(styles) || !slices.Equal(styles[i:i+n], cleanup.PartsStyles) {
				t.Errorf("%s: doesn't link the parts' stylesheets %v", name, cleanup.PartsStyles)
			}
		} else if want := append([]string{cleanup.OldPageStyles}, cleanup.PartsStyles...); len(styles) < n+1 || !slices.Equal(styles[len(styles)-n-1:], want) {
			t.Errorf("%s: %v aren't the last stylesheets in its head", name, want)
		}
	}
}

// The menu or the footer links every page of the pages' sitemap, so every page has a link on every page (the original
// site's menu and footer left 11 pages linked from nowhere), and the footer links the privacy policy; and every link in
// the header and footer to a page of the site goes to a page that's there, or to the blog, which the CMS serves.
func TestMenuLinksEveryPage(t *testing.T) {
	links := func(b []byte) map[string]bool {
		out := map[string]bool{}
		for _, tok := range htmlscan.Scan(b) {
			if href, ok := tok.Attr("href"); ok && tok.Kind == htmlscan.StartTag && tok.Name == "a" && strings.HasPrefix(href, "/") {
				out[href] = true
			}
		}
		return out
	}
	header, footer := links(part(t, "header.html")), links(part(t, "footer.html"))
	pages, err := sitemap.Pages(site)
	if err != nil {
		t.Fatal(err)
	}
	isPage := map[string]bool{"/blog/": true}
	for _, p := range pages {
		isPage[p.Path] = true
		switch {
		case p.Path == "/privacy-policy/":
			if !footer[p.Path] {
				t.Errorf("the footer doesn't link %s", p.Path)
			}
		case !header[p.Path] && !footer[p.Path]:
			t.Errorf("neither the menu nor the footer links %s", p.Path)
		}
	}
	for name, l := range map[string]map[string]bool{"header.html": header, "footer.html": footer} {
		for href := range l {
			if path, _, _ := strings.Cut(href, "#"); path != "" && !isPage[path] {
				t.Errorf("parts/%s links %s, which isn't a page of the site", name, href)
			}
		}
	}
}

// The header, the footer, the blog's parts and the pages rebuilt in the new design are plain HTML: the parts'
// classes all start with "qw-" (so the old theme's styles can't reach them), and none has inline scripts, event
// handler attributes or style attributes. Scripts come from files, and the only script blocks are structured data.
func TestNewDesignIsPlainHTML(t *testing.T) {
	files := map[string][]byte{}
	for _, p := range []string{"header.html", "footer.html", "blog-banner.html", "blog-quote.html", "blog-sidebar.html"} {
		files["parts/"+p] = part(t, p)
	}
	all := pages(t)
	for _, f := range cleanup.HandBuilt {
		if all[f] == nil {
			t.Fatalf("%s is in cleanup.HandBuilt but isn't a page", f)
		}
		files[f] = all[f]
	}
	for name, b := range files {
		toks := htmlscan.Scan(b)
		for i, tok := range toks {
			if tok.Kind != htmlscan.StartTag {
				continue
			}
			for _, a := range tok.Attrs {
				switch {
				case strings.HasPrefix(a.Name, "on") || a.Name == "style":
					t.Errorf("%s: <%s %s=…>", name, tok.Name, a.Name)
				case a.Name == "class" && strings.HasPrefix(name, "parts/"):
					for _, c := range strings.Fields(a.Value) {
						if !strings.HasPrefix(c, "qw-") {
							t.Errorf("%s: class %q", name, c)
						}
					}
				}
			}
			if tok.Name == "script" {
				typ, _ := tok.Attr("type")
				_, hasSrc := tok.Attr("src")
				empty := i+1 < len(toks) && toks[i+1].Kind == htmlscan.EndTag
				if !strings.EqualFold(typ, "application/ld+json") && !(hasSrc && empty) {
					t.Errorf("%s: an inline script", name)
				}
			}
		}
	}
}

// The header, the footer and the pages in the new design say how big every image is, so nothing jumps while the
// pictures load, and give each one alt text: words for a picture that shows something, empty for one that decorates.
func TestNewDesignImagesHaveSizesAndAlt(t *testing.T) {
	files := map[string][]byte{"parts/header.html": part(t, "header.html"), "parts/footer.html": part(t, "footer.html")}
	all := pages(t)
	for _, f := range cleanup.HandBuilt {
		files[f] = all[f]
	}
	for name, b := range files {
		for _, tok := range htmlscan.Scan(b) {
			if tok.Kind != htmlscan.StartTag || tok.Name != "img" {
				continue
			}
			src, _ := tok.Attr("src")
			for _, a := range []string{"width", "height", "alt"} {
				if _, ok := tok.Attr(a); !ok {
					t.Errorf("%s: <img src=%q> has no %s", name, src, a)
				}
			}
		}
	}
}

// wordBreakWord is a line break with a word right before it and a word right after it.
var wordBreakWord = regexp.MustCompile(`[^\s>]{1,30}<br\b[^>]*>[^\s<]{1,30}`)

// In the header, the footer and the pages in the new design, a line break between two words has a space before it.
// Their stylesheets hide some breaks on phones (in the process section's heading, for one), and without the space
// the two words run together ("WastersHandles"). Where the break shows, the space changes nothing.
func TestLineBreaksKeepWordsApart(t *testing.T) {
	files := map[string][]byte{"parts/header.html": part(t, "header.html"), "parts/footer.html": part(t, "footer.html")}
	all := pages(t)
	for _, f := range cleanup.HandBuilt {
		files[f] = all[f]
	}
	for name, b := range files {
		for _, m := range wordBreakWord.FindAll(b, -1) {
			t.Errorf("%s: %q: put a space before the <br>, so the words stay apart where a stylesheet hides the break", name, m)
		}
	}
}

// The FAQ markup of every page carries the questions and answers the page shows, word for word, as search engines
// ask. Punctuation aside: on some old pages the markup has a dash or a full stop that the page's text lacks.
func TestFAQMarkupMatchesThePage(t *testing.T) {
	all := pages(t)
	for f := range all {
		shown := " " + words(pageText(all[f])) + " "
		faqs := 0
		for _, block := range ldBlocks(t, f, all[f]) {
			for _, n := range nodes(block) {
				if n["@type"] != "FAQPage" {
					continue
				}
				faqs++
				questions, _ := n["mainEntity"].([]any)
				if len(questions) == 0 {
					t.Errorf("%s: an FAQPage with no list of questions", f)
				}
				for _, q := range questions {
					q, _ := q.(map[string]any)
					answer, _ := q["acceptedAnswer"].(map[string]any)
					if faqLeftOut[f] == str(q["name"]) {
						continue
					}
					for _, s := range []string{str(q["name"]), str(answer["text"])} {
						if w := words(s); w == "" || !strings.Contains(shown, " "+w+" ") {
							t.Errorf("%s: the FAQ markup says %q, which the page doesn't show", f, s)
						}
					}
				}
			}
		}
		if faqs > 1 {
			t.Errorf("%s: %d FAQPage blocks, want one", f, faqs)
		}
	}
}

// FAQ markup the check leaves out, by page and question. Under this question the office furniture page shows the
// answer to the question before it, and the business hasn't said yet what the answer is, so the markup's stays.
var faqLeftOut = map[string]string{"office-furniture-removal/index.html": "Is there a minimum charge?"}

// words returns the words of s with one space between each: its letters and digits, with any apostrophes inside
// them (curly or straight, the same).
func words(s string) string {
	s = strings.NewReplacer("’", "'", "‘", "'").Replace(s)
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	}), " ")
}

// pageText returns the words a page shows: the text of its body outside scripts and styles, entities decoded and
// runs of white space made one space.
func pageText(b []byte) string {
	var sb strings.Builder
	skip, inBody := "", false
	for _, tok := range htmlscan.Scan(b) {
		switch {
		case tok.Kind == htmlscan.StartTag && tok.Name == "body":
			inBody = true
		case tok.Kind == htmlscan.StartTag && (tok.Name == "script" || tok.Name == "style"):
			skip = tok.Name
		case tok.Kind == htmlscan.EndTag && tok.Name == skip:
			skip = ""
		case tok.Kind == htmlscan.Text && inBody && skip == "":
			sb.Write(b[tok.Start:tok.End])
			sb.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(html.UnescapeString(sb.String())), " ")
}

// Every link to the site's own stylesheets and scripts carries the version of the file as it is now, so browsers
// that keep files for a week still fetch a changed one at once. After changing a file under site/assets/, run
// go run ./cmd/versions.
func TestOwnFilesHaveVersions(t *testing.T) {
	versions := cleanup.SiteVersions(site)
	for name, b := range shown(t) {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		for _, tok := range htmlscan.Scan(b) {
			if tok.Kind != htmlscan.StartTag || (tok.Name != "link" && tok.Name != "script") {
				continue
			}
			for _, a := range []string{"href", "src"} {
				addr, _ := tok.Attr(a)
				path, own := cleanup.OwnAsset(addr)
				if !own {
					continue
				}
				v, ok := versions(path)
				if !ok {
					t.Errorf("%s: %s isn't there", name, path)
				} else if addr != path+"?v="+v {
					t.Errorf("%s: %s should be %s?v=%s (run go run ./cmd/versions)", name, addr, path, v)
				}
			}
		}
	}
}

// Every form that posts to the CMS carries its spam checks right after its start tag: the time stamp nginx writes in,
// and the field people leave empty, which the page's stylesheet keeps out of the layout, away from autofill.
func TestFormsCarryTheSpamChecks(t *testing.T) {
	forms := 0
	for name, b := range pages(t) {
		for _, tok := range htmlscan.Scan(b) {
			action, _ := tok.Attr("action")
			if tok.Kind != htmlscan.StartTag || tok.Name != "form" || !strings.HasPrefix(action, "/api/forms/") {
				continue
			}
			forms++
			if !bytes.HasPrefix(b[tok.End:], []byte(cleanup.FormGuard)) {
				t.Errorf("%s: the form posting to %s has no spam checks", name, action)
			}
			if !bytes.Contains(b, []byte(`href="/assets/css/qw-parts.css?v=`)) {
				t.Errorf("%s: no qw-parts.css, which keeps the form's trap out of the layout", name)
			}
		}
	}
	if forms != 3 {
		t.Errorf("%d forms post to the CMS, want 3 (contact, quote and data request)", forms)
	}
	css, err := os.ReadFile(filepath.Join(site, "assets", "css", "qw-parts.css"))
	if err != nil {
		t.Fatal(err)
	}
	rule := regexp.MustCompile(`(?s)\.qw-hp\s*\{([^}]*)\}`).FindSubmatch(css)
	if rule == nil || !regexp.MustCompile(`display:\s*none\s*!important`).Match(rule[1]) {
		t.Error("qw-parts.css: .qw-hp should be display: none !important, or autofill can fill the forms' trap")
	}
}

func TestNothingNeedsWordPress(t *testing.T) {
	files := pagesAndParts(t)
	later := map[string]bool{}
	for _, c := range cleanup.Checks {
		if c.Later != "" {
			later[c.Name] = true
		}
	}
	for name, b := range files {
		for check, n := range cleanup.Leftovers(b) {
			if !later[check] {
				t.Errorf("%s: %s × %d", name, check, n)
			}
		}
	}
}

// Each page's own tags: one H1, British English, and share tags for a website's page, not an article.
func TestHeadingsLanguageAndShareTags(t *testing.T) {
	for name, b := range pages(t) {
		s := string(b)
		if n := len(regexp.MustCompile(`(?i)<h1[\s>]`).FindAllString(s, -1)); n != 1 {
			t.Errorf("%s: %d H1s, want 1", name, n)
		}
		for _, want := range []*regexp.Regexp{
			regexp.MustCompile(`<html lang="en-GB"`),
			regexp.MustCompile(`<meta property="og:locale" content="en_GB"\s*/?>`), // saved live pages end tags with " />"
			regexp.MustCompile(`<meta property="og:type" content="website"\s*/?>`),
		} {
			if !want.MatchString(s) {
				t.Errorf("%s: no %s", name, want)
			}
		}
		if strings.Contains(s, `property="article:`) {
			t.Errorf("%s: article-only share tags", name)
		}
	}
}

// Every page has a share picture, which a link's preview in a chat app or on social media shows: one og:image, at
// the live address of a file the site has, and the same picture for X (twitter:image).
func TestEveryPageHasASharePicture(t *testing.T) {
	for name, b := range pages(t) {
		og, tw := metaValues(b, "property", "og:image"), metaValues(b, "name", "twitter:image")
		if len(og) != 1 {
			t.Errorf("%s: %d share pictures (og:image), want 1", name, len(og))
			continue
		}
		if file, ok := strings.CutPrefix(og[0], cleanup.LiveSite+"/"); !ok {
			t.Errorf("%s: the share picture %s isn't at an address of %s", name, og[0], cleanup.LiveSite)
		} else if _, err := os.Stat(filepath.Join(site, filepath.FromSlash(file))); err != nil {
			t.Errorf("%s: the share picture %s isn't in site/", name, og[0])
		}
		if len(tw) != 1 || tw[0] != og[0] {
			t.Errorf("%s: twitter:image %q, want one, the share picture", name, tw)
		}
	}
}

// Every page has a description, which search results show under its title and share previews under its picture: one
// description tag, one og:description and one twitter:description, none empty. Five pages give share previews other
// words than search results, as the live site does.
func TestEveryPageHasADescription(t *testing.T) {
	for name, b := range pages(t) {
		for _, k := range [][2]string{{"name", "description"}, {"property", "og:description"}, {"name", "twitter:description"}} {
			if v := metaValues(b, k[0], k[1]); len(v) != 1 || strings.TrimSpace(v[0]) == "" {
				t.Errorf("%s: %d %s tags, want one with words in it", name, len(v), k[1])
			}
		}
	}
}

// metaValues returns the content of each meta tag whose attr (name or property) is key, entities decoded.
func metaValues(b []byte, attr, key string) []string {
	var out []string
	for _, tok := range htmlscan.Scan(b) {
		if v, _ := tok.Attr(attr); tok.Kind == htmlscan.StartTag && tok.Name == "meta" && v == key {
			c, _ := tok.Attr("content")
			out = append(out, html.UnescapeString(c))
		}
	}
	return out
}

// Each page shows its title at every screen size, once: its H1 isn't inside a block that a screen size hides, and no
// copy of it shows on phones only, as the old theme wrote them.
func TestOneTitleAtEverySize(t *testing.T) {
	for name, b := range pages(t) {
		for _, p := range cleanup.TitleProblems(b) {
			t.Errorf("%s: %s", name, p)
		}
	}
}

// The privacy page's side menu links to its three sections, which are on the page (they were tabs whose scripts the
// live site lacks).
func TestPrivacyMenuLinks(t *testing.T) {
	const name = "privacy-policy/index.html"
	b, ok := pages(t)[name]
	if !ok || !bytes.Contains(b, []byte("pp_side_menu")) {
		t.Fatalf("%s: no side menu", name)
	}
	for _, p := range cleanup.PrivacyMenuProblems(b) {
		t.Errorf("%s: %s", name, p)
	}
	for _, id := range []string{"data-request-form", "terms-and-condition", "data-privacy"} {
		if !bytes.Contains(b, []byte(`<a href="#`+id+`">`)) {
			t.Errorf("%s: no menu link to #%s", name, id)
		}
	}
}

// No page or part has an image tag without an address, in a comment or not.
func TestNoImagesWithoutAnAddress(t *testing.T) {
	for name, b := range pagesAndParts(t) {
		if n := cleanup.EmptyImageTags(b); n > 0 {
			t.Errorf("%s: %d image tags with no address", name, n)
		}
	}
}

// The live site's spelling mistakes stay fixed: "Get a Quate" and "Rubish".
func TestSpellingMistakesFixed(t *testing.T) {
	for name, b := range shown(t) {
		if n := cleanup.Misspelled(b); n > 0 {
			t.Errorf("%s: %d spelling mistakes", name, n)
		}
	}
}

// The prices page's table of loads says "Starting from" before each price, as the home page and the service pages
// do: a price there is the least a load of that size costs.
func TestPricesSayStartingFrom(t *testing.T) {
	cells := cleanup.LoadPrices(pages(t)["prices/index.html"])
	if len(cells) == 0 {
		t.Fatal("prices/index.html: no table of loads with prices")
	}
	for _, c := range cells {
		if !strings.HasPrefix(c, "Starting from ") {
			t.Errorf("prices/index.html: a price in the table of loads reads %q", c)
		}
	}
}

// Search engines may index every page. The export hid the prices, contact and privacy pages.
func TestEveryPageMayBeIndexed(t *testing.T) {
	for name, b := range pages(t) {
		for _, tok := range htmlscan.Scan(b) {
			n, _ := tok.Attr("name")
			c, _ := tok.Attr("content")
			if tok.Kind == htmlscan.StartTag && tok.Name == "meta" && strings.EqualFold(n, "robots") && strings.Contains(strings.ToLower(c), "noindex") {
				t.Errorf("%s: robots %q", name, c)
			}
		}
	}
}

// The phone numbers are written one way in every page, part and error page and in llms.txt, in the text
// ("020 3538 0765") and in the links ("tel:+442035380765"), and no page has a number the site doesn't know.
func TestPhonesWrittenOneWay(t *testing.T) {
	for name, b := range shown(t) {
		if n := cleanup.PhonesLeft(b); n > 0 {
			t.Errorf("%s: %d numbers or links written another way, or unknown", name, n)
		}
	}
}

// llms.txt names the site in its H1 and links the site's pages: each page of the pages' sitemap once, except the home
// page and the privacy policy, and the blog, which the CMS serves. A page added to the site goes in it too.
func TestLLMsTxt(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(site, "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "# " + cleanup.Brand + "\n"; !strings.HasPrefix(string(b), want) {
		t.Errorf("llms.txt should start with %q", want)
	}
	linked := map[string]bool{}
	for _, m := range regexp.MustCompile(`\]\(([^)\s]+)\)`).FindAllStringSubmatch(string(b), -1) {
		path, ok := strings.CutPrefix(m[1], sitemap.SiteURL)
		if !ok || !strings.HasPrefix(path, "/") {
			t.Errorf("a link that isn't to the site: %s", m[1])
			continue
		}
		if linked[path] {
			t.Errorf("%s is linked twice", path)
		}
		linked[path] = true
	}
	pages, err := sitemap.Pages(site)
	if err != nil {
		t.Fatal(err)
	}
	inSitemap := map[string]bool{"/blog/": true}
	for _, p := range pages {
		inSitemap[p.Path] = true
		if !linked[p.Path] && p.Path != "/" && p.Path != "/privacy-policy/" {
			t.Errorf("%s is in the sitemap but not in llms.txt", p.Path)
		}
	}
	for path := range linked {
		if !inSitemap[path] {
			t.Errorf("llms.txt links %s, which isn't a page in the sitemap", path)
		}
	}
}

// No page, part, error page or llms.txt uses the long dash "—" (the user, 2026-12-14): the old pages write a spaced
// hyphen, and the new text has none.
func TestNoLongDashes(t *testing.T) {
	for name, b := range shown(t) {
		if n := cleanup.LongDashes(b); n > 0 {
			t.Errorf("%s: %d long dashes", name, n)
		}
	}
}

// The brand is spelled "Quick Wasters" in every page, part and error page and in llms.txt. Addresses, handles and
// the reviews widget, which shows customers' own words, keep "Quickwasters".
func TestBrandSpelledOneWay(t *testing.T) {
	for name, b := range shown(t) {
		if n := cleanup.OldBrand(b); n > 0 {
			t.Errorf("%s: %q × %d", name, "Quickwasters", n)
		}
	}
}

// The structured data: the shared part describes the business and the website once, and each page's own graph
// points to them.
func TestStructuredData(t *testing.T) {
	part := ldBlocks(t, "parts/schema.html", part(t, "schema.html"))
	if len(part) != 1 {
		t.Fatalf("the schema part should hold one JSON-LD block, not %d", len(part))
	}
	shared := nodes(part[0])
	defined := map[string]bool{}
	for _, n := range shared {
		defined[str(n["@id"])] = true
	}
	for _, id := range []string{cleanup.OrganizationID, cleanup.WebSiteID} {
		if !defined[id] {
			t.Errorf("the schema part doesn't define %s", id)
		}
	}

	services := 0
	for name, b := range pages(t) {
		s := string(b)
		head := s[:max(strings.Index(s, "</head>"), 0)]
		if strings.Count(s, cleanup.SchemaInclude) != 1 || !strings.Contains(head, cleanup.SchemaInclude) {
			t.Errorf("%s: the schema part's include line should be in the head, once", name)
		}
		ids := map[string]bool{}
		for k := range defined {
			ids[k] = true
		}
		var all []map[string]any
		for _, block := range ldBlocks(t, name, b) {
			for _, n := range nodes(block) {
				all = append(all, n)
				collectIDs(n, ids)
			}
		}
		for _, n := range all {
			typ := fmt.Sprint(n["@type"])
			switch typ {
			case "Organization", "LocalBusiness", "WebSite", "Person":
				t.Errorf("%s: a %s node; the shared part has the business and the website", name, typ)
			case "Service":
				services++
			}
			walk(n, "", func(key string, v any) {
				switch x := v.(type) {
				case string:
					if key == "inLanguage" && x != cleanup.Lang {
						t.Errorf("%s: inLanguage %q", name, x)
					}
					if (key == "@id" || key == "url" || key == "item") && !strings.HasPrefix(x, cleanup.LiveSite+"/") {
						t.Errorf("%s: %s %q isn't a live address", name, key, x)
					}
					if strings.Contains(x, "/author/") || strings.Contains(x, "&#") {
						t.Errorf("%s: %q", name, x)
					}
				case map[string]any:
					if len(x) == 1 && x["@id"] != nil && !ids[str(x["@id"])] {
						t.Errorf("%s: %s points to %v, which isn't on the page or in the part", name, key, x["@id"])
					}
					switch str(x["@type"]) {
					case "AggregateRating", "Review", "Product":
						t.Errorf("%s: a %s (no ratings or products in the markup)", name, x["@type"])
					}
				}
			})
		}
	}
	if services == 0 {
		t.Error("no page has a Service node")
	}
}

// ldBlocks parses every JSON-LD block in a file.
func ldBlocks(t *testing.T, name string, b []byte) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range regexp.MustCompile(`(?s)<script type="application/ld\+json"[^>]*>(.*?)</script>`).FindAllSubmatch(b, -1) {
		var v map[string]any
		if err := json.Unmarshal(m[1], &v); err != nil {
			t.Errorf("%s: JSON-LD doesn't parse: %v", name, err)
			continue
		}
		out = append(out, v)
	}
	return out
}

// nodes returns the nodes of a JSON-LD block: its @graph, or the block itself.
func nodes(block map[string]any) []map[string]any {
	g, ok := block["@graph"].([]any)
	if !ok {
		return []map[string]any{block}
	}
	var out []map[string]any
	for _, n := range g {
		if m, ok := n.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// collectIDs adds the @id of every node defined in v (an object with an @id and a @type).
func collectIDs(v any, ids map[string]bool) {
	walk(v, "", func(_ string, x any) {
		if m, ok := x.(map[string]any); ok && m["@type"] != nil && m["@id"] != nil {
			ids[str(m["@id"])] = true
		}
	})
}

// walk calls f on v and on every value inside it, with the key it's under.
func walk(v any, key string, f func(key string, v any)) {
	f(key, v)
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			walk(val, k, f)
		}
	case []any:
		for _, val := range x {
			walk(val, key, f)
		}
	}
}

func str(v any) string { s, _ := v.(string); return s }

// pagesAndParts returns the pages and every part, by their path in site/.
func pagesAndParts(t *testing.T) map[string][]byte {
	t.Helper()
	files := pages(t)
	for _, p := range cleanup.OwnParts {
		files["parts/"+p] = part(t, p)
	}
	return files
}

// shown returns the files that state the business's facts: the pages, the parts, the error pages nginx sends itself,
// and llms.txt.
func shown(t *testing.T) map[string][]byte {
	t.Helper()
	files := pagesAndParts(t)
	errs, err := filepath.Glob(filepath.Join(site, "errors", "*.html"))
	if err != nil || len(errs) == 0 {
		t.Fatalf("no error pages: %v", err)
	}
	for _, p := range errs {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		files["errors/"+filepath.Base(p)] = b
	}
	b, err := os.ReadFile(filepath.Join(site, "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	files["llms.txt"] = b
	return files
}

// The parts are the ones in cleanup.OwnParts, all written by hand, which the clean-up reads for the files they name;
// a part it doesn't know of would go unchecked. The head of the pages the CMS draws loads only stylesheets and
// scripts, the same files at the same addresses as the page files (so a browser has them already), plus the blog's
// own stylesheet, and the text font's file the home page preloads too, so the text is drawn in it from the start and
// nothing moves when it arrives (the cookie banner grew a line); the CMS writes each page's title, description and
// structured data itself.
func TestParts(t *testing.T) {
	known := map[string]bool{}
	for _, p := range cleanup.OwnParts {
		known[p] = true
	}
	entries, err := os.ReadDir(filepath.Join(site, "parts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !known[e.Name()] {
			t.Errorf("parts/%s isn't one of cleanup.OwnParts", e.Name())
		}
	}

	loaded := map[string]bool{}
	for _, b := range pages(t) {
		for _, tok := range htmlscan.Scan(b) {
			if tok.Kind == htmlscan.StartTag {
				if addr := loads(tok); addr != "" {
					loaded[addr] = true
				}
			}
		}
	}
	preloaded := map[string]bool{} // the fonts a page file preloads
	for _, b := range pages(t) {
		for _, tok := range htmlscan.Scan(b) {
			if rel, _ := tok.Attr("rel"); tok.Kind == htmlscan.StartTag && tok.Name == "link" && rel == "preload" {
				if as, _ := tok.Attr("as"); as == "font" {
					href, _ := tok.Attr("href")
					preloaded[href] = true
				}
			}
		}
	}
	for _, name := range []string{"head.html"} {
		b := part(t, name)
		toks := htmlscan.Scan(b)
		for i, tok := range toks {
			switch {
			case tok.Kind == htmlscan.Text && strings.TrimSpace(string(b[tok.Start:tok.End])) == "":
			case tok.Kind == htmlscan.EndTag && tok.Name == "script":
			case tok.Kind == htmlscan.StartTag && tok.Name == "link" && func() bool {
				rel, _ := tok.Attr("rel")
				as, _ := tok.Attr("as")
				href, _ := tok.Attr("href")
				_, cors := tok.Attr("crossorigin")
				return rel == "preload" && as == "font" && cors && preloaded[href]
			}():
			case tok.Kind == htmlscan.StartTag && loads(tok) != "":
				addr := loads(tok)
				if path, _, _ := strings.Cut(addr, "?"); !loaded[addr] && path != "/assets/css/blog.css" && path != "/assets/js/qw-blog.js" {
					t.Errorf("parts/%s loads %s, which no page file loads", name, addr)
				}
				if tok.Name == "script" && (i+1 >= len(toks) || toks[i+1].Kind != htmlscan.EndTag) {
					t.Errorf("parts/%s: the script %s has content", name, addr)
				}
			default:
				t.Errorf("parts/%s should hold only stylesheets, scripts and a font the pages preload, not %q", name, b[tok.Start:min(tok.End, tok.Start+60)])
			}
		}
	}
}

// The availability bar's include is in the header part once, straight after the header's skip link, so every page
// and blog page has it and the skip link stays the header's first link.
func TestAvailabilityBarInclude(t *testing.T) {
	header := part(t, "header.html")
	if n := bytes.Count(header, []byte(cleanup.AvailabilityInclude)); n != 1 {
		t.Fatalf("parts/header.html has the availability bar's include %d times, want once", n)
	}
	skip := []byte(`<a class="qw-skip" href="#qw-main">Skip to main content</a>`)
	i := bytes.Index(header, skip)
	if i < 0 || !bytes.HasPrefix(bytes.TrimLeft(header[i+len(skip):], " \t\r\n"), []byte(cleanup.AvailabilityInclude)) {
		t.Error("the availability bar's include should come straight after the header's skip link")
	}
}

// The cookie banner is the first thing in the header part, so every page and blog page has it, and keyboards and
// screen readers reach it before the skip link. It's hidden until qw-consent.js shows it, carries the switch nginx
// fills in and an ID for each tag, and gives "Accept all" and "Reject all" the same look. The script is loaded with
// the header's, and the footer has Cookie Settings, hidden until the script shows it.
func TestCookieBanner(t *testing.T) {
	header := part(t, "header.html")
	toks := htmlscan.Scan(header)
	var banner htmlscan.Token
	for _, tok := range toks {
		if tok.Kind == htmlscan.StartTag {
			banner = tok
			break
		}
	}
	if id, _ := banner.Attr("id"); banner.Name != "section" || id != "qw-consent" {
		t.Fatalf(`parts/header.html should start with the cookie banner, <section id="qw-consent">, not <%s id=%q>`, banner.Name, id)
	}
	if _, ok := banner.Attr("hidden"); !ok {
		t.Error("the banner should be hidden until the script shows it")
	}
	if v, _ := banner.Attr("data-tags"); v != cleanup.TagsSwitch {
		t.Errorf("the banner's data-tags is %q, want %q", v, cleanup.TagsSwitch)
	}
	if n := bytes.Count(header, []byte(cleanup.TagsSwitch)); n != 1 {
		t.Errorf("parts/header.html has the switch %d times, want once", n)
	}
	for attr, valid := range map[string]*regexp.Regexp{
		"data-ga4":    regexp.MustCompile(`^G-[A-Z0-9]{6,12}$`), // a Google Analytics 4 measurement ID
		"data-clicky": regexp.MustCompile(`^[0-9]{6,12}$`),      // a Clicky site ID
		"data-pixel":  regexp.MustCompile(`^[0-9]{15,16}$`),     // a Facebook Pixel ID
	} {
		if v, _ := banner.Attr(attr); !valid.MatchString(v) {
			t.Errorf("the banner's %s is %q, which isn't that tag's ID", attr, v)
		}
	}
	buttons := map[string]string{} // data-qw-consent: class
	for _, tok := range toks {
		if action, ok := tok.Attr("data-qw-consent"); ok && tok.Kind == htmlscan.StartTag && tok.Name == "button" {
			buttons[action], _ = tok.Attr("class")
		}
	}
	for _, action := range []string{"all", "none", "choose", "save"} {
		if _, ok := buttons[action]; !ok {
			t.Errorf("the banner has no button for %q", action)
		}
	}
	if buttons["all"] != buttons["none"] {
		t.Errorf("Accept all (%q) and Reject all (%q) should look the same", buttons["all"], buttons["none"])
	}
	scripts := 0
	for _, tok := range toks {
		if tok.Kind == htmlscan.StartTag && tok.Name == "script" && strings.HasPrefix(loads(tok), "/assets/js/qw-consent.js?") {
			scripts++
		}
	}
	if scripts != 1 {
		t.Errorf("parts/header.html loads qw-consent.js %d times, want once", scripts)
	}
	settings := 0
	for _, tok := range htmlscan.Scan(part(t, "footer.html")) {
		if _, hidden := tok.Attr("hidden"); tok.Kind == htmlscan.StartTag && tok.HasClass("qw-footer-cookies") && hidden {
			settings++
		}
	}
	if settings != 1 {
		t.Error("the footer should have Cookie Settings (.qw-footer-cookies) once, hidden until the script shows it")
	}
}

// The quote form says and checks the limits the CMS and nginx hold it to (the CMS's web/forms.go: maxFileBytes,
// maxFiles and maxUploadBytes; nginx/site.conf: client_max_body_size for /api/), so a form over them is held back in
// the browser instead of failing once sent, and nginx answers one that gets past with the site's own page.
func TestQuoteFormLimits(t *testing.T) {
	const fileBytes, maxFiles, formBytes = "26214400", "10", "31457280" // 25 MiB, 10 files, 30 MiB
	b := pages(t)["quote-price/index.html"]
	inForm, forms, inputs := false, 0, 0
	for _, tok := range htmlscan.Scan(b) {
		switch {
		case tok.Kind == htmlscan.StartTag && tok.Name == "form":
			action, _ := tok.Attr("action")
			if inForm = action == "/api/forms/quote"; inForm {
				forms++
				if v, _ := tok.Attr("data-max-files"); v != maxFiles {
					t.Errorf("the quote form's data-max-files is %q, want %s (the CMS's maxFiles)", v, maxFiles)
				}
				if v, _ := tok.Attr("data-max-total"); v != formBytes {
					t.Errorf("the quote form's data-max-total is %q, want %s (30 MiB, the CMS's and nginx's)", v, formBytes)
				}
			}
		case tok.Kind == htmlscan.EndTag && tok.Name == "form":
			inForm = false
		case inForm && tok.Kind == htmlscan.StartTag && tok.Name == "input":
			if typ, _ := tok.Attr("type"); typ == "file" {
				inputs++
				if v, _ := tok.Attr("data-max-bytes"); v != fileBytes {
					id, _ := tok.Attr("id")
					t.Errorf("the quote form's %s has data-max-bytes %q, want %s (25 MiB, the CMS's maxFileBytes)", id, v, fileBytes)
				}
			}
		}
	}
	if forms != 1 || inputs != 2 {
		t.Fatalf("quote-price/index.html: %d quote forms and %d file inputs, want 1 and 2", forms, inputs)
	}
	text := pageText(b)
	if !strings.Contains(text, "25 MB per video and 30 MB in all") || strings.Contains(text, "100 MB") {
		t.Error("the quote page's video hint should say 25 MB per video and 30 MB in all")
	}
	conf, err := os.ReadFile(filepath.Join("..", "..", "nginx", "site.conf"))
	if err != nil {
		t.Fatal(err)
	}
	api := regexp.MustCompile(`(?s)location /api/ \{(.*?)\n    \}`).FindSubmatch(conf)
	if api == nil || !bytes.Contains(api[1], []byte("client_max_body_size 30m;")) || !bytes.Contains(api[1], []byte("error_page 413 /errors/too-big.html;")) {
		t.Error("nginx/site.conf: location /api/ should take 30m and answer 413 with /errors/too-big.html")
	}
}

// The consent script is the one place the tracking tags' addresses are written: no page or part names them (the
// tracking check in TestNothingNeedsWordPress), and the script loads nothing else from other sites.
func TestConsentScriptLoadsOnlyTheTags(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(site, "assets", "js", "qw-consent.js"))
	if err != nil {
		t.Fatal(err)
	}
	got := regexp.MustCompile("(?:https?:)?//[a-z0-9.-]+\\.[a-z]{2,}[^\"'`\\s)]*").FindAllString(string(b), -1)
	slices.Sort(got)
	want := []string{"https://connect.facebook.net/en_US/fbevents.js", "https://static.getclicky.com/js", "https://www.googletagmanager.com/gtag/js?id="}
	if !slices.Equal(got, want) {
		t.Errorf("qw-consent.js names %q on other sites, want only the tags' %q", got, want)
	}
}

// loads returns the address a stylesheet link or script tag loads, or "".
func loads(tok htmlscan.Token) string {
	var addr string
	switch tok.Name {
	case "link":
		if rel, _ := tok.Attr("rel"); strings.EqualFold(rel, "stylesheet") {
			addr, _ = tok.Attr("href")
		}
	case "script":
		addr, _ = tok.Attr("src")
	}
	return html.UnescapeString(addr)
}

// Files that a stylesheet names and the live site doesn't have either.
var missingOnLive = map[string]string{}

// The covers' copies for the blog's cards come in pairs, both WebP files, next to a file the blog posts use, and each
// is smaller than its cover (a cover that's smaller than its copies would be has none); a copy of anything else is one
// no page or post uses.
func TestCoverCopies(t *testing.T) {
	blog := map[string]bool{}
	for _, f := range cleanup.BlogFiles {
		blog[f] = true
	}
	pairs := 0
	err := filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".w640.webp") && !strings.HasSuffix(p, ".w1080.webp") {
			return err
		}
		rel, _ := filepath.Rel(site, p)
		rel = "/" + filepath.ToSlash(rel)
		cover := strings.TrimSuffix(strings.TrimSuffix(rel, ".w640.webp"), ".w1080.webp")
		if !blog[cover] {
			return nil // TestFilesAreThereAndUsed reports it as unused
		}
		for _, c := range cleanup.CoverCopies(cover) {
			if _, err := os.Stat(filepath.Join(site, filepath.FromSlash(c))); err != nil {
				t.Errorf("%s has no %s: a cover's copies come in pairs", rel, c)
			}
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
			t.Errorf("%s isn't a WebP file", rel)
		}
		if st, err := os.Stat(filepath.Join(site, filepath.FromSlash(cover))); err == nil && int64(len(b)) >= st.Size() {
			t.Errorf("%s is no smaller than its cover", rel)
		}
		if strings.HasSuffix(rel, ".w640.webp") {
			pairs++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if pairs == 0 {
		t.Error("no cover has its copies")
	}
}

// Every file a page or part names is in site/, and so is every file those files make a browser ask for (a
// stylesheet's fonts and images, the scripts Elementor loads by name), and every file the blog posts use, which the
// CMS draws. And every file in site/ is used that way, or is asked for by browsers (/favicon.ico), search engines
// (the sitemaps), AI tools (/llms.txt) or nginx (errors/), so nothing is kept that no page or post needs.
func TestFilesAreThereAndUsed(t *testing.T) {
	type named struct{ path, by string }
	var todo []named
	for name, b := range pagesAndParts(t) {
		for _, ref := range cleanup.Refs(b) {
			todo = append(todo, named{ref, name})
		}
	}
	for _, f := range cleanup.BlogFiles {
		todo = append(todo, named{f, "the blog posts (internal/cleanup/blog-files.txt)"})
		// A cover's copies for the blog's cards, when it has them (TestCoverCopies checks they come in pairs).
		for _, c := range cleanup.CoverCopies(f) {
			if _, err := os.Stat(filepath.Join(site, filepath.FromSlash(c))); err == nil {
				todo = append(todo, named{c, "the blog's cards (a copy of " + f + ")"})
			}
		}
	}
	todo = append(todo, named{"/favicon.ico", "browsers"},
		named{"/sitemap.xml", "search engines"}, named{"/sitemap-pages.xml", "/sitemap.xml"},
		named{"/llms.txt", "AI tools"})
	used := map[string]bool{}
	missing := map[string][]string{}
	for len(todo) > 0 {
		n := todo[0]
		todo = todo[1:]
		if used[n.path] {
			continue
		}
		f := filepath.Join(site, filepath.FromSlash(n.path))
		st, err := os.Stat(f)
		if err != nil || !st.Mode().IsRegular() {
			if _, ok := missingOnLive[n.path]; !ok {
				missing[n.path] = append(missing[n.path], n.by)
			}
			continue
		}
		used[n.path] = true
		if strings.HasSuffix(n.path, ".css") || strings.HasSuffix(n.path, ".js") {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, u := range cleanup.Uses(n.path, b) {
				todo = append(todo, named{u, n.path})
			}
		}
	}
	for p, by := range missing {
		t.Errorf("%s is named in %s but isn't in site/", p, strings.Join(by, ", "))
	}

	isPage := pages(t)
	unused := 0
	err := filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(site, p)
		rel = filepath.ToSlash(rel)
		if isPage[rel] != nil || strings.HasPrefix(rel, "parts/") || strings.HasPrefix(rel, "errors/") || used["/"+rel] {
			return nil
		}
		if unused++; unused <= 20 {
			t.Errorf("/%s: no page or blog post uses it", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if unused > 20 {
		t.Errorf("… and %d more files no page or blog post uses", unused-20)
	}
}

// Other sites the pages still load from, each for a reason. Everything else a page loads comes from the site.
var outsideAllowed = []struct{ tag, prefix string }{
	{"iframe", "https://www.youtube.com/embed/"},  // videos, played by YouTube
	{"iframe", "//www.youtube.com/embed/"},        //
	{"iframe", "https://www.google.com/maps/"},    // the map on the contact page
	{"img", "https://lh3.googleusercontent.com/"}, // reviewers' photos in the reviews widget, as Google shows them
}

// Attributes through which a tag makes the browser load something.
var loadAttrs = map[string][]string{
	"script": {"src"}, "img": {"src", "srcset", "data-src", "data-srcset", "data-lazy-src"},
	"source": {"src", "srcset"}, "iframe": {"src", "data-src"}, "video": {"src", "poster"}, "audio": {"src"},
	"embed": {"src"}, "object": {"data"}, "input": {"src"},
}

// Link types that load something or connect to its site.
var loadRels = map[string]bool{
	"stylesheet": true, "preload": true, "modulepreload": true, "prefetch": true, "preconnect": true,
	"dns-prefetch": true, "icon": true, "apple-touch-icon": true, "manifest": true,
}

var (
	cssLoad = regexp.MustCompile(`(?:url\(\s*['"]?|@import\s+['"])([^'")\s]+)`)
	ownSite = regexp.MustCompile(`(?i)^(?:https?:)?//(?:www\.)?quickwasters\.co\.uk(?:/|$)`)
	outside = regexp.MustCompile(`(?i)^(?:https?:)?//`)
)

// outsideLoad reports whether an address points to another site and isn't allowed for the tag.
func outsideLoad(tag, addr string) bool {
	addr = strings.TrimSpace(addr)
	if !outside.MatchString(addr) || ownSite.MatchString(addr) {
		return false
	}
	for _, a := range outsideAllowed {
		if a.tag == tag && strings.HasPrefix(addr, a.prefix) {
			return false
		}
	}
	return true
}

// Pages, parts and stylesheets load fonts, styles, scripts and images from the site itself, apart from the
// embeds allowed above. (What scripts fetch as they run isn't checked here.)
func TestNothingLoadsFromOtherSites(t *testing.T) {
	report := func(where, tag, addr string) { t.Errorf("%s: <%s> loads %s", where, tag, addr) }
	for name, b := range pagesAndParts(t) {
		toks := htmlscan.Scan(b)
		prev := ""
		for _, tok := range toks {
			switch tok.Kind {
			case htmlscan.StartTag:
				prev = tok.Name
				var attrs []string
				if tok.Name == "link" {
					rel, _ := tok.Attr("rel")
					for _, r := range strings.Fields(strings.ToLower(rel)) {
						if loadRels[r] {
							attrs = []string{"href"}
						}
					}
				} else {
					attrs = loadAttrs[tok.Name]
				}
				for _, a := range tok.Attrs {
					for _, want := range attrs {
						if a.Name != want {
							continue
						}
						addrs := []string{a.Value}
						if strings.HasSuffix(a.Name, "srcset") { // "address width, address width"
							addrs = strings.Split(a.Value, ",")
						}
						for _, addr := range addrs {
							if f := strings.Fields(addr); len(f) > 0 && outsideLoad(tok.Name, html.UnescapeString(f[0])) {
								report(name, tok.Name, f[0])
							}
						}
					}
					if a.Name == "style" {
						for _, m := range cssLoad.FindAllStringSubmatch(a.Value, -1) {
							if outsideLoad("style", html.UnescapeString(m[1])) {
								report(name, tok.Name+` style="…"`, m[1])
							}
						}
					}
				}
			case htmlscan.EndTag:
				prev = ""
			case htmlscan.Text:
				if prev == "style" {
					for _, m := range cssLoad.FindAllSubmatch(b[tok.Start:tok.End], -1) {
						if outsideLoad("style", string(m[1])) {
							report(name, "style", string(m[1]))
						}
					}
				}
			}
		}
	}
	err := filepath.WalkDir(site, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".css") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(site, p)
		for _, m := range cssLoad.FindAllSubmatch(b, -1) {
			if outsideLoad("css", string(m[1])) {
				report(filepath.ToSlash(rel), "css", string(m[1]))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
