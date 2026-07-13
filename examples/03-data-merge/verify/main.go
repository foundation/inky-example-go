// Smoke test for 03-data-merge. See SUITE.md "03 — data-merge" for the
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
	dist := support.Dist(filepath.Dir(dir), "03-data-merge")
	path := filepath.Join(dist, "order.html")

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "03-data-merge: missing %s — run examples/03-data-merge first\n", path)
		os.Exit(1)
	}
	html := string(data)
	failures := 0

	if !strings.Contains(html, "NW-10482") {
		fmt.Fprintln(os.Stderr, "03-data-merge: expected the order number NW-10482 (customer/order variables did not merge)")
		failures++
	}

	rowCount := strings.Count(html, `<tr class="line-item"`)
	if rowCount != 3 {
		fmt.Fprintf(os.Stderr, "03-data-merge: expected exactly 3 line-item rows, found %d\n", rowCount)
		failures++
	}

	if strings.Contains(html, "{%") {
		fmt.Fprintln(os.Stderr, "03-data-merge: found un-merged '{%' template syntax in output")
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("03-data-merge: ok")
}
