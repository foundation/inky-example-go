// 09 — transactional (capstone)
//
// A realistic three-email transactional set for Northwind Coffee — welcome,
// receipt, password reset — built with emailrenderer.EmailRenderer
// instead of raw inky.Build calls. This is the shape a real app uses: one
// shared theme, one template directory, JSON data per email, and a
// build-shell cache so re-rendering the same email (e.g. a retried send)
// skips redoing the work.
//
// Run this program twice in a row to see the cache take effect on the
// second pass — cmd/runall (with -verify) already does, via its own
// invocation and this example's verify/main.go respectively.
package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/foundation/inky-example-go/emailrenderer"
	"github.com/foundation/inky-example-go/internal/support"
)

type emailJob struct {
	name     string
	template string
	data     string
}

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "09-transactional")
	cacheDir := filepath.Join(dir, "cache")

	// This emails/ dir is the convention: what you'd point Total CMS (or any
	// real CMS) at — one self-contained base_path, everything under it
	// root-relative (layouts/, themes/, includes/ — see emails/layouts/main.html
	// for the resolution rule), no traversal outside the tree at all. It's the
	// same base_path EmailRenderer's templateDir doubles as for inky.Build();
	// template filenames passed to Render() below are therefore bare
	// "....inky" names, relative to emails/ itself, not a "templates/" prefix.
	renderer := emailrenderer.NewEmailRenderer(
		filepath.Join(dir, "emails"),
		filepath.Join(dir, "emails", "themes", "northwind.scss"),
		cacheDir,
	)

	jobs := []emailJob{
		{"welcome", "welcome.inky", "data/welcome.json"},
		{"receipt", "receipt.inky", "data/receipt.json"},
		{"password-reset", "password-reset.inky", "data/password-reset.json"},
	}

	type row struct {
		name    string
		bytes   int
		warns   int
		cacheSt string
	}
	var summary []row
	totalWarnings := 0

	for _, job := range jobs {
		var data map[string]any
		raw := support.ReadFile(filepath.Join(dir, job.data))
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			panic(err)
		}

		// EmailRenderer doesn't report cache hit/miss directly, so detect it
		// from the outside: a cache HIT reads an existing file and writes
		// nothing new, so the cache directory's file count won't change.
		before := countCacheFiles(cacheDir)
		result, err := renderer.Render(job.template, data, nil)
		if err != nil {
			panic(err)
		}
		after := countCacheFiles(cacheDir)
		cacheStatus := "hit (served from cache)"
		if after > before {
			cacheStatus = "miss (built + cached)"
		}

		support.WriteFile(filepath.Join(dist, job.name+".html"), result.HTML)
		support.WriteFile(filepath.Join(dist, job.name+".txt"), result.Text)

		totalWarnings += len(result.Warnings)
		summary = append(summary, row{job.name, len(result.HTML) + len(result.Text), len(result.Warnings), cacheStatus})
	}

	fmt.Printf("%-18s%-10s%-10s%s\n", "Email", "Bytes", "Warnings", "Cache")
	for _, r := range summary {
		fmt.Printf("%-18s%-10d%-10d%s\n", r.name, r.bytes, r.warns, r.cacheSt)
	}

	fmt.Printf("\ntotal warnings: %d\n", totalWarnings)
}

func countCacheFiles(cacheDir string) int {
	matches, _ := filepath.Glob(filepath.Join(cacheDir, "*.json"))
	return len(matches)
}
