// send is the example 05's send equivalent: sending the digest email via
// SMTP, using Go's net/smtp. Mirrors the PHP suite's send.php (repo root).
//
// Run `go run ./cmd/runall` first (or at least
// `go run ./examples/05-plain-text`) so dist/05-plain-text/digest.html and
// digest.txt exist.
//
// Alternatives to net/smtp for real sends:
//   - SendGrid: github.com/sendgrid/sendgrid-go
//   - Amazon SES: github.com/aws/aws-sdk-go-v2/service/ses
//   - Postmark: github.com/keighl/postmark
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/foundation/inky-example-go/internal/support"
)

func main() {
	dir := support.ExampleDir() // cmd/send
	repoRoot := filepath.Dir(filepath.Dir(dir))
	htmlPath := filepath.Join(repoRoot, "dist", "05-plain-text", "digest.html")
	textPath := filepath.Join(repoRoot, "dist", "05-plain-text", "digest.txt")

	htmlBytes, err1 := os.ReadFile(htmlPath)
	textBytes, err2 := os.ReadFile(textPath)
	if err1 != nil || err2 != nil {
		fmt.Fprintln(os.Stderr, "Missing dist/05-plain-text/digest.{html,txt} — run `go run ./cmd/runall` first.")
		os.Exit(1)
	}
	html, text := string(htmlBytes), string(textBytes)

	// Uncomment and configure to send via net/smtp:
	//
	// smtpHost := "smtp.example.com"
	// smtpPort := "587"
	// from := "digest@northwindcoffee.example"
	// to := "subscriber@example.com"
	// auth := smtp.PlainAuth("", "your-username", "your-password", smtpHost)
	//
	// msg := "From: " + from + "\r\n" +
	//     "To: " + to + "\r\n" +
	//     "Subject: This week at Northwind Coffee\r\n" +
	//     "MIME-Version: 1.0\r\n" +
	//     "Content-Type: multipart/alternative; boundary=boundary\r\n\r\n" +
	//     "--boundary\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + text +
	//     "\r\n--boundary\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" + html +
	//     "\r\n--boundary--"
	//
	// err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, []byte(msg))

	// What the commented-out net/smtp call above builds under the hood,
	// spelled out by hand: a multipart/alternative message with the
	// plain-text part first (least capable first) and the HTML part second,
	// joined by a MIME boundary.
	boundary := "nwc-" + randomHex(16)
	message := "From: Northwind Coffee <digest@northwindcoffee.example>\r\n" +
		"To: subscriber@example.com\r\n" +
		"Subject: This week at Northwind Coffee\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n" +
		"\r\n" +
		"--" + boundary + "\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"\r\n" +
		text + "\r\n" +
		"--" + boundary + "\r\n" +
		"Content-Type: text/html; charset=utf-8\r\n" +
		"\r\n" +
		html + "\r\n" +
		"--" + boundary + "--\r\n"

	fmt.Println("SMTP config not set — edit cmd/send/main.go with your credentials.")
	fmt.Printf("HTML part:      %d bytes\n", len(html))
	fmt.Printf("Text part:      %d bytes\n", len(text))
	fmt.Printf("Multipart total: %d bytes\n", len(message))
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
