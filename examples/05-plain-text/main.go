// 05 — plain-text
//
// Every transactional/marketing email should ship with a plain-text
// alternative for clients that prefer it (and for spam filters that
// penalize HTML-only mail). The PlainText option asks inky.Build to derive
// one from the same source, alongside the HTML.
package main

import (
	"fmt"
	"path/filepath"

	"github.com/foundation/inky-go"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir()
	dist := support.Dist(dir, "05-plain-text")

	source := support.ReadFile(filepath.Join(dir, "digest.inky"))

	result, err := inky.Build(source, dir, &inky.BuildOptions{PlainText: true})
	if err != nil {
		panic(err)
	}

	support.WriteFile(filepath.Join(dist, "digest.html"), result.HTML)
	// With PlainText enabled, result.Text holds the derived plain-text
	// version — the same content, tags and styling stripped, ready to be the
	// text/plain part of a multipart email (see cmd/send).
	support.WriteFile(filepath.Join(dist, "digest.txt"), result.Text)

	fmt.Printf("digest.html: %d bytes\n", len(result.HTML))
	fmt.Printf("digest.txt:  %d bytes\n", len(result.Text))
}
