// Smoke test for 04-theming. See SUITE.md "04 — theming" for the required
// markers this checks.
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
	dist := support.Dist(filepath.Dir(dir), "04-theming")
	northwindPath := filepath.Join(dist, "promo-northwind.html")
	midnightPath := filepath.Join(dist, "promo-midnight.html")

	northwindData, err1 := os.ReadFile(northwindPath)
	midnightData, err2 := os.ReadFile(midnightPath)
	if err1 != nil || err2 != nil {
		fmt.Fprintln(os.Stderr, "04-theming: missing promo-northwind.html and/or promo-midnight.html — run examples/04-theming first")
		os.Exit(1)
	}
	northwind, midnight := string(northwindData), string(midnightData)
	failures := 0

	if !strings.Contains(northwind, "#6f4e37") {
		fmt.Fprintln(os.Stderr, "04-theming: expected the northwind theme color #6f4e37 in promo-northwind.html")
		failures++
	}
	if !strings.Contains(midnight, "#4a6cf7") {
		fmt.Fprintln(os.Stderr, "04-theming: expected the midnight theme color #4a6cf7 in promo-midnight.html")
		failures++
	}
	if northwind == midnight {
		fmt.Fprintln(os.Stderr, "04-theming: promo-northwind.html and promo-midnight.html are byte-identical — the theme swap did not take effect")
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("04-theming: ok")
}
