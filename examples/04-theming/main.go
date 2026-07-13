// 04 — theming
//
// The exact same template, built twice with a different linked SCSS theme
// each time. Two approaches would work here (substitute the href in the
// template source, or ship two <link> lines and strip one); this example
// substitutes a placeholder, because it makes the one line that changes
// between builds explicit at the call site rather than buried in the
// template.
package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "04-theming")

	// promo.inky links "../../shared/themes/__THEME__.scss" — a placeholder,
	// not real Inky syntax. Swapping it before each build is what makes the
	// two outputs below differ only in theme.
	template := support.ReadFile(filepath.Join(dir, "promo.inky"))

	for _, theme := range []string{"northwind", "midnight"} {
		source := strings.ReplaceAll(template, "__THEME__", theme)
		result, err := inky.Build(source, dir, nil)
		if err != nil {
			panic(err)
		}
		outFile := filepath.Join(dist, "promo-"+theme+".html")
		support.WriteFile(outFile, result.HTML)
		fmt.Printf("%s: %d bytes\n", filepath.Base(outFile), len(result.HTML))
	}
}
