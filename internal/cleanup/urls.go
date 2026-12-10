package cleanup

import (
	"net/url"
	"regexp"
	"strings"

	"quickwasters-website/internal/htmlscan"
)

// Attributes that hold one address.
var urlAttrs = map[string]bool{
	"href": true, "src": true, "action": true, "poster": true, "data-src": true, "data-lazy-src": true,
	"data-bg": true, "data-background": true, "data-href": true,
}

// Attributes that hold a list of "address width" pairs.
var srcsetAttrs = map[string]bool{"srcset": true, "data-srcset": true, "imagesrcset": true}

var (
	// A file on the live site, written plainly or with JSON's escaped slashes: kept as a root-relative path.
	liveFile = regexp.MustCompile(`https?:(?:\\?/){2}(?:www\.)?quickwasters\.co\.uk((?:\\?/)(?:wordpress(?:\\?/))?wp-(?:content|includes)(?:\\?/))`)
	// WordPress's back-end and API addresses inside script settings: emptied (nothing answers there any more).
	liveBackend = regexp.MustCompile(`(["'])https?:(?:\\?/){2}(?:www\.)?quickwasters\.co\.uk(?:\\?/)(?:wp-admin(?:\\?/)admin-ajax\.php|wp-json[^"']*)(["'])`)
	// WordPress security tokens in script settings: emptied (they only worked with WordPress, and expire anyway).
	nonceValue = regexp.MustCompile(`("[^"]*nonce[^"]*"\s*:\s*)"[^"]*"`)
	nonceList  = regexp.MustCompile(`("nonces"\s*:\s*)\{[^{}]*\}`)
	cssURL     = regexp.MustCompile(`url\(\s*(['"]?)([^'")]+)(['"]?)\s*\)`)
	// Essential Addons writes the page's own address into its script settings: the export made it a relative file
	// name ("../house-clearance/index.html"), the live pages have the full address. Both become the page's path.
	permalink = regexp.MustCompile(`("page_permalink"\s*:\s*")[^"]*(")`)
)

// rewriteURLs makes the page's own addresses root-relative ("/wp-content/…", "/house-clearance/"), so they work at
// any depth and on staging. The canonical, og:url and the schema keep the live address; og:image becomes absolute.
func rewriteURLs(src []byte, base *url.URL, log *Log) []byte {
	toks := htmlscan.Scan(src)
	var edits []htmlscan.Edit
	set := func(a htmlscan.Attr, v string) {
		if v != a.Value {
			edits = append(edits, htmlscan.Edit{Start: a.ValStart, End: a.ValEnd, New: v})
			log.Add("addresses: made root-relative", 1)
		}
	}
	prev, prevType := "", ""
	for _, t := range toks {
		switch t.Kind {
		case htmlscan.StartTag:
			prev, prevType = t.Name, ""
			if v, ok := t.Attr("type"); ok {
				prevType = strings.ToLower(v)
			}
			rel, _ := t.Attr("rel")
			prop, _ := t.Attr("property")
			name, _ := t.Attr("name")
			if (t.Name == "link" && strings.EqualFold(rel, "canonical")) || (t.Name == "meta" && prop == "og:url") {
				continue // must stay the live address
			}
			for _, a := range t.Attrs {
				if a.ValStart < 0 {
					continue
				}
				switch {
				case urlAttrs[a.Name]:
					if strings.HasPrefix(a.Value, "htts://") {
						log.Note("fixed a link typed htts:// : %s", a.Value)
					}
					v, _ := localURL(base, a.Value)
					set(a, v)
				case srcsetAttrs[a.Name]:
					set(a, rewriteSrcset(base, a.Value))
				case a.Name == "content" && t.Name == "meta" && (prop == "og:image" || prop == "og:image:secure_url" || name == "twitter:image"):
					if v, ok := localURL(base, a.Value); ok || strings.HasPrefix(v, "/") {
						set(a, LiveSite+v)
					}
				case a.Name == "style":
					set(a, rewriteCSS(base, a.Value))
				default:
					set(a, liveFile.ReplaceAllString(a.Value, "$1"))
				}
			}
		case htmlscan.EndTag:
			prev, prevType = "", ""
		case htmlscan.Text:
			text := string(src[t.Start:t.End])
			v := text
			switch {
			case prev == "style":
				v = rewriteCSS(base, text)
			case prev == "script" && prevType != "application/ld+json":
				v = liveBackend.ReplaceAllString(text, "$1$2")
				if v != text {
					log.Add("addresses: WordPress back-end address emptied in script settings", 1)
				}
				w := nonceList.ReplaceAllString(nonceValue.ReplaceAllString(v, `$1""`), "$1{}")
				if w != v {
					log.Add("removed: WordPress security token in script settings", 1)
				}
				own := `${1}` + pageAddress(base.EscapedPath()) + `${2}`
				if x := permalink.ReplaceAllString(w, own); x != w {
					w = x
					log.Add("addresses: page's own address in script settings made root-relative", 1)
				}
				v = liveFile.ReplaceAllString(w, "$1")
			}
			if v != text {
				edits = append(edits, htmlscan.Edit{Start: t.Start, End: t.End, New: v})
			}
		}
	}
	return htmlscan.Apply(src, edits)
}

// localURL returns the root-relative form of a link to the site itself, and whether it changed. Links elsewhere,
// fragments, mailto: and tel: are returned as they are. Only the part before "?" or "#" is changed.
func localURL(base *url.URL, raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if rest, ok := strings.CutPrefix(s, "htts://"); ok { // a typo on /about-us/, broken on the live site too
		s = "https://" + rest
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "www.quickwasters.co.uk") || strings.HasPrefix(lower, "quickwasters.co.uk") {
		// The site's name with no https:// (the privacy policy links it so): a relative link to a page that
		// doesn't exist, "/privacy-policy/www.quickwasters.co.uk".
		s, lower = "https://"+s, "https://"+lower
	}
	if s == "" || strings.HasPrefix(s, "#") {
		return raw, false
	}
	for _, p := range []string{"mailto:", "tel:", "javascript:", "data:", "sms:", "whatsapp:"} {
		if strings.HasPrefix(lower, p) {
			return raw, false
		}
	}
	head, rest := s, ""
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		head, rest = s[:i], s[i:]
	}
	u, err := url.Parse(head)
	if err != nil {
		return raw, false
	}
	if u.Scheme != "" || u.Host != "" {
		h := strings.ToLower(u.Hostname())
		if h != "www.quickwasters.co.uk" && h != "quickwasters.co.uk" {
			return raw, false
		}
		if u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https" {
			return raw, false
		}
	} else {
		u = base.ResolveReference(u)
	}
	p := u.EscapedPath()
	if p == "" {
		p = "/"
	}
	if rest == "?" || strings.HasPrefix(rest, "?#") {
		rest = rest[1:] // "quote-price.php?#jump-here": an empty query
	}
	out := pageAddress(p) + rest
	return out, out != raw
}

// Old addresses that redirect: links to them go straight to where they lead.
var movedPages = map[string]string{
	"/same-day-rubbish-removal/":    "/", // the menu's "Home"
	"/commercial-waste-clearance/":  "/commercial-waste-collection/",
	"/office-waste-clearance/":      "/office-clearance/",
	"/home/":                        "/",
	"/quote-price.html":             "/quote-price/",
	"/quote-price.php":              "/quote-price/",
	"/same-day-rubbish-removal.php": "/",
}

// pageAddress turns the export's file names into the site's addresses: "/house-clearance/index.html" becomes
// "/house-clearance/", and old addresses become the ones they redirect to.
func pageAddress(p string) string {
	switch {
	case strings.HasSuffix(p, "/Licensed_Waste_Disposal_Company.php"):
		// The footer's licence link is relative, so each page pointed somewhere else, and all of them answer 404 on
		// the live site (checked 2026-12-09). The page it named is from the site before WordPress; its address
		// redirects to the home page, so the link goes there until there's a page about the licence.
		return "/"
	case strings.HasSuffix(p, "/view-clients.php"):
		// Relative too, on four area pages ("view all clients page"): the clients page is /view-clients/.
		return "/view-clients/"
	case strings.HasSuffix(p, "/index.html"):
		p = strings.TrimSuffix(p, "index.html")
	}
	if to, ok := movedPages[p]; ok {
		return to
	}
	return p
}

func rewriteSrcset(base *url.URL, v string) string {
	parts := strings.Split(v, ",")
	for i, part := range parts {
		f := strings.Fields(part)
		if len(f) == 0 {
			continue
		}
		u, _ := localURL(base, f[0])
		lead := part[:len(part)-len(strings.TrimLeft(part, " \t\n"))]
		parts[i] = lead + strings.Join(append([]string{u}, f[1:]...), " ")
	}
	return strings.Join(parts, ",")
}

func rewriteCSS(base *url.URL, css string) string {
	css = cssURL.ReplaceAllStringFunc(css, func(m string) string {
		g := cssURL.FindStringSubmatch(m)
		u, changed := localURL(base, g[2])
		if !changed {
			return m
		}
		return "url(" + g[1] + u + g[3] + ")"
	})
	return liveFile.ReplaceAllString(css, "$1")
}
