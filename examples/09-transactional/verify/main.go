// Smoke test for 09-transactional. See SUITE.md "09 — transactional
// (capstone)" for the required markers this checks. Runs the example TWICE
// as a subprocess (mirroring the 06-validate-gate pattern) so the second
// invocation observes a warm EmailRenderer cache, even on a clean checkout
// where the first-ever invocation (here or from cmd/runall) was a miss.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/foundation/inky-example-go/internal/support"
)

func runCapstone(exampleDir string) (int, string) {
	cmd := exec.Command("go", "run", exampleDir)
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
	dist := support.Dist(exampleDir, "09-transactional")
	failures := 0

	// EmailRenderer's cache-hit path returns an inky.BuildResult with an
	// empty Warnings slice unconditionally (see emailrenderer/emailrenderer.go)
	// — it never re-runs inky.Build on a hit, so it has no warnings to
	// report, not because the template is actually warning-clean. Asserting
	// "zero warnings" against a run that's all cache hits would therefore
	// pass even if the templates were full of warnings, as long as a prior
	// run had ever cached them. So: clear the cache first, run once COLD
	// and assert zero warnings from THAT run (the only run that actually
	// asks inky.Build to check), then run again and confirm the second run
	// is all cache hits.
	cacheDir := filepath.Join(exampleDir, "cache")
	cachedFiles, _ := filepath.Glob(filepath.Join(cacheDir, "*.json"))
	for _, f := range cachedFiles {
		os.Remove(f)
	}

	firstExit, firstOutput := runCapstone(exampleDir)
	secondExit, secondOutput := runCapstone(exampleDir)

	if firstExit != 0 || secondExit != 0 {
		fmt.Fprintf(os.Stderr, "09-transactional: example exited non-zero (first=%d, second=%d)\n%s\n", firstExit, secondExit, secondOutput)
		failures++
	}

	hitCount := strings.Count(secondOutput, "hit (served from cache)")
	if hitCount != 3 {
		fmt.Fprintf(os.Stderr, "09-transactional: expected 3 cache hits on the second invocation, found %d\n%s\n", hitCount, secondOutput)
		failures++
	}

	// Checked against the FIRST (cold) run's output, not the second (warm)
	// run — a warm run always reports zero warnings regardless of template
	// health (see the comment above), so it can't tell us anything about
	// whether the templates are actually warning-clean.
	totalWarningsRe := regexp.MustCompile(`total warnings:\s*(\d+)`)
	m := totalWarningsRe.FindStringSubmatch(firstOutput)
	if m == nil {
		fmt.Fprintf(os.Stderr, "09-transactional: could not find 'total warnings:' line in cold run output:\n%s\n", firstOutput)
		failures++
	} else if n, _ := strconv.Atoi(m[1]); n != 0 {
		fmt.Fprintf(os.Stderr, "09-transactional: expected zero warnings across all three templates on the cold run, output:\n%s\n", firstOutput)
		failures++
	}

	// Six output files: three emails, each .html + .txt.
	for _, name := range []string{"welcome", "receipt", "password-reset"} {
		for _, ext := range []string{"html", "txt"} {
			path := filepath.Join(dist, name+"."+ext)
			if _, err := os.Stat(path); err != nil {
				fmt.Fprintf(os.Stderr, "09-transactional: missing %s\n", path)
				failures++
			}
		}
	}

	// Receipt totals row: a "$"-amount inside the totals row specifically.
	receiptHTML, _ := os.ReadFile(filepath.Join(dist, "receipt.html"))
	totalsRowRe := regexp.MustCompile(`(?s)<tr class="totals-row"[^>]*>.*?</tr>`)
	dollarRe := regexp.MustCompile(`\$[0-9]`)
	rowMatch := totalsRowRe.FindString(string(receiptHTML))
	if rowMatch == "" || !dollarRe.MatchString(rowMatch) {
		fmt.Fprintln(os.Stderr, `09-transactional: expected a $-amount inside <tr class="totals-row">...</tr> in receipt.html`)
		failures++
	}

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("09-transactional: ok")
}
