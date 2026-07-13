// Smoke test for 07-migrate. See SUITE.md "07 — migrate" for the required
// markers this checks.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	exampleDir := filepath.Dir(dir)
	dist := support.Dist(exampleDir, "07-migrate")
	migratedPath := filepath.Join(dist, "migrated.inky")
	builtPath := filepath.Join(dist, "email.html")

	migratedData, err1 := os.ReadFile(migratedPath)
	builtData, err2 := os.ReadFile(builtPath)
	if err1 != nil || err2 != nil {
		fmt.Fprintln(os.Stderr, "07-migrate: missing dist output — run examples/07-migrate first")
		os.Exit(1)
	}
	migrated, built := string(migratedData), string(builtData)
	failures := 0

	if !strings.Contains(migrated, `lg="`) {
		fmt.Fprintln(os.Stderr, `07-migrate: expected lg=" in migrated output (large -> lg did not happen)`)
		failures++
	}
	if strings.Contains(migrated, `large="`) {
		fmt.Fprintln(os.Stderr, `07-migrate: found leftover large=" in migrated output`)
		failures++
	}

	// Re-run MigrateWithDetails directly to check the reported change count
	// (main.go only writes files; re-deriving here keeps this check honest
	// without parsing main.go's stdout).
	legacy := support.ReadFile(filepath.Join(exampleDir, "legacy-v1.inky"))
	result, err := inky.MigrateWithDetails(legacy)
	if err != nil {
		panic(err)
	}
	if len(result.Changes) < 5 {
		fmt.Fprintf(os.Stderr, "07-migrate: expected at least 5 changes, got %d\n", len(result.Changes))
		failures++
	}

	if !strings.Contains(built, "<table") {
		fmt.Fprintln(os.Stderr, "07-migrate: expected <table in built output (migrated template did not build to table markup)")
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("07-migrate: ok")
}
