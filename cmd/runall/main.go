// runall runs every example in examples/*/main.go, in order, mirroring the
// PHP suite's build.php (`composer run examples` / `composer run verify`).
//
// Usage:
//
//	go run ./cmd/runall            # runs every example, writes dist/
//	go run ./cmd/runall -verify    # same, plus each example's verify/main.go
//
// Requires CGO_LDFLAGS and DYLD_LIBRARY_PATH set (see README) — every
// subprocess this program spawns via `go run` inherits them from this
// process's own environment, so they only need to be set once, on the
// invocation of `go run ./cmd/runall` itself.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	verify := flag.Bool("verify", false, "also run each example's verify/main.go")
	flag.Parse()

	repoRoot := repoRootDir()
	examplesDir := filepath.Join(repoRoot, "examples")

	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "runall: %v\n", err)
		os.Exit(1)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	failures := 0
	for _, name := range names {
		exampleDir := filepath.Join(examplesDir, name)
		if _, err := os.Stat(filepath.Join(exampleDir, "main.go")); err != nil {
			continue // not an example directory (e.g. stray file)
		}

		fmt.Printf("\n=== %s ===\n", name)
		exit := runGo(exampleDir)
		// 06-validate-gate demonstrates a failing gate on purpose; its
		// main.go manages its own exit codes for the no-args demo path
		// (which always exits 0 — see that example's header comment), but
		// we exempt it here too, belt-and-suspenders, exactly as build.php
		// does for the PHP suite.
		if exit != 0 && name != "06-validate-gate" {
			fmt.Fprintf(os.Stderr, "FAILED: %s (exit %d)\n", name, exit)
			failures++
			continue
		}

		if *verify {
			verifyDir := filepath.Join(exampleDir, "verify")
			if _, err := os.Stat(filepath.Join(verifyDir, "main.go")); err == nil {
				vexit := runGo(verifyDir)
				if vexit != 0 {
					fmt.Fprintf(os.Stderr, "VERIFY FAILED: %s\n", name)
					failures++
				}
			}
		}
	}

	if failures != 0 {
		os.Exit(1)
	}
}

// runGo runs `go run <dir>`, streaming its stdout/stderr straight through
// (the Go analogue of PHP's passthru), and returns its exit code.
func runGo(dir string) int {
	cmd := exec.Command("go", "run", dir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "runall: %v\n", err)
		return 1
	}
	return 0
}

func repoRootDir() string {
	dir := support.ExampleDir() // this file's own directory: cmd/runall
	return filepath.Dir(filepath.Dir(dir))
}
