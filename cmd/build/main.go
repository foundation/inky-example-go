package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/foundation/inky-go"
)

func main() {
	template, err := os.ReadFile("src/emails/welcome.inky")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	os.MkdirAll("dist", 0755)

	// Build without data merge (template tags pass through)
	html := inky.TransformInline(string(template))
	os.WriteFile("dist/welcome.html", []byte(html), 0644)
	fmt.Println("built dist/welcome.html")

	// Build with data merge
	data, err := os.ReadFile("data/welcome.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading data: %v\n", err)
		os.Exit(1)
	}
	merged := inky.TransformWithData(string(template), string(data))
	os.WriteFile("dist/welcome-merged.html", []byte(merged), 0644)
	fmt.Println("built dist/welcome-merged.html")

	// Generate plain text
	text := inky.ToPlainText(merged)
	os.WriteFile("dist/welcome.txt", []byte(text), 0644)
	fmt.Println("built dist/welcome.txt")

	// Validate
	diagnosticsJSON := inky.Validate(string(template))
	var diagnostics []struct {
		Severity string `json:"severity"`
		Rule     string `json:"rule"`
		Message  string `json:"message"`
	}
	json.Unmarshal([]byte(diagnosticsJSON), &diagnostics)

	if len(diagnostics) > 0 {
		fmt.Println("\nvalidation warnings:")
		for _, d := range diagnostics {
			fmt.Printf("  [%s] %s: %s\n", d.Severity, d.Rule, d.Message)
		}
	} else {
		fmt.Println("\nno validation issues found")
	}
}
