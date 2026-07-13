// Smoke test for 02-build-pipeline. See SUITE.md "02 — build-pipeline" for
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
	dist := support.Dist(filepath.Dir(dir), "02-build-pipeline")
	path := filepath.Join(dist, "email.html")

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "02-build-pipeline: missing %s — run examples/02-build-pipeline first\n", path)
		os.Exit(1)
	}
	html := string(data)
	failures := 0

	if !strings.Contains(html, "<html") {
		fmt.Fprintln(os.Stderr, "02-build-pipeline: expected <html — the shared layout was not applied")
		failures++
	}
	if !strings.Contains(html, "Northwind Coffee") {
		fmt.Fprintln(os.Stderr, `02-build-pipeline: expected the shared header include's wordmark text ("Northwind Coffee")`)
		failures++
	}
	if !strings.Contains(html, "#6f4e37") {
		fmt.Fprintln(os.Stderr, "02-build-pipeline: expected the compiled northwind theme color #6f4e37 (linked SCSS was not compiled in)")
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("02-build-pipeline: ok")
}
