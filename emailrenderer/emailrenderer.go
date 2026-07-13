// Package emailrenderer is a small production-shaped wrapper around
// inky.Build: one theme, one template directory, optional shell caching.
//
// This is a port of the reference suite's src/EmailRenderer.php — the
// class you'd adapt inside a CMS or app. See examples 09 (transactional
// set) and 10 (Twig/pongo2 integration, which mirrors this package's
// shell-caching idea by hand rather than calling it directly) for usage.
//
// The theme is linked per-render by splicing a `<link rel="stylesheet">`
// into the raw template source before it goes to inky.Build — see
// injectThemeLink for why that has to branch on the template's shape
// (layout-based vs. full-document vs. bare fragment).
package emailrenderer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/foundation/inky-go"
)

// EmailRenderer renders templates from a fixed template directory against
// a fixed theme, with optional on-disk shell caching keyed on
// template+theme+options.
type EmailRenderer struct {
	templateDir string
	themePath   string
	cacheDir    string // "" disables caching
}

// NewEmailRenderer constructs a renderer. cacheDir may be "" to disable
// caching entirely.
func NewEmailRenderer(templateDir, themePath, cacheDir string) *EmailRenderer {
	return &EmailRenderer{templateDir: templateDir, themePath: themePath, cacheDir: cacheDir}
}

// cacheEntry is the on-disk shape of a cached build — just enough to
// reconstruct an inky.BuildResult on a hit.
type cacheEntry struct {
	HTML string `json:"html"`
	Text string `json:"text"`
}

// Render builds one template. data is merged into the template (MiniJinja,
// Twig-compatible syntax) when non-empty. Warnings go to STDERR; failures
// return an error (inky-go's *inky.BuildError, with .Warnings attached, for
// pipeline failures).
//
// PlainText is always forced on (mirroring EmailRenderer.php's
// array_merge(['plain_text' => true], $options) default) — nothing in this
// suite ever needs it off, and inky.BuildOptions.PlainText is a plain bool
// rather than a pointer, so there is no third "caller didn't say" state to
// preserve the way PHP's array_merge could. Every other field on options,
// if given, passes through untouched.
//
// A cache HIT below returns an inky.BuildResult with an empty Warnings
// slice — it never re-runs inky.Build, so it has nothing to report.
// Warnings are only ever surfaced on the build that originally produced
// the cached entry; a warm run reporting zero warnings is not itself
// evidence that the template is warning-clean (see examples/09-transactional's
// own verify, which clears the cache first for exactly this reason).
func (r *EmailRenderer) Render(template string, data map[string]any, options *inky.BuildOptions) (inky.BuildResult, error) {
	sourceBytes, err := os.ReadFile(filepath.Join(r.templateDir, template))
	if err != nil {
		return inky.BuildResult{}, fmt.Errorf("template not found: %s", template)
	}

	href := r.relativeThemeHref()
	source := injectThemeLink(string(sourceBytes), href)

	var opts inky.BuildOptions
	if options != nil {
		opts = *options
	}
	opts.PlainText = true
	if len(data) > 0 {
		opts.Data = data
	}

	var cachePath string
	if r.cacheDir != "" {
		themeBytes, err := os.ReadFile(r.themePath)
		if err != nil {
			return inky.BuildResult{}, err
		}
		optsJSON, err := json.Marshal(opts)
		if err != nil {
			return inky.BuildResult{}, err
		}
		sum := sha256.Sum256([]byte(source + "|" + string(themeBytes) + "|" + string(optsJSON)))
		cachePath = filepath.Join(r.cacheDir, hex.EncodeToString(sum[:])+".json")
		if cached, err := os.ReadFile(cachePath); err == nil {
			var entry cacheEntry
			if err := json.Unmarshal(cached, &entry); err != nil {
				return inky.BuildResult{}, err
			}
			return inky.BuildResult{HTML: entry.HTML, Text: entry.Text, Warnings: nil}, nil
		}
	}

	result, err := inky.Build(source, r.templateDir, &opts)
	if err != nil {
		return inky.BuildResult{}, err
	}
	for _, w := range result.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}

	if cachePath != "" {
		if err := os.MkdirAll(r.cacheDir, 0o755); err != nil {
			return inky.BuildResult{}, err
		}
		entryJSON, err := json.Marshal(cacheEntry{HTML: result.HTML, Text: result.Text})
		if err != nil {
			return inky.BuildResult{}, err
		}
		if err := os.WriteFile(cachePath, entryJSON, 0o644); err != nil {
			return inky.BuildResult{}, err
		}
	}

	return result, nil
}

var layoutTagRe = regexp.MustCompile(`(?i)<layout\s[^>]*>`)

// injectThemeLink splices a `<link rel="stylesheet" href="...">` for the
// renderer's theme into the raw template source, before it is handed to
// inky.Build.
//
// This has to branch on the *shape* of the incoming template, because a
// naive strings.Replace(source, "</head>", ..., 1) silently does nothing
// on the most common shape in this suite: a layout-based template.
//
// Background: every real template here starts with `<layout src="...">`
// (see shared/layout.html and examples 09/10). inky-core's layout
// resolution finds that opening tag and keeps only the content AFTER it —
// anything textually before the tag in the source string is simply
// discarded, never making it into the resolved document. The `</head>` tag
// itself lives inside the *layout file*, not in the child template we're
// given here, so a child-template-only replace of `</head>` never finds a
// match: no error, no warning, just a compiled page with no theme.
//
// The fix relies on two things confirmed empirically against inky-core:
// (1) content placed immediately after the `<layout ...>` tag is exactly
// what flows into the layout's `<yield>` slot, so a `<link>` inserted there
// ends up in the final document; and (2) inky-core's SCSS extractor scans
// the *entire* layout-resolved document for `<link href="*.scss">` — the
// tag does NOT need to be inside `<head>` to be found, compiled, and
// stripped. So inserting right after the layout tag is both sufficient and
// safe.
//
// Three cases, in priority order:
//
//  1. Layout-based template (`<layout ...>` as the opening tag): insert
//     the link immediately after that tag's closing '>'. This is the
//     fixed case above.
//  2. Full-document template (no `<layout>`, but has a literal `</head>`):
//     insert the link just before `</head>`.
//  3. Bare fragment (neither of the above): prepend the link to the
//     source. The SCSS extractor finds and strips a leading `<link>` just
//     as well as one embedded deeper in the document.
func injectThemeLink(source, href string) string {
	link := fmt.Sprintf(`<link rel="stylesheet" href="%s">`, href)

	if loc := layoutTagRe.FindStringIndex(source); loc != nil {
		insertAt := loc[1]
		return source[:insertAt] + "\n" + link + source[insertAt:]
	}

	if strings.Contains(source, "</head>") {
		return strings.Replace(source, "</head>", link+"\n</head>", 1)
	}

	return link + "\n" + source
}

// relativeThemeHref computes the href inky-core's base_path resolution
// expects: the theme path, relative to templateDir (verified in Task 1:
// the pipeline resolves hrefs relative to base_path).
//
// PHP's EmailRenderer.php hand-rolls a relativePath() string-splitting
// helper for this because PHP has no stdlib equivalent; Go's
// filepath.Rel does exactly this job (compute a relative path between two
// absolute paths, including "../" traversal when the theme lives outside
// templateDir, as in the 01-08 shared/ convention) and folds both of the
// PHP version's branches (theme-inside-templateDir vs. fallback traversal)
// into one call.
func (r *EmailRenderer) relativeThemeHref() string {
	dirReal, err := filepath.EvalSymlinks(r.templateDir)
	if err != nil {
		dirReal = r.templateDir
	}
	themeReal, err := filepath.EvalSymlinks(r.themePath)
	if err != nil {
		themeReal = r.themePath
	}
	rel, err := filepath.Rel(dirReal, themeReal)
	if err != nil {
		return themeReal
	}
	return filepath.ToSlash(rel)
}
