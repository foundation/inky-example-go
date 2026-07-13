// 01 — quickstart
//
// The smallest possible thing Inky does: turn responsive-grid markup
// (<container>, <row>, <column>, <button>, ...) into the table-based HTML
// email clients actually render. One call, no layout, no theme, no data.
package main

import (
	"fmt"
	"path/filepath"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "01-quickstart")

	// The whole template: a shipping-notice snippet with one button component.
	source := support.ReadFile(filepath.Join(dir, "template.inky"))

	// inky.Transform is the bare component-to-table conversion — no layout
	// resolution, no SCSS, no data merge. It's the one call this example uses.
	html := inky.Transform(source)

	support.WriteFile(filepath.Join(dist, "output.html"), html)

	// The <button> component alone expands into several lines of nested table
	// markup (bulletproof <table class="button">), so the transformed output
	// is noticeably larger than the source even for a tiny template.
	fmt.Printf("template.inky: %d bytes\n", len(source))
	fmt.Printf("output.html:   %d bytes\n", len(html))
}
