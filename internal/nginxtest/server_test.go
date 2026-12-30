//go:build nginx

package nginxtest

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quickwasters-website/internal/serverconf"
)

// serverSetUp runs the server's nginx set-up in Docker, as a deploy leaves it (deploy/deploy.sh, deploy/nginx/): the
// config made from nginx/site.conf for host, with the test site's guard or without it (the real site), the port 80
// redirect and the default server. It returns a GET through https to a name at the container, and its port 80.
func serverSetUp(t *testing.T, host string, guard bool) (get func(name, path, user, pass string) (*http.Response, string, error), http80 string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	conf, err := serverconf.Make(read(t, filepath.Join("nginx", "site.conf")), serverconf.Options{Host: host, Guard: guard, From: "test"})
	if err != nil {
		t.Fatal(err)
	}
	certPEM, keyPEM, pool := selfSigned(t, host)
	files := map[string]string{
		write("site.conf", conf): "/etc/nginx/conf.d/20-qw-site.conf",
		write("redirect.conf", strings.ReplaceAll(read(t, filepath.Join("deploy", "nginx", "10-qw-redirect.conf")), "SITE_HOST", host)): "/etc/nginx/conf.d/10-qw-redirect.conf",
		write("default.conf", ""):                      "/etc/nginx/conf.d/default.conf", // the image's own, emptied
		write("htpasswd", "qwtest:{PLAIN}test-pass\n"): "/etc/nginx/qw-test.htpasswd",
		write("fullchain.pem", certPEM):                "/etc/letsencrypt/live/" + host + "/fullchain.pem",
		write("privkey.pem", keyPEM):                   "/etc/letsencrypt/live/" + host + "/privkey.pem",
	}
	for _, name := range []string{"00-qw-http.conf", "99-qw-default.conf"} {
		files[filepath.Join(root, "deploy", "nginx", name)] = "/etc/nginx/conf.d/" + name
	}
	files[filepath.Join(root, "deploy", "nginx", "qw-guard.conf")] = "/etc/nginx/snippets/qw-guard.conf"
	files[filepath.Join(root, "site")] = serverconf.SiteRoot
	args := []string{"run", "--detach", "--publish", "127.0.0.1::80", "--publish", "127.0.0.1::443"}
	for source, target := range files {
		abs, err := filepath.Abs(source)
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, "--mount", "type=bind,source="+abs+",target="+target+",readonly")
	}
	id := docker(t, append(args, composeImage(t))...)
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := exec.Command("docker", "logs", id).CombinedOutput()
			t.Logf("nginx's log:\n%s", logs)
		}
		_ = exec.Command("docker", "rm", "--force", id).Run()
	})
	port := func(p string) string {
		addr, _, _ := strings.Cut(docker(t, "port", id, p+"/tcp"), "\n")
		return strings.TrimSpace(addr)
	}
	https := port("443")
	get = func(name, path, user, pass string) (*http.Response, string, error) {
		// The name, reached at the container's port, with the throwaway certificate trusted.
		client := &http.Client{Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: name},
				DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, network, https)
				},
			}}
		req, _ := http.NewRequest(http.MethodGet, "https://"+name+path, nil)
		if user != "" {
			req.SetBasicAuth(user, pass)
		}
		var resp *http.Response
		var err error
		for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(300 * time.Millisecond) {
			if resp, err = client.Do(req); err == nil || name != host || time.Now().After(deadline) {
				break
			}
		}
		if err != nil {
			return nil, "", err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp, string(body), nil
	}
	return get, port("80")
}

// The test site: a visitor without the password gets 401, every answer says noindex, the pages work behind the
// password with the cookie banner's switch saying off, port 80 moves to https but for Let's Encrypt's checks, and any
// other name gets nothing.
func TestServerSetUp(t *testing.T) {
	const host = "staging.example.test"
	get, http80 := serverSetUp(t, host, true)
	must := func(path, user, pass string) (*http.Response, string) {
		t.Helper()
		resp, body, err := get(host, path, user, pass)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		return resp, body
	}

	resp, _ := must("/", "", "")
	if resp.StatusCode != 401 || resp.Header.Get("X-Robots-Tag") != "noindex, nofollow, noarchive" || !strings.Contains(resp.Header.Get("WWW-Authenticate"), "Quick Wasters test site") {
		t.Errorf("without the password: %d, %v", resp.StatusCode, resp.Header)
	}
	if resp, _ := must("/", "qwtest", "wrong"); resp.StatusCode != 401 {
		t.Errorf("a wrong password: %d", resp.StatusCode)
	}
	for _, path := range []string{"/", "/about-us/", "/assets/css/qw-parts.css"} {
		resp, body := must(path, "qwtest", "test-pass")
		if resp.StatusCode != 200 || resp.Header.Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
			t.Errorf("GET %s with the password: %d, %v", path, resp.StatusCode, resp.Header)
		}
		if strings.HasSuffix(path, "/") && !strings.Contains(body, `class="qw-header"`) {
			t.Errorf("GET %s: the shared header wasn't put in", path)
		}
		if strings.HasSuffix(path, "/") && !strings.Contains(body, "data-tags='off'") {
			t.Errorf("GET %s: the cookie banner's switch should say off on the test site", path)
		}
	}

	// Port 80: https for the site's name, Let's Encrypt's checks answered there, nothing for another name.
	plain := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ask := func(name, path string) (*http.Response, error) {
		req, _ := http.NewRequest(http.MethodGet, "http://"+http80+path, nil)
		req.Host = name
		return plain.Do(req)
	}
	if resp, err := ask(host, "/about-us/?a=1"); err != nil || resp.StatusCode != 301 || resp.Header.Get("Location") != "https://"+host+"/about-us/?a=1" {
		t.Errorf("port 80: %v %v", resp, err)
	}
	if resp, err := ask(host, "/.well-known/acme-challenge/x"); err != nil || resp.StatusCode != 404 {
		t.Errorf("a certificate check on port 80: %v %v", resp, err)
	}
	if resp, err := ask("148.251.0.1", "/"); err == nil {
		t.Errorf("another name on port 80 got an answer: %d", resp.StatusCode)
	}
	if _, _, err := get("other.example.test", "/", "", ""); err == nil {
		t.Error("another name on port 443 got an answer")
	}
}

// The real site, as a deploy with SITE_GUARD=0 leaves it: no password and no noindex header, and the cookie banner's
// switch says on, so the tracking tags load once a visitor agrees.
func TestServerSetUpRealSite(t *testing.T) {
	const host = "www.example.test"
	get, _ := serverSetUp(t, host, false)
	for _, path := range []string{"/", "/about-us/", "/house-clearance/"} {
		resp, body, err := get(host, path, "", "")
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		if resp.StatusCode != 200 || resp.Header.Get("X-Robots-Tag") != "" || resp.Header.Get("WWW-Authenticate") != "" {
			t.Errorf("GET %s: %d, %v (want 200 with no password and no noindex)", path, resp.StatusCode, resp.Header)
		}
		if !strings.Contains(body, "data-tags='on'") || strings.Contains(body, "data-tags='off'") {
			t.Errorf("GET %s: the cookie banner's switch should say on on the real site", path)
		}
	}
}

// selfSigned makes a throwaway certificate for host, and a pool that trusts it.
func selfSigned(t *testing.T, host string) (certPEM, keyPEM string, pool *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: host}, DNSNames: []string{host},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool = x509.NewCertPool()
	pool.AddCert(cert)
	var c, k bytes.Buffer
	_ = pem.Encode(&c, &pem.Block{Type: "CERTIFICATE", Bytes: der})
	_ = pem.Encode(&k, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	return c.String(), k.String(), pool
}
