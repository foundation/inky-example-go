// Smoke test for 08-outlook-hybrid. See SUITE.md "08 — outlook-hybrid" for
// the required markers this checks.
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
	dist := support.Dist(filepath.Dir(dir), "08-outlook-hybrid")
	path := filepath.Join(dist, "launch.html")

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "08-outlook-hybrid: missing %s — run examples/08-outlook-hybrid first\n", path)
		os.Exit(1)
	}
	html := string(data)
	failures := 0

	if !strings.Contains(html, "<!--[if mso]>") {
		fmt.Fprintln(os.Stderr, "08-outlook-hybrid: expected '<!--[if mso]>' in output")
		failures++
	}
	if !strings.Contains(html, "v:roundrect") {
		fmt.Fprintln(os.Stderr, "08-outlook-hybrid: expected 'v:roundrect' (bulletproof button VML) in output")
		failures++
	}

	// Every MSO conditional open ("[if mso]" or "[if !mso]") must have a
	// matching "[endif]" close.
	opens := strings.Count(html, "[if mso]") + strings.Count(html, "[if !mso]")
	closes := strings.Count(html, "[endif]")
	if opens == 0 {
		fmt.Fprintln(os.Stderr, "08-outlook-hybrid: found no MSO conditional opens at all")
		failures++
	} else if opens != closes {
		fmt.Fprintf(os.Stderr, "08-outlook-hybrid: unbalanced MSO conditionals — %d opens vs %d closes\n", opens, closes)
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("08-outlook-hybrid: ok")
}
