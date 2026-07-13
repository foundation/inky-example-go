// Package support provides the tiny bit of shared plumbing every example's
// main.go needs — the Go analogue of the PHP suite's bootstrap.php.
//
// PHP's bootstrap.php works because every run.php can rely on __DIR__: PHP
// resolves it to the *calling source file's* own directory regardless of
// the process's current working directory. Go has no __DIR__, but
// runtime.Caller(0) gives the same guarantee — the absolute path of the
// .go file that called it — so ExampleDir() below reproduces the same
// property: every example resolves its own paths (and the base_path it
// hands to inky.Build) independent of where `go run` happens to be invoked
// from.
package support

import (
	"os"
	"path/filepath"
	"runtime"
)

// ExampleDir returns the absolute directory of the calling source file.
// Call it directly from an example's main() — e.g.:
//
//	dir := support.ExampleDir()
//
// — never from a helper one frame removed, since it inspects its
// immediate caller's location (runtime.Caller(1)).
func ExampleDir() string {
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		panic("support.ExampleDir: runtime.Caller failed")
	}
	return filepath.Dir(file)
}

// Dist returns dist/<name> at the repo root — sibling of examples/ and
// shared/, two directories up from an examples/NN-name/ directory — and
// creates it if it doesn't exist yet. Mirrors bootstrap.php's
// inky_example().
func Dist(exampleDir, name string) string {
	repoRoot := filepath.Dir(filepath.Dir(exampleDir))
	dir := filepath.Join(repoRoot, "dist", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	return dir
}

// ReadFile reads a file and panics on error — every example here is a
// tutorial script, not a library, so a hard failure with a Go panic/stack
// trace is more useful than plumbing an error return through main().
func ReadFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// WriteFile writes a file and panics on error (see ReadFile).
func WriteFile(path, contents string) {
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		panic(err)
	}
}

// PrintWarnings writes each warning to stderr, prefixed like the PHP
// examples' `fwrite(STDERR, "warning: {$warning}\n")`.
func PrintWarnings(warnings []string) {
	for _, w := range warnings {
		os.Stderr.WriteString("warning: " + w + "\n")
	}
}
