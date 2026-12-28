package release

import (
	"archive/tar"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// files is a small release: nested folders, an empty file, a CR, bytes that aren't text, a space in a name, and names
// whose order depends on comparing bytes ("site/Z" before "site/a", "site/a.txt" before "site/a/b.txt").
var files = map[string]string{
	"site/index.html":             "<!DOCTYPE html>\n<h1>Quick Wasters</h1>\n",
	"site/a.txt":                  "a\n",
	"site/a/b.txt":                "b\n",
	"site/Zebra.txt":              "upper case comes first\n",
	"site/assets/css/qw-base.css": "body {}\r\n",
	"site/assets/img/logo.webp":   "RIFF\x00\x01\x02\xffWEBP",
	"site/empty.txt":              "",
	"site/a b.txt":                "a space in the name\n",
	"nginx/site.conf":             "server {}\n",
}

// archive makes a tar of the files the way git archive does: a comment header first, then folders and files.
func archive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	write := func(h *tar.Header, body string) {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	write(&tar.Header{Typeflag: tar.TypeXGlobalHeader, Name: "pax_global_header", PAXRecords: map[string]string{"comment": "2b2e09f7f803fd20fc093005b34ad72e684ccf61"}}, "")
	write(&tar.Header{Typeflag: tar.TypeDir, Name: "site/", Mode: 0o775}, "")
	write(&tar.Header{Typeflag: tar.TypeSymlink, Name: "site/link", Linkname: "index.html", Mode: 0o777}, "")
	for path, body := range files {
		write(&tar.Header{Typeflag: tar.TypeReg, Name: path, Mode: 0o664, Size: int64(len(body))}, body)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func fingerprint(t *testing.T, files map[string]string) string {
	t.Helper()
	fp, err := Fingerprint(bytes.NewReader(archive(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	return fp
}

// The server's commands and Fingerprint give the same value for the same files, so a release the server downloads
// goes live only when it holds exactly what git archive gives on this PC. It runs where the GNU tools are, as on the
// server and in CI; elsewhere it's skipped.
func TestFingerprintMatchesTheServer(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh here")
	}
	if out, err := exec.Command(sh, "-c", "find --version; sort --version; xargs --version; sha256sum --version").CombinedOutput(); err != nil || strings.Count(string(out), "GNU") < 4 {
		t.Skipf("the GNU tools aren't here: %v\n%s", err, out)
	}
	dir := t.TempDir()
	for path, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(sh, "-c", ServerCommand)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("the server's commands: %v", err)
	}
	if server, here := strings.TrimSpace(string(out)), fingerprint(t, files); server != here {
		t.Errorf("the server's commands give %s, Fingerprint %s", server, here)
	}
}

// Any change to the files changes the fingerprint: a byte, a name, a file more.
func TestFingerprintChangesWithTheFiles(t *testing.T) {
	base := fingerprint(t, files)
	if again := fingerprint(t, files); again != base {
		t.Fatalf("the same files gave %s and %s", base, again)
	}
	change := func(name string, edit func(map[string]string)) {
		t.Helper()
		changed := map[string]string{}
		for k, v := range files {
			changed[k] = v
		}
		edit(changed)
		if fingerprint(t, changed) == base {
			t.Errorf("%s: the fingerprint stayed the same", name)
		}
	}
	change("a byte", func(m map[string]string) {
		m["site/index.html"] = strings.Replace(m["site/index.html"], "Quick", "quick", 1)
	})
	change("a name", func(m map[string]string) { m["site/b.txt"] = m["site/a.txt"]; delete(m, "site/a.txt") })
	change("a file more", func(m map[string]string) { m["site/new.txt"] = "" })
	change("a file less", func(m map[string]string) { delete(m, "site/empty.txt") })
}

// A name sha256sum would write escaped is refused, as the two fingerprints couldn't agree on it.
func TestFingerprintRefusesEscapedNames(t *testing.T) {
	for _, name := range []string{`site/back\slash.txt`, "site/new\nline.txt"} {
		if _, err := Fingerprint(bytes.NewReader(archive(t, map[string]string{name: "x"}))); err == nil {
			t.Errorf("%q: no error", name)
		}
	}
}

// deploy/deploy.sh runs these commands on the server, and this package's command on this PC.
func TestDeployUsesTheseCommands(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "deploy", "deploy.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{ServerCommand, "go run ./cmd/releasehash"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("deploy/deploy.sh doesn't run %q", want)
		}
	}
}
