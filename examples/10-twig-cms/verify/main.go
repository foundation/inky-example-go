// Smoke test for 10-twig-cms. See SUITE.md "10 — twig-cms" for the
// required markers this checks.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	verifyDir := support.ExampleDir()
	exampleDir := filepath.Dir(verifyDir)
	dist := support.Dist(exampleDir, "10-twig-cms")
	failures := 0

	cmd := exec.Command("go", "run", exampleDir)
	outBytes, err := cmd.CombinedOutput()
	output := string(outBytes)
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			panic(err)
		}
	}

	if exitCode != 0 {
		fmt.Fprintf(os.Stderr, "10-twig-cms: example exited %d\n%s\n", exitCode, output)
		failures++
	}

	// All six outputs exist.
	for _, order := range []string{"a", "b"} {
		for n := 1; n <= 3; n++ {
			path := filepath.Join(dist, fmt.Sprintf("order-%s-%d.html", order, n))
			if _, err := os.Stat(path); err != nil {
				fmt.Fprintf(os.Stderr, "10-twig-cms: missing %s\n", path)
				failures++
			}
		}
	}

	// Recipient 1: the correctness claim. Compared with insignificant
	// inter-tag whitespace normalized (">\s+<" -> "><") — the same
	// whitespace inky-core's own break_long_lines comment calls out as not
	// affecting rendering. See main.go's own comment above this same check
	// for the full explanation of why a raw byte comparison doesn't hold
	// and what the normalization does (and does not) paper over.
	normalize := regexp.MustCompile(`>\s+<`)
	a1, errA := os.ReadFile(filepath.Join(dist, "order-a-1.html"))
	b1, errB := os.ReadFile(filepath.Join(dist, "order-b-1.html"))
	if errA != nil || errB != nil || normalize.ReplaceAllString(string(a1), "><") != normalize.ReplaceAllString(string(b1), "><") {
		fmt.Fprintln(os.Stderr, "10-twig-cms: order-a-1.html and order-b-1.html are not equal (ignoring inter-tag whitespace)")
		failures++
	}

	// Timing lines printed.
	timingRe := regexp.MustCompile(`orderA:\s*[\d.]+\s*ms,\s*orderB:\s*[\d.]+\s*ms \(shell built once\)`)
	if !timingRe.MatchString(output) {
		fmt.Fprintf(os.Stderr, "10-twig-cms: expected an 'orderA: X ms, orderB: Y ms (shell built once)' line, got:\n%s\n", output)
		failures++
	}

	// No un-rendered pongo2 syntax in any final output.
	matches, _ := filepath.Glob(filepath.Join(dist, "order-*.html"))
	for _, path := range matches {
		html, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if strings.Contains(string(html), "{{") {
			fmt.Fprintf(os.Stderr, "10-twig-cms: found un-rendered '{{' in %s\n", filepath.Base(path))
			failures++
		}
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("10-twig-cms: ok")
}
