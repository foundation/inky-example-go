package main

// Example: sending the built email via SMTP.
//
// Uses Go's built-in net/smtp package.
// Configure SMTP settings below.
//
// For ESP-specific sending, consider:
//   - SendGrid: github.com/sendgrid/sendgrid-go
//   - Amazon SES: github.com/aws/aws-sdk-go-v2/service/ses
//   - Postmark: github.com/keighl/postmark

import (
	"fmt"
	"os"
)

func main() {
	html, err := os.ReadFile("dist/welcome-merged.html")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	text, err := os.ReadFile("dist/welcome.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Uncomment and configure to send:
	//
	// smtpHost := "smtp.example.com"
	// smtpPort := "587"
	// from := "noreply@example.com"
	// to := "alice@example.com"
	// auth := smtp.PlainAuth("", "your-username", "your-password", smtpHost)
	//
	// msg := "From: " + from + "\r\n" +
	//     "To: " + to + "\r\n" +
	//     "Subject: Welcome!\r\n" +
	//     "MIME-Version: 1.0\r\n" +
	//     "Content-Type: multipart/alternative; boundary=boundary\r\n\r\n" +
	//     "--boundary\r\nContent-Type: text/plain\r\n\r\n" + string(text) +
	//     "\r\n--boundary\r\nContent-Type: text/html\r\n\r\n" + string(html) +
	//     "\r\n--boundary--"
	//
	// err = smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, []byte(msg))

	fmt.Println("SMTP config not set — edit cmd/send/main.go with your credentials.")
	fmt.Printf("HTML length: %d bytes\n", len(html))
	fmt.Printf("Text length: %d bytes\n", len(text))
}
