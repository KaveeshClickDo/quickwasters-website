// Command releasehash prints the fingerprint of a website release from git archive's tar on stdin: the value the
// server's own commands give for the same files (release.ServerCommand). deploy/deploy.sh compares the two before a
// release the server downloaded goes live:
//
//	git archive --format=tar COMMIT site nginx | go run ./cmd/releasehash
package main

import (
	"bufio"
	"fmt"
	"os"

	"quickwasters-website/internal/release"
)

func main() {
	fp, err := release.Fingerprint(bufio.NewReaderSize(os.Stdin, 1<<20))
	if err != nil {
		fmt.Fprintln(os.Stderr, "releasehash:", err)
		os.Exit(1)
	}
	fmt.Println(fp)
}
