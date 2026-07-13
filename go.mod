module github.com/foundation/inky-example-go

go 1.25.6

require (
	github.com/flosch/pongo2/v6 v6.1.0
	github.com/foundation/inky-go v0.0.0-00010101000000-000000000000
)

// Local path dependency — mirrors the PHP suite's Composer path repository
// (see SUITE.md "Runtime requirements" §1). Go's replace directive is the
// equivalent local-path mechanism; unlike Composer's symlinked path repo,
// it needed no dylib-lookup workaround at all: inky-go's cgo LDFLAGS are
// resolved at build time via the CGO_LDFLAGS env var (see README), not by
// walking a relative path from the package's own source location, so there
// is no __DIR__/symlink-resolution question to re-verify here. The pseudo-
// version above is the standard placeholder Go uses for a require entry
// that's fully satisfied by a replace directive.
replace github.com/foundation/inky-go => /Users/joeworkman/Developer/inky-go
