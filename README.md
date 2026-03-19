# Inky Example: Go

A minimal example showing how to use the [Inky](https://github.com/foundation/inky) email framework from Go via the Go bindings.

> Requires Inky v2. See [installation instructions](https://github.com/foundation/inky).

## Prerequisites

- Go >= 1.21
- The `libinky` shared library (build from source: `cargo build -p inky-ffi --release`)

## Quick Start

```bash
go run cmd/build/main.go
```

## File Structure

```
src/emails/welcome.inky    Source template
data/welcome.json           Sample merge data
dist/                       Built output (generated)
cmd/build/main.go           Build command
cmd/send/main.go            Email sending example
```

## Building

`go run cmd/build/main.go` transforms the Inky template, generates a merged version with sample data, and creates a plain text version.

## Sending

Edit `cmd/send/main.go` with your SMTP credentials, then:

```bash
go run cmd/send/main.go
```

Uses Go's built-in `net/smtp`. See comments for ESP alternatives.

## Documentation

- [Getting Started](https://github.com/foundation/inky/blob/develop/docs/getting-started.md)
- [Component Reference](https://github.com/foundation/inky/blob/develop/docs/components.md)
- [Language Bindings](https://github.com/foundation/inky/blob/develop/docs/bindings.md)
