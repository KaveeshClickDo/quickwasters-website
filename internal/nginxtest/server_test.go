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

// The server's nginx set-up, as a deploy leaves it on the test site (deploy/deploy.sh, deploy/nginx/): the config
// made from nginx/site.conf with the guard, the port 80 redirect and the default server. A visitor without the password
// gets 401, every answer says noindex, the pages work behind the password, port 80 moves to https but for Let's
// Encrypt's checks, and any other name gets nothing.
func TestServerSetUp(t *testing.T) {
	const host = "staging.example.test"
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	conf, err := serverconf.Make(read(t, filepath.Join("nginx", "site.conf")), serverconf.Options{Host: host, Guard: true, From: "test"})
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
	https, http80 := port("443"), port("80")

	// The site's name, reached at the container's port, with the throwaway certificate trusted.
	client := func(name string) *http.Client {
		return &http.Client{Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: name},
				DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, network, https)
				},
			}}
	}
	get := func(path, user, pass string) (*http.Response, string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, "https://"+host+path, nil)
		if user != "" {
			req.SetBasicAuth(user, pass)
		}
		var resp *http.Response
		for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(300 * time.Millisecond) {
			if resp, err = client(host).Do(req); err == nil || time.Now().After(deadline) {
				break
			}
		}
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp, string(body)
	}

	resp, _ := get("/", "", "")
	if resp.StatusCode != 401 || resp.Header.Get("X-Robots-Tag") != "noindex, nofollow, noarchive" || !strings.Contains(resp.Header.Get("WWW-Authenticate"), "Quick Wasters test site") {
		t.Errorf("without the password: %d, %v", resp.StatusCode, resp.Header)
	}
	if resp, _ := get("/", "qwtest", "wrong"); resp.StatusCode != 401 {
		t.Errorf("a wrong password: %d", resp.StatusCode)
	}
	for _, path := range []string{"/", "/about-us/", "/assets/css/qw-parts.css"} {
		resp, body := get(path, "qwtest", "test-pass")
		if resp.StatusCode != 200 || resp.Header.Get("X-Robots-Tag") != "noindex, nofollow, noarchive" {
			t.Errorf("GET %s with the password: %d, %v", path, resp.StatusCode, resp.Header)
		}
		if strings.HasSuffix(path, "/") && !strings.Contains(body, `class="qw-header"`) {
			t.Errorf("GET %s: the shared header wasn't put in", path)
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
	if _, err := client("other.example.test").Get("https://other.example.test/"); err == nil {
		t.Error("another name on port 443 got an answer")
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
