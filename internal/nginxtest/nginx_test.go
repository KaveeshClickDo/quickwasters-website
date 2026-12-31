//go:build nginx

// Package nginxtest runs nginx/site.conf in Docker, in front of a stand-in for the CMS (testdata/cms-stand-in.conf),
// and checks what visitors get and what the CMS is sent: the shared parts on the website's pages and on the CMS's
// pages, redirects, compression, the headers the CMS needs, body size limits, and the page shown when the CMS doesn't
// answer. It uses the nginx image named in compose.yaml, so it checks the same nginx as development.
//
//	go test -tags=nginx ./internal/nginxtest/    (needs Docker)
package nginxtest

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quickwasters-website/internal/cleanup"
)

// root is the repo's folder, seen from this package.
const root = "../.."

func TestSiteConf(t *testing.T) {
	s := start(t)
	// In development nothing sets $qw_tags, so the cookie banner's switch says off and the tracking tags stay off.
	header := strings.Replace(read(t, "site/parts/header.html"), cleanup.TagsSwitch, "off", 1)
	// The stand-in has an availability bar up, which nginx writes in the place of its include.
	const bar = `<div class="qw-availability"><p class="qw-availability-text">Next slot: today 2pm to 4pm</p></div>`
	bare := strings.Replace(header, cleanup.AvailabilityInclude, "", 1) // the header with no bar
	header = strings.Replace(header, cleanup.AvailabilityInclude, bar, 1)
	footer := read(t, "site/parts/footer.html")

	// whole checks that nginx filled in the shared parts.
	whole := func(t *testing.T, path string, r response) {
		t.Helper()
		if !strings.Contains(r.body, header) || !strings.Contains(r.body, footer) {
			t.Errorf("%s: the header or the footer is missing (or the cookie banner's switch doesn't say off)", path)
		}
		if strings.Contains(r.body, "<!--#") {
			t.Errorf("%s: an include line is left in the page", path)
		}
	}
	fromCMS := func(r response) bool { return r.header.Get("X-Stand-In") == "cms" }

	t.Run("a page file has its parts", func(t *testing.T) {
		for _, path := range []string{"/", "/house-clearance/"} {
			r := s.get(t, path, nil)
			if r.status != http.StatusOK || fromCMS(r) {
				t.Errorf("%s = %d (from the CMS: %v), want 200 from the page file", path, r.status, fromCMS(r))
				continue
			}
			whole(t, path, r)
			if schema := read(t, "site/parts/schema.html"); !strings.Contains(r.body, schema) {
				t.Errorf("%s: the schema part is missing", path)
			}
		}
	})

	t.Run("the availability bar, from the CMS or nothing", func(t *testing.T) {
		for _, path := range []string{"/", "/house-clearance/", "/blog/"} {
			if r := s.get(t, path, nil); r.status != http.StatusOK || strings.Count(r.body, bar) != 1 {
				t.Errorf("%s = %d: the bar isn't there once", path, r.status)
			}
			// No bar, the CMS failing, a CMS that doesn't know the address yet, or none answering: the page as it was.
			for _, how := range []string{"none", "fail", "unknown", "down"} {
				r := s.get(t, path, http.Header{"X-Bar": {how}})
				if r.status != http.StatusOK || !strings.Contains(r.body, bare) || strings.Contains(r.body, "qw-availability") ||
					strings.Contains(r.body, "Page not found") || strings.Contains(r.body, "Internal Server Error") || strings.Contains(r.body, "<!--#") {
					t.Errorf("%s with %s = %d: want the page with nothing in the bar's place", path, how, r.status)
				}
			}
		}
	})

	t.Run("a form gets the CMS's time stamp", func(t *testing.T) {
		r := s.get(t, "/contact-us/", nil)
		if r.status != http.StatusOK || !strings.Contains(r.body, `<input type="hidden" name="t" value='1765700000.stamp-from-the-cms'>`) {
			t.Fatalf("/contact-us/ = %d: no stamp from the CMS in its form", r.status)
		}
		whole(t, "/contact-us/", r)
	})

	t.Run("the CMS's pages get the parts too", func(t *testing.T) {
		for path, want := range map[string]int{
			"/blog/":         http.StatusOK,
			"/no-such-page/": http.StatusNotFound, // the CMS's 404 page
		} {
			r := s.get(t, path, nil)
			if r.status != want || !fromCMS(r) {
				t.Errorf("%s = %d (from the CMS: %v), want %d from the CMS", path, r.status, fromCMS(r), want)
				continue
			}
			whole(t, path, r)
		}
	})

	t.Run("a missing file goes to the CMS", func(t *testing.T) {
		// The CMS can then redirect an old address (/sitemap_index.xml), or answer 404.
		for _, path := range []string{"/sitemap_index.xml", "/images/gone.png"} {
			if r := s.get(t, path, nil); r.status != http.StatusNotFound || !fromCMS(r) {
				t.Errorf("%s = %d (from the CMS: %v), want the CMS's 404", path, r.status, fromCMS(r))
			}
		}
	})

	t.Run("robots.txt, from the CMS or a saved copy", func(t *testing.T) {
		if r := s.get(t, "/robots.txt", nil); r.status != http.StatusOK || !fromCMS(r) || r.body != "from the CMS" {
			t.Errorf("= %d (from the CMS: %v) %q, want the CMS's", r.status, fromCMS(r), r.body)
		}
		saved := read(t, "site/errors/robots.txt")
		for _, path := range []string{"/robots.txt?fail=1", "/robots.txt?down=1"} {
			if r := s.get(t, path, nil); r.status != http.StatusOK || r.body != saved {
				t.Errorf("%s: %d %q, want 200 with the saved copy", path, r.status, r.body)
			}
		}
		if r := s.get(t, "/errors/robots.txt", nil); r.status != http.StatusNotFound {
			t.Errorf("/errors/robots.txt = %d, want 404 (only nginx uses it)", r.status)
		}
	})

	t.Run("llms.txt is the site's file, as UTF-8 text", func(t *testing.T) {
		r := s.get(t, "/llms.txt", nil)
		if r.status != http.StatusOK || fromCMS(r) || r.body != read(t, "site/llms.txt") {
			t.Fatalf("= %d (from the CMS: %v), want 200 with site/llms.txt", r.status, fromCMS(r))
		}
		if ct := r.header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Errorf("Content-Type %q, want text/plain; charset=utf-8", ct)
		}
	})

	t.Run("WordPress's folders hold only the site's files", func(t *testing.T) {
		for path, want := range map[string]int{
			"/wp-content/uploads/2014/03/Waste-Removal-Watford-300x227.jpg": http.StatusOK,
			"/wp-includes/js/jquery/jquery.min.js":                          http.StatusOK,
			"/wp-content/uploads/2019/05/gone.jpg":                          http.StatusNotFound,
			"/wp-content/plugins/revslider/readme.txt":                      http.StatusNotFound,
			"/wp-content/debug.log":                                         http.StatusNotFound,
			"/wp-includes/wlwmanifest.xml":                                  http.StatusNotFound,
		} {
			if r := s.get(t, path, nil); r.status != want || fromCMS(r) {
				t.Errorf("%s = %d (from the CMS: %v), want %d from nginx", path, r.status, fromCMS(r), want)
			}
		}
	})

	t.Run("WordPress's sign-in and programming addresses are 404s", func(t *testing.T) {
		for _, path := range []string{"/wp-admin", "/wp-admin/", "/wp-admin/admin-ajax.php", "/wp-admin/css/x.css",
			"/wp-login.php", "/wp-login.php?action=register", "/xmlrpc.php", "/wp-json", "/wp-json/wp/v2/users"} {
			if r := s.get(t, path, nil); r.status != http.StatusNotFound || fromCMS(r) {
				t.Errorf("%s = %d (from the CMS: %v), want 404 from nginx", path, r.status, fromCMS(r))
			}
		}
	})

	t.Run("addresses by WordPress ID go to the CMS", func(t *testing.T) {
		for _, path := range []string{"/?p=12", "/?page_id=7", "/?cat=3", "/?attachment_id=5", "/?utm_source=x&p=12"} {
			r := s.get(t, path, nil)
			if r.status != http.StatusOK || !fromCMS(r) || r.body != "uri="+path {
				t.Errorf("%s = %d (from the CMS: %v) %q, want the CMS sent the address as it is", path, r.status, fromCMS(r), r.body)
			}
		}
		// Any other query gets the home page: a search, tracking, an empty ID.
		for _, path := range []string{"/?s=sofa", "/?utm_source=newsletter", "/?p="} {
			r := s.get(t, path, nil)
			if r.status != http.StatusOK || fromCMS(r) {
				t.Errorf("%s = %d (from the CMS: %v), want the home page", path, r.status, fromCMS(r))
				continue
			}
			whole(t, path, r)
		}
	})

	t.Run("redirects", func(t *testing.T) {
		for path, want := range map[string]string{
			"/house-clearance":            "/house-clearance/", // every address ends with "/"
			"/index.html":                 "/",
			"/house-clearance/index.html": "/house-clearance/",
			"/old-address/":               "/new-address/", // the CMS's own redirect, passed on as it is
		} {
			r := s.get(t, path, nil)
			if got := r.header.Get("Location"); r.status != http.StatusMovedPermanently || got != want {
				t.Errorf("%s = %d → %q, want 301 → %q", path, r.status, got, want)
			}
		}
	})

	t.Run("parts, nginx's own pages and dot files can't be opened", func(t *testing.T) {
		for path, want := range map[string]int{
			"/parts/header.html":         http.StatusNotFound,
			"/parts/schema.html":         http.StatusNotFound,
			"/parts/availability.html":   http.StatusNotFound, // the CMS's, through nginx only
			"/errors/unavailable.html":   http.StatusNotFound,
			"/.git/config":               http.StatusForbidden,
			"/.env":                      http.StatusForbidden,
			"/.svn/x.js":                 http.StatusForbidden, // before the rule for files
			"/wp-content/themes/.htpass": http.StatusForbidden,
		} {
			if r := s.get(t, path, nil); r.status != want {
				t.Errorf("%s = %d, want %d", path, r.status, want)
			}
		}
	})

	t.Run("nginx compresses the CMS's pages", func(t *testing.T) {
		r := s.get(t, "/blog/", http.Header{"Accept-Encoding": {"gzip"}})
		if !r.gzip {
			t.Error("/blog/ was not compressed")
		}
		whole(t, "/blog/", r)
	})

	t.Run("one copy of each security header", func(t *testing.T) {
		for _, path := range []string{"/", "/blog/", "/no-such-page/"} {
			r := s.get(t, path, nil)
			for _, name := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy"} {
				if n := len(r.header.Values(name)); n != 1 {
					t.Errorf("%s: %d copies of %s", path, n, name)
				}
			}
		}
	})

	t.Run("what the CMS is sent", func(t *testing.T) {
		r := s.get(t, "/echo/?a=1&b=2", http.Header{"X-Forwarded-For": {"203.0.113.7"}, "Accept-Encoding": {"gzip"}})
		got := map[string]string{}
		for _, kv := range strings.Split(r.body, "|") {
			k, v, _ := strings.Cut(kv, "=")
			got[k] = v
		}
		if got["uri"] != "/echo/?a=1&b=2" {
			t.Errorf("address %q, want it as asked", got["uri"])
		}
		// With the port: the CMS checks that a form comes from this site by comparing Host with the browser's Origin.
		if want := strings.TrimPrefix(s.base, "http://"); got["host"] != want {
			t.Errorf("Host %q, want %q", got["host"], want)
		}
		// nginx adds the address it saw. The CMS believes only that right-most one, so a made-up address in front
		// can't change who a visitor is (for the form and sign-in limits).
		if net.ParseIP(got["xri"]) == nil || got["xff"] != "203.0.113.7, "+got["xri"] {
			t.Errorf("X-Forwarded-For %q and X-Real-IP %q, want the visitor's address added at the end", got["xff"], got["xri"])
		}
		if got["proto"] != "http" {
			t.Errorf("X-Forwarded-Proto %q, want http", got["proto"])
		}
		// SSI can only read an uncompressed page, so the CMS must not compress.
		if got["ae"] != "" {
			t.Errorf("Accept-Encoding %q reached the CMS", got["ae"])
		}
	})

	t.Run("an emailed link's token stays out of the access log", func(t *testing.T) {
		for _, path := range []string{"/admin/invite/INVITETOKEN234567ABCDEFGHIJ", "/admin/reset/RESETTOKEN234567ABCDEFGHIJ"} {
			if r := s.get(t, path, nil); !fromCMS(r) {
				t.Errorf("%s didn't reach the CMS: %d", path, r.status)
			}
		}
		s.get(t, "/admin/login", nil) // logged, as any other address is
		var logs string
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(200 * time.Millisecond) {
			out, _ := exec.Command("docker", "logs", s.id).CombinedOutput()
			if logs = string(out); strings.Contains(logs, "/admin/login") || time.Now().After(deadline) {
				break
			}
		}
		if !strings.Contains(logs, "GET /admin/login") {
			t.Fatalf("the access log has nothing to check: %s", logs)
		}
		if strings.Contains(logs, "TOKEN234567") {
			t.Errorf("a link's token is in the access log:\n%s", logs)
		}
	})

	t.Run("the dashboard's address reaches the CMS as it is", func(t *testing.T) {
		r := s.get(t, "/admin", nil)
		if got := r.header.Get("Location"); !fromCMS(r) || r.status != http.StatusSeeOther || got != "/admin/login?next=%2Fadmin" {
			t.Errorf("/admin = %d to %q (from the CMS: %v), want the CMS's 303 to its sign-in page", r.status, got, fromCMS(r))
		}
	})

	t.Run("forms and the admin may send photos, pages may not", func(t *testing.T) {
		big := bytes.Repeat([]byte("x"), 2<<20)
		if r := s.do(t, http.MethodPost, "/api/forms/quote", big, nil); r.status != http.StatusOK || r.body != fmt.Sprintf("length=%d", len(big)) {
			t.Errorf("2 MiB to a form = %d %q, want it to reach the CMS whole", r.status, r.body)
		}
		// A cover image may be up to 10 MB. Over that, the CMS answers itself, with its own message.
		cover := bytes.Repeat([]byte("x"), 12<<20)
		if r := s.do(t, http.MethodPost, "/admin/blogs/1/image", cover, nil); r.status != http.StatusOK || r.body != fmt.Sprintf("length=%d", len(cover)) {
			t.Errorf("12 MiB to the admin = %d %q, want it to reach the CMS whole", r.status, r.body)
		}
		if r := s.do(t, http.MethodPost, "/admin/blogs/1/image", bytes.Repeat([]byte("x"), 21<<20), nil); r.status != http.StatusRequestEntityTooLarge {
			t.Errorf("21 MiB to the admin = %d, want 413", r.status)
		}
		if r := s.do(t, http.MethodPost, "/some-page/", big, nil); r.status != http.StatusRequestEntityTooLarge {
			t.Errorf("2 MiB to a page = %d, want 413", r.status)
		}
		// Over 30 MiB a form doesn't reach the CMS: nginx answers with the site's page, not its own.
		tooBig := read(t, "site/errors/too-big.html")
		if r := s.do(t, http.MethodPost, "/api/forms/quote", bytes.Repeat([]byte("x"), 31<<20), nil); r.status != http.StatusRequestEntityTooLarge || r.body != tooBig {
			t.Errorf("31 MiB to a form = %d, want 413 and site/errors/too-big.html", r.status)
		}
	})

	t.Run("when the CMS doesn't answer", func(t *testing.T) {
		unavailable := read(t, "site/errors/unavailable.html")
		for _, req := range []struct{ method, path string }{
			{http.MethodGet, "/broken/"},
			{http.MethodPost, "/api/broken"}, // a form: nginx shows its page for this too
		} {
			r := s.do(t, req.method, req.path, []byte("a=1"), nil)
			if r.status != http.StatusServiceUnavailable || r.body != unavailable {
				t.Errorf("%s %s = %d, want 503 and site/errors/unavailable.html", req.method, req.path, r.status)
			}
		}
	})
}

// response is what a test reads from one answer.
type response struct {
	status int
	header http.Header
	body   string // uncompressed
	gzip   bool   // nginx compressed it
}

type site struct {
	id     string // the container, whose log the access log is
	base   string // http://127.0.0.1:port
	client *http.Client
}

func (s *site) get(t *testing.T, path string, h http.Header) response {
	t.Helper()
	return s.do(t, http.MethodGet, path, nil, h)
}

func (s *site) do(t *testing.T, method, path string, body []byte, h http.Header) response {
	t.Helper()
	var in io.Reader
	if body != nil {
		in = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, s.base+path, in)
	if err != nil {
		t.Fatal(err)
	}
	for k, vs := range h {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := s.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	r := response{status: resp.StatusCode, header: resp.Header}
	var out io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		zr, err := gzip.NewReader(resp.Body)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		out, r.gzip = zr, true
	}
	b, err := io.ReadAll(out)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	r.body = string(b)
	return r
}

// start runs nginx with the site, site.conf and the stand-in, and waits until it answers.
func start(t *testing.T) *site {
	t.Helper()
	abs := func(p string) string {
		a, err := filepath.Abs(p)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	mount := func(source, target string) string {
		return "type=bind,source=" + abs(source) + ",target=" + target + ",readonly"
	}
	id := docker(t, "run", "--detach", "--publish", "127.0.0.1::80",
		"--mount", mount(filepath.Join(root, "site"), "/srv/site"),
		"--mount", mount(filepath.Join(root, "nginx", "site.conf"), "/etc/nginx/conf.d/default.conf"),
		"--mount", mount(filepath.Join("testdata", "cms-stand-in.conf"), "/etc/nginx/conf.d/00-cms-stand-in.conf"),
		composeImage(t))
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := exec.Command("docker", "logs", id).CombinedOutput()
			t.Logf("nginx's log:\n%s", logs)
		}
		_ = exec.Command("docker", "rm", "--force", id).Run()
	})

	s := &site{id: id, client: &http.Client{
		Timeout:   15 * time.Second,
		Transport: &http.Transport{DisableCompression: true}, // the tests ask for gzip themselves
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse // the tests check redirects themselves
		},
	}}
	addr, _, _ := strings.Cut(docker(t, "port", id, "80/tcp"), "\n")
	s.base = "http://" + strings.TrimSpace(addr)
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		resp, err := s.client.Get(s.base + "/")
		if err == nil {
			resp.Body.Close()
			return s
		}
		if time.Now().After(deadline) {
			t.Fatalf("nginx did not answer: %v", err)
		}
	}
}

// docker runs a docker command and returns what it printed.
func docker(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("docker", args...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("docker %s: %v\n%s", args[0], err, exit.Stderr)
		}
		t.Fatalf("docker %s: %v (these tests need Docker)", args[0], err)
	}
	return strings.TrimSpace(string(out))
}

// composeImage is the nginx image in compose.yaml.
func composeImage(t *testing.T) string {
	t.Helper()
	for _, line := range strings.Split(read(t, "compose.yaml"), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "image:"); ok {
			v, _, _ = strings.Cut(v, "#")
			return strings.TrimSpace(v)
		}
	}
	t.Fatal("compose.yaml names no image")
	return ""
}

// read returns a file from the repo.
func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
