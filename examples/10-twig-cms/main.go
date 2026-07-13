// 10 — twig-cms
//
// See the header comment in emails/newsletter.inky.pongo2 for the full
// CMS-integrator explanation of Order A vs. Order B, why <raw> is
// load-bearing here (not just defense-in-depth, as in 03-data-merge), why
// this port uses pongo2 (github.com/flosch/pongo2) instead of Go's
// text/template, and the escaping rationale, plus three narrower quirks
// found empirically while building the reference (PHP/Twig) version of
// this example. This file builds both orders against the same 3
// recipients, asserts recipient 1 comes out the same document either way
// (see the comment above that check for exactly what "the same" means and
// why), and times both paths.
//
// emails/ is this capstone's self-contained base_path — the same
// base-root convention as 09-transactional's EmailRenderer tree (one
// root, layouts/themes/includes underneath, everything root-relative, no
// traversal outside it — see emails/layouts/main.html for the resolution
// rule). Both inky.Build calls below pass emails/ as base_path.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/flosch/pongo2/v6"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func init() {
	// Trusted, already-authored template content, not user input, so
	// autoescape is off — matching how inky's own Data merge behaves (no
	// HTML escaping), and matching the reference suite's Twig
	// Environment(['autoescape' => false]). See newsletter.inky.pongo2's
	// header comment for the full rationale. pongo2.SetAutoescape is a
	// package-global switch (pongo2 has no per-Environment handle the way
	// Twig does); scoping it to this one process, which only ever uses
	// pongo2 for this example, keeps that global no broader than it needs
	// to be.
	pongo2.SetAutoescape(false)

	// Genuinely pongo2-only: inky's own Data merge (MiniJinja) has no
	// mechanism for user-registered filters. |upper in the template proves
	// ordinary pongo2/Jinja2-family syntax works; this filter proves real
	// extensibility that Data alone cannot reach.
	pongo2.RegisterFilter("loyalty_badge", loyaltyBadgeFilter)
}

func loyaltyBadgeFilter(in *pongo2.Value, _ *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	switch in.String() {
	case "gold":
		return pongo2.AsValue("Gold roaster"), nil
	case "silver":
		return pongo2.AsValue("Silver roaster"), nil
	default:
		return pongo2.AsValue("Roaster"), nil
	}
}

type product struct {
	Name  string
	Price string
}

type recipient struct {
	FirstName string
	Tier      string
}

func newsletterContext(r recipient, products []product) pongo2.Context {
	return pongo2.Context{
		"subscriber": map[string]any{"first_name": r.FirstName, "tier": r.Tier},
		"products":   products,
		"shop_url":   "https://northwindcoffee.example/shop",
	}
}

// collapseInsignificantTableWhitespace collapses runs of whitespace
// strictly between a closing '>' and the next '<' — the same whitespace
// inky-core's own break_long_lines comment calls out as safe to disturb
// ("Whitespace between table elements ... is ignored by email clients").
// Any real content or structural difference (attributes, text, tag order,
// row count) still fails the equality check below; only inter-tag padding
// is treated as insignificant, on inky's own authority. dist/ still holds
// the RAW, un-normalized output from both orders so the actual whitespace
// diff can be inspected directly.
var interTagWhitespace = regexp.MustCompile(`>\s+<`)

func collapseInsignificantTableWhitespace(html string) string {
	return interTagWhitespace.ReplaceAllString(html, "><")
}

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "10-twig-cms")
	emailsDir := filepath.Join(dir, "emails")

	// The template supplies the "$" as static text before the price variable.
	products := []product{
		{"Colombia Huila, 12oz", "17.00"},
		{"Guatemala Antigua, 12oz", "18.50"},
		{"Decaf House Blend, 12oz", "15.00"},
	}
	recipients := []recipient{
		{"Marcus", "gold"},
		{"Priya", "silver"},
		{"Devon", "bronze"},
	}

	rawSource := support.ReadFile(filepath.Join(emailsDir, "newsletter.inky.pongo2"))

	// InlineCSS: false in BOTH builds below is load-bearing, not cosmetic —
	// see newsletter.inky.pongo2's "CSS INLINING CONSTRAINT" section for why:
	// CSS inlining runs a second, separate HTML parse over inky's own
	// transform output, and at shell-build time the still-unexpanded loop is
	// not protected against that second parse the way it's protected
	// against the first.
	inlineCSSOff := false
	buildOptions := &inky.BuildOptions{InlineCSS: &inlineCSSOff}

	// --- Order A: pongo2 first, then a full inky build, once PER RECIPIENT ----
	startA := time.Now()
	orderATemplate, err := pongo2.FromString(rawSource)
	if err != nil {
		panic(err)
	}
	orderAOutputs := make([]string, len(recipients))
	for i, r := range recipients {
		rendered, err := orderATemplate.Execute(newsletterContext(r, products))
		if err != nil {
			panic(err)
		}
		built, err := inky.Build(rendered, emailsDir, buildOptions)
		if err != nil {
			panic(err)
		}
		orderAOutputs[i] = built.HTML
	}
	durationA := time.Since(startA)

	// --- Order B: inky ONCE (the shell), then pongo2 per recipient ------------
	startB := time.Now()
	// No Data option: pongo2's {{ }} and {% %} pass through untouched (same
	// no-op behavior as 03-data-merge without Data). The <raw>-wrapped loop
	// is the part that would otherwise be corrupted by HTML5 table
	// foster-parenting — see the header comment in newsletter.inky.pongo2.
	shell, err := inky.Build(rawSource, emailsDir, buildOptions)
	if err != nil {
		panic(err)
	}
	shellTemplate, err := pongo2.FromString(shell.HTML)
	if err != nil {
		panic(err)
	}
	orderBOutputs := make([]string, len(recipients))
	for i, r := range recipients {
		rendered, err := shellTemplate.Execute(newsletterContext(r, products))
		if err != nil {
			panic(err)
		}
		orderBOutputs[i] = rendered
	}
	durationB := time.Since(startB)

	for i := range recipients {
		n := i + 1
		support.WriteFile(filepath.Join(dist, fmt.Sprintf("order-a-%d.html", n)), orderAOutputs[i])
		support.WriteFile(filepath.Join(dist, fmt.Sprintf("order-b-%d.html", n)), orderBOutputs[i])
	}

	// The correctness claim: recipient 1 must be the same document either
	// way inky and pongo2 are ordered. See collapseInsignificantTableWhitespace's
	// doc comment for exactly what "the same" means here and why a raw byte
	// comparison doesn't hold (a genuine engine-level finding, not papered
	// over — see the report for full detail).
	normalizedA := collapseInsignificantTableWhitespace(orderAOutputs[0])
	normalizedB := collapseInsignificantTableWhitespace(orderBOutputs[0])
	identical := normalizedA == normalizedB
	result := "yes"
	if !identical {
		result = "NO — DIVERGENCE"
	}
	fmt.Printf("recipient 1 identical between orders (ignoring inter-tag whitespace): %s\n", result)
	if !identical {
		fmt.Fprintln(os.Stderr, "10-twig-cms: order-a-1.html and order-b-1.html diverged — see dist/10-twig-cms/ for a diff")
		os.Exit(1)
	}

	fmt.Printf("orderA: %.2f ms, orderB: %.2f ms (shell built once)\n",
		msFloat(durationA), msFloat(durationB))
}

func msFloat(d time.Duration) float64 {
	return float64(d.Nanoseconds()) / 1_000_000.0
}
