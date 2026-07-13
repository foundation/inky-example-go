// 06 — validate-gate
//
// A CI-style pre-send gate: run inky.Validate over a template and block a
// send if it has any *error*-severity diagnostic (warnings are reported but
// don't block). validateOrFail below is the reusable gate — copy it
// straight into a CI step or a pre-send hook.
//
// RUNNER SEAM — read this before changing how this program is invoked:
//   - `go run ./examples/06-validate-gate <path> [<path> ...]` is the REAL
//     gate. It calls validateOrFail on the given paths, which exits the
//     process with 1 if any of them has an error, or falls through to exit
//     0 otherwise. verify/main.go always invokes this program with explicit
//     args so it observes true exit codes (bad.inky alone -> exit 1,
//     good.inky alone -> exit 0).
//   - `go run ./examples/06-validate-gate` with NO args is the suite-runner
//     path (this is what `go run ./cmd/runall` calls for every example).
//     This example's whole point is to demonstrate a FAILING gate, but
//     runall runs every example unconditionally, so the no-args branch
//     demonstrates BOTH good.inky (passes) and bad.inky (fails) by hand —
//     printing diagnostics and the exit code the gate WOULD have produced
//     for each — without ever calling os.Exit(1) itself. It always exits 0.
//     (cmd/runall also carries a matching exemption for this example,
//     belt-and-suspenders.)
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

// reportDiagnostics validates one template and prints its diagnostics
// grouped by severity. Returns true iff it has at least one error-severity
// diagnostic.
func reportDiagnostics(path string) bool {
	html := support.ReadFile(path)
	diagnostics, err := inky.Validate(html)
	if err != nil {
		panic(err)
	}

	var errors, warnings []inky.Diagnostic
	for _, d := range diagnostics {
		switch d.Severity {
		case "error":
			errors = append(errors, d)
		case "warning":
			warnings = append(warnings, d)
		}
	}

	fmt.Println(filepath.Base(path) + ":")
	for _, d := range errors {
		fmt.Printf("  ERROR   [%s] %s\n", d.Rule, d.Message)
	}
	for _, d := range warnings {
		fmt.Printf("  WARNING [%s] %s\n", d.Rule, d.Message)
	}
	if len(diagnostics) == 0 {
		fmt.Println("  (clean)")
	}

	return len(errors) > 0
}

// validateOrFail is the reusable pre-send gate. Validate every path, print
// diagnostics for each, and os.Exit(1) as soon as it's known at least one
// has an error.
func validateOrFail(paths []string) {
	hasErrors := false
	for _, path := range paths {
		if reportDiagnostics(path) {
			hasErrors = true
		}
	}
	if hasErrors {
		os.Exit(1)
	}
}

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "06-validate-gate")

	argPaths := os.Args[1:]

	if len(argPaths) > 0 {
		// Real invocation: exactly what a CI step or pre-send hook would run.
		validateOrFail(argPaths)
		fmt.Println("gate: passed")
		names := make([]string, len(argPaths))
		for i, p := range argPaths {
			names[i] = filepath.Base(p)
		}
		joined := ""
		for i, n := range names {
			if i > 0 {
				joined += ", "
			}
			joined += n
		}
		support.WriteFile(filepath.Join(dist, "report.txt"), "gate: passed for "+joined+"\n")
		os.Exit(0)
	}

	// No-args demo path — see the header comment above.
	good := filepath.Join(dir, "good.inky")
	bad := filepath.Join(dir, "bad.inky")

	goodFailed := reportDiagnostics(good)
	if goodFailed {
		fmt.Println("  -> gate would exit 1 (blocked)")
	} else {
		fmt.Println("  -> gate would exit 0 (passed)")
	}
	fmt.Println()

	badFailed := reportDiagnostics(bad)
	if badFailed {
		fmt.Println("  -> gate would exit 1 (blocked)")
	} else {
		fmt.Println("  -> gate would exit 0 (passed)")
	}

	exitCode := func(failed bool) int {
		if failed {
			return 1
		}
		return 0
	}
	support.WriteFile(filepath.Join(dist, "report.txt"), fmt.Sprintf(
		"good.inky would exit %d\nbad.inky would exit %d\n",
		exitCode(goodFailed), exitCode(badFailed),
	))
}
