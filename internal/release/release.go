// Package release fingerprints a website release: the files of site/ and nginx/ that a deploy puts on the server.
// deploy/deploy.sh has the server download a commit's files from GitHub, and puts them live only if the server's
// fingerprint of what it downloaded is the same as this one of git archive's tar on this PC.
package release

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// ServerCommand prints the fingerprint of the release in the folder it runs in, with the GNU tools of the server's
// Debian. deploy/deploy.sh runs exactly this on the server.
const ServerCommand = `find site nginx -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum -b | sha256sum | cut -d' ' -f1`

// Fingerprint reads a tar stream, such as git archive's, and returns the fingerprint ServerCommand gives for the same
// files: the SHA-256 of one line per regular file, "<the file's SHA-256> *<its path>", in the byte order of the paths.
// Folders, links and git archive's comment header (pax_global_header) have no line, as find -type f doesn't see them.
func Fingerprint(r io.Reader) (string, error) {
	type file struct{ path, sum string }
	var files []file
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		// The tar type, not FileInfo's mode: the comment header has no type bits in its mode, so it looks regular there.
		if h.Typeflag != tar.TypeReg {
			continue
		}
		path := strings.TrimPrefix(h.Name, "./")
		if strings.ContainsAny(path, "\\\n") {
			// sha256sum writes such a name another way (escaped), so the two fingerprints couldn't be the same.
			return "", fmt.Errorf("%q: a backslash or a new line in a file's name", path)
		}
		sum := sha256.New()
		if _, err := io.Copy(sum, tr); err != nil {
			return "", err
		}
		files = append(files, file{path, hex.EncodeToString(sum.Sum(nil))})
	}
	slices.SortFunc(files, func(a, b file) int { return strings.Compare(a.path, b.path) })
	all := sha256.New()
	for _, f := range files {
		fmt.Fprintf(all, "%s *%s\n", f.sum, f.path)
	}
	return hex.EncodeToString(all.Sum(nil)), nil
}
