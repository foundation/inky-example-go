// Smoke test for 01-quickstart. See SUITE.md "01 — quickstart" (in the
// inky-example-php reference repo) for the required markers this checks.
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
	// verify/ is one level below the example dir, so its own dist/ lookup
	// needs to walk up one extra level before handing off to support.Dist,
	// which itself walks up two from an examples/NN-name/ directory.
	dist := support.Dist(filepath.Dir(dir), "01-quickstart")
	path := filepath.Join(dist, "output.html")

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "01-quickstart: missing %s — run examples/01-quickstart first\n", path)
		os.Exit(1)
	}
	html := string(data)
	failures := 0

	if !strings.Contains(html, `class="button"`) {
		fmt.Fprintln(os.Stderr, `01-quickstart: expected class="button" in output (transform did not run the button component)`)
		failures++
	}
	if strings.Contains(html, "<button") {
		fmt.Fprintln(os.Stderr, "01-quickstart: found a bare <button> tag — transform should have replaced it with table markup")
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("01-quickstart: ok")
}
