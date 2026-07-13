// 03 — data-merge
//
// Merging JSON data into a template: plain variables ({{ customer.name }}),
// a conditional ({% if gift %}), and a loop over line items. The loop lives
// inside a real HTML <table> for the line items, so it's wrapped in <raw>
// — see the comment in order.inky for why that's optional defense-in-depth
// here (contrast with 10-twig-cms, where the same tag is load-bearing).
package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "03-data-merge")

	source := support.ReadFile(filepath.Join(dir, "order.inky"))
	data := json.RawMessage(support.ReadFile(filepath.Join(dir, "data.json")))

	// The Data option turns on MiniJinja merging; without it {{ }} / {% %}
	// pass through untouched (useful when an ESP does its own merging).
	result, err := inky.Build(source, dir, &inky.BuildOptions{Data: data})
	if err != nil {
		panic(err)
	}

	support.WriteFile(filepath.Join(dist, "order.html"), result.HTML)
	support.PrintWarnings(result.Warnings)

	fmt.Printf("order.html: %d bytes\n", len(result.HTML))
}
