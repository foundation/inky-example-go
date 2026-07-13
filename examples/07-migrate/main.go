// 07 — migrate
//
// Upgrading a v1 Inky template to v2 syntax: <columns large="6"> becomes
// <column lg="6">, <h-line> becomes <divider>, <spacer size="..."> becomes
// <spacer height="...">, class-based button/menu modifiers become
// attributes, and <center><menu>...</menu></center> becomes
// <menu align="center">. MigrateWithDetails returns both the rewritten
// HTML and a human-readable list of what changed — useful as a one-time
// upgrade script, or as a report to sanity-check before trusting the
// output.
package main

import (
	"fmt"
	"path/filepath"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "07-migrate")

	legacy := support.ReadFile(filepath.Join(dir, "legacy-v1.inky"))

	result, err := inky.MigrateWithDetails(legacy)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Changes (%d):\n", len(result.Changes))
	for _, change := range result.Changes {
		fmt.Printf("  - %s\n", change)
	}

	// Write the migrated v2 template to disk — this is what you'd commit in
	// place of the old file after reviewing the change list above.
	support.WriteFile(filepath.Join(dist, "migrated.inky"), result.HTML)

	// Prove the migrated template still builds cleanly end to end.
	built, err := inky.Build(result.HTML, dir, nil)
	if err != nil {
		panic(err)
	}
	support.WriteFile(filepath.Join(dist, "email.html"), built.HTML)
	support.PrintWarnings(built.Warnings)

	fmt.Printf("\nmigrated.inky: %d bytes\n", len(result.HTML))
	fmt.Printf("email.html:    %d bytes\n", len(built.HTML))
}
