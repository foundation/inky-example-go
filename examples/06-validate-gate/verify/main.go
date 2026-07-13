// Smoke test for 06-validate-gate. See SUITE.md "06 — validate-gate" for
// the required markers this checks. Runs the example as a subprocess with
// explicit argv paths so it observes the REAL gate exit codes — the
// no-args path is a demo only and always exits 0 (see main.go's header).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/foundation/inky-example-go/internal/support"
)

func runGate(exampleDir string, paths ...string) (int, string) {
	args := append([]string{"run", exampleDir}, paths...)
	cmd := exec.Command("go", args...)
	out, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			panic(err)
		}
	}
	return exitCode, string(out)
}

func main() {
	verifyDir := support.ExampleDir()
	exampleDir := filepath.Dir(verifyDir)
	failures := 0

	// bad.inky alone -> exit 1, with distinct rule ids present in the output.
	badExit, badOutput := runGate(exampleDir, filepath.Join(exampleDir, "bad.inky"))
	if badExit != 1 {
		fmt.Fprintf(os.Stderr, "06-validate-gate: expected exit 1 for bad.inky, got %d\n%s\n", badExit, badOutput)
		failures++
	}
	if !strings.Contains(badOutput, "button-no-href") {
		fmt.Fprintln(os.Stderr, "06-validate-gate: expected rule id 'button-no-href' in output")
		failures++
	}
	if !strings.Contains(badOutput, "missing-preheader") {
		fmt.Fprintln(os.Stderr, "06-validate-gate: expected rule id 'missing-preheader' in output")
		failures++
	}

	// good.inky alone -> exit 0.
	goodExit, goodOutput := runGate(exampleDir, filepath.Join(exampleDir, "good.inky"))
	if goodExit != 0 {
		fmt.Fprintf(os.Stderr, "06-validate-gate: expected exit 0 for good.inky, got %d\n%s\n", goodExit, goodOutput)
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("06-validate-gate: ok")
}
