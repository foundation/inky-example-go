// Port of tests/email_renderer_test.php (inky-example-php) to Go's
// standard testing package.
//
// templateDir (== base_path passed to inky.Build) must sit exactly two
// directories below the repo root, the same depth as examples/NN-name/,
// because shared/layout.html's own includes (e.g.
// "../../shared/includes/header.html") — and sample.inky's own
// `<layout src="../../shared/layout.html">` — resolve against that
// original base_path, not against the file's own directory (see SUITE.md
// "Runtime requirements", in the inky-example-php reference repo).
// testdata/fixtures (testdata, fixtures) is that depth; the actual
// template files live one level deeper, in fixtures/templates/, so every
// Render() call below passes a "templates/..." relative filename.
package emailrenderer

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/foundation/inky-go"
)

func testDirs(t *testing.T) (templateDir, themePath string) {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repoRoot := filepath.Dir(filepath.Dir(thisFile))
	templateDir = filepath.Join(repoRoot, "testdata", "fixtures")
	themePath = filepath.Join(templateDir, "theme.scss")
	return
}

// 1. Basic render: layout-based template (the real architecture) — the
// regression pin: sample.inky starts with `<layout src="...">`, exactly
// like every real template in this suite. It has NO literal `</head>` of
// its own — that tag only exists inside the layout file, which the child
// never sees directly. A naive strings.Replace(source, "</head>", ...)
// against the CHILD template source (before the layout is resolved) would
// silently match nothing on this shape, and the theme would never compile
// in — this assertion (the compiled color #123abc) catches that
// regression.
func TestRenderLayoutBased(t *testing.T) {
	templateDir, themePath := testDirs(t)
	r := NewEmailRenderer(templateDir, themePath, "")

	result, err := r.Render("templates/sample.inky", map[string]any{"name": "Ada"}, &inky.BuildOptions{
		InlineCSS:    boolPtr(true),
		FrameworkCSS: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result.HTML, "<html") {
		t.Error("expected html to contain the layout document (<html)")
	}
	if !strings.Contains(result.HTML, "Ada") {
		t.Error("expected html to contain merged data value")
	}
	if !strings.Contains(result.HTML, "123abc") {
		t.Error("expected html to contain compiled theme color (#123abc)")
	}
	if strings.Contains(result.HTML, "<link") {
		t.Error("expected no literal <link> tag to survive (extractor should have stripped it)")
	}
	if len(result.Warnings) != 0 {
		t.Errorf("expected no warnings for a clean template, got %v", result.Warnings)
	}
}

// 1b. Basic render: full-document template (no <layout>, has <head>) —
// keeps the OTHER injectThemeLink branch covered: a template that is
// already a complete document with a literal </head> should still get the
// theme link spliced in before it (the pre-existing, still-correct path).
func TestRenderNoLayout(t *testing.T) {
	templateDir, themePath := testDirs(t)
	r := NewEmailRenderer(templateDir, themePath, "")

	result, err := r.Render("templates/no-layout.inky", map[string]any{"name": "Ada"}, &inky.BuildOptions{
		InlineCSS:    boolPtr(true),
		FrameworkCSS: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result.HTML, "Ada") {
		t.Error("expected no-layout html to contain merged data value")
	}
	if !strings.Contains(result.HTML, "123abc") {
		t.Error("expected no-layout html to contain compiled theme color (#123abc)")
	}
	if strings.Contains(result.HTML, "<link") {
		t.Error("expected no-layout html to have no literal <link> tag surviving")
	}
}

// 2. Cache path: second render hits the cache.
func TestRenderCacheHit(t *testing.T) {
	templateDir, themePath := testDirs(t)
	cacheDir := filepath.Join(t.TempDir(), "cache")
	r := NewEmailRenderer(templateDir, themePath, cacheDir)

	opts := &inky.BuildOptions{InlineCSS: boolPtr(true), FrameworkCSS: boolPtr(true)}
	data := map[string]any{"name": "Ada"}

	first, err := r.Render("templates/sample.inky", data, opts)
	if err != nil {
		t.Fatalf("first Render failed: %v", err)
	}

	cacheFiles, _ := filepath.Glob(filepath.Join(cacheDir, "*.json"))
	if len(cacheFiles) != 1 {
		t.Fatalf("expected exactly one cache file written after first render, got %d", len(cacheFiles))
	}

	// Back-date the cache file so a rewrite (i.e. a cache miss) would be detectable.
	old := time.Now().Add(-100 * time.Second)
	if err := os.Chtimes(cacheFiles[0], old, old); err != nil {
		t.Fatal(err)
	}
	infoBefore, err := os.Stat(cacheFiles[0])
	if err != nil {
		t.Fatal(err)
	}

	second, err := r.Render("templates/sample.inky", data, opts)
	if err != nil {
		t.Fatalf("second Render failed: %v", err)
	}
	infoAfter, err := os.Stat(cacheFiles[0])
	if err != nil {
		t.Fatal(err)
	}

	if second.HTML != first.HTML {
		t.Error("expected second render to return the same html as the first (from cache)")
	}
	if !infoBefore.ModTime().Equal(infoAfter.ModTime()) {
		t.Error("expected the cache file to not be rewritten on the second render (cache hit)")
	}
	if len(second.Warnings) != 0 {
		t.Error("expected a cache hit to report zero warnings")
	}
	cacheFilesAfter, _ := filepath.Glob(filepath.Join(cacheDir, "*.json"))
	if len(cacheFilesAfter) != 1 {
		t.Errorf("expected still exactly one cache file after second render, got %d", len(cacheFilesAfter))
	}
}

// 3. Failure path: missing include returns an error.
func TestRenderMissingInclude(t *testing.T) {
	templateDir, themePath := testDirs(t)
	r := NewEmailRenderer(templateDir, themePath, "")

	_, err := r.Render("templates/broken.inky", nil, nil)
	if err == nil {
		t.Fatal("expected an error for a missing include")
	}
	var buildErr *inky.BuildError
	if errors.As(err, &buildErr) {
		if buildErr.Warnings == nil {
			// A nil (as opposed to non-nil-but-empty) Warnings slice is
			// still a valid "warnings array", matching PHP's is_array()
			// check — inky-go simply doesn't guarantee non-nil.
			t.Log("BuildError.Warnings is nil, not empty — acceptable, but noting it")
		}
	} else {
		t.Errorf("expected error to be an *inky.BuildError, got %T: %v", err, err)
	}
}

func boolPtr(b bool) *bool { return &b }
