// 08 — outlook-hybrid
//
// Building specifically for Outlook desktop: Hybrid switches column layout
// from nested tables to div-based columns wrapped in MSO ghost tables
// (Outlook needs the table for layout; every other client gets lighter div
// markup), and BulletproofButtons renders every <button> as VML
// (<v:roundrect>) inside an MSO conditional, falling back to a normal
// table-based button everywhere else. launch.inky also uses
// <outlook>/<not-outlook> directly for a banner that needs genuinely
// different markup per client — see the comment in that file for how the
// MSO conditional-comment pair works.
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
	dist := support.Dist(dir, "08-outlook-hybrid")

	source := support.ReadFile(filepath.Join(dir, "launch.inky"))

	result, err := inky.Build(source, dir, &inky.BuildOptions{
		Hybrid:             true,
		BulletproofButtons: true,
	})
	if err != nil {
		panic(err)
	}

	support.WriteFile(filepath.Join(dist, "launch.html"), result.HTML)
	support.PrintWarnings(result.Warnings)

	// Both markers below prove Outlook-specific output actually landed: the
	// bulletproof button's VML shape, and at least one MSO conditional
	// comment (hybrid columns and the explicit <outlook>/<not-outlook> pair
	// both emit these).
	msoCount := strings.Count(result.HTML, "[if mso]") + strings.Count(result.HTML, "[if !mso]")
	endifCount := strings.Count(result.HTML, "[endif]")

	fmt.Printf("launch.html: %d bytes\n", len(result.HTML))
	fmt.Printf("MSO conditional opens: %d, closes: %d\n", msoCount, endifCount)
	roundrect := "no"
	if strings.Contains(result.HTML, "v:roundrect") {
		roundrect = "yes"
	}
	fmt.Printf("v:roundrect present: %s\n", roundrect)
}
