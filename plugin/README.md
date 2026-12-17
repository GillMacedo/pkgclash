# pkgclash plugin

This plugin adds the `finding-go-test-packages-that-clash` skill to Claude Code. When a Go package's tests pass alone but fail under `go test ./...` or in CI, and pass with `-p 1`, Claude runs the bundled `scripts/pkgclash.go` with `go run`. It runs each package alone, runs them together (or reads the CI log), bisects the other packages to the one that makes the failure happen, confirms it, and prints a two-package command that reproduces it. It needs Go 1.22 or newer and runs the module's tests. See the repository README for examples and limits.

Install it with `claude plugin marketplace add GillMacedo/pkgclash` and then `claude plugin install pkgclash@pkgclash-marketplace`.
