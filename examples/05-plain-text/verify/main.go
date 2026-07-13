// Smoke test for 05-plain-text. See SUITE.md "05 — plain-text" for the
// required markers this checks.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(filepath.Dir(dir), "05-plain-text")
	htmlPath := filepath.Join(dist, "digest.html")
	txtPath := filepath.Join(dist, "digest.txt")

	htmlData, err1 := os.ReadFile(htmlPath)
	txtData, err2 := os.ReadFile(txtPath)
	if err1 != nil || err2 != nil {
		fmt.Fprintln(os.Stderr, "05-plain-text: missing digest.html and/or digest.txt — run examples/05-plain-text first")
		os.Exit(1)
	}
	html, text := string(htmlData), string(txtData)
	failures := 0

	// The plain-text renderer uppercases headings, so compare case-insensitively.
	headline := "This week at Northwind Coffee"
	if !strings.Contains(html, headline) {
		fmt.Fprintf(os.Stderr, "05-plain-text: expected the digest headline %q in digest.html\n", headline)
		failures++
	}
	if !strings.Contains(strings.ToLower(text), strings.ToLower(headline)) {
		fmt.Fprintf(os.Stderr, "05-plain-text: expected the digest headline %q in digest.txt\n", headline)
		failures++
	}

	if strings.Contains(text, "<") {
		fmt.Fprintln(os.Stderr, "05-plain-text: found a '<' character in digest.txt — plain text should have no markup")
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("05-plain-text: ok")
}
