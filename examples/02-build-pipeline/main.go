// 02 — build-pipeline
//
// The full pipeline in one call: a shared brand <layout> (which itself
// pulls in the shared header and footer <include>s), a linked SCSS theme,
// and CSS inlining — everything inky.Transform alone doesn't do.
package main

import (
	"fmt"
	"path/filepath"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "02-build-pipeline")

	source := support.ReadFile(filepath.Join(dir, "email.inky"))

	// basePath anchors every relative <layout>/<include>/<link> path in the
	// template AND in anything it includes (see SUITE.md "Runtime
	// requirements" — the layout's own includes resolve against THIS path,
	// not against shared/'s location). Passing dir (examples/02-build-pipeline/)
	// is why every shared/ reference in email.inky and shared/layout.html
	// uses "../../shared/...".
	result, err := inky.Build(source, dir, nil)
	if err != nil {
		panic(err)
	}

	support.WriteFile(filepath.Join(dist, "email.html"), result.HTML)
	support.PrintWarnings(result.Warnings)

	fmt.Printf("email.html: %d bytes\n", len(result.HTML))
}
