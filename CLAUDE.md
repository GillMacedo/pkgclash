# pkgclash

Claude Code skill and Go CLI that finds which other Go package makes a package's tests fail when `go test ./...` runs several test binaries at the same time, and prints a two-package command that reproduces it.

## Architecture
`plugin/scripts/pkgclash.go` holds all the logic in one standard-library file, so `go run` needs no setup. `ParseLog` reads a saved `go test` log (plain, `-v`, `-json`) and `MatchLog` checks it against the packages found here; together they refuse cut-off, foreign, passing or failed-build logs. `listPackages` and `buildAll` run `go list` and `go test -c` once per package. `Runner.runOne` runs a test binary in its package directory and `ParseRun` refuses any run whose exit code disagrees with its output. `Check` runs the baseline alone, the rounds, and `explain`, which bisects the other packages. `plugin/skills/finding-go-test-packages-that-clash/SKILL.md` tells Claude when and how to run it. See `docs/architecture.md`.

## Commands
- `make test`: gofmt, vet, unit tests, and integration tests in `tests/`, which build throwaway modules, run the tool on them, on `examples/clinic` and on standard library packages, and run every `$ ` line in the README and check its output
- `make lint`: plugin and marketplace validation
- `make demo`: run the examples

## Conventions
- Standard library only. The tool runs `go` and the compiled test binaries, nothing else, and never uses the network.
- A log or module that can't be trusted exits 2 with "nothing was blamed or cleared" and prints nothing on standard output. Never report "No package failed" or exit 0 for it. Add every new kind of bad input to `tests/testdata/` and to `TestBadLogs`, `TestBadLogsAgainstRealModule` or `badModules`.
- A package that fails alone stops the run (exit 2). A blame needs: the package passed alone in every run, and failed together with the named packages.
- Files in `examples/logs/` and `tests/testdata/logs/` are real `go test` output. `examples/README.md` says what made each one.
- README examples are generated from real output. If output changes, update the README, or `TestReadmeExamples` fails.
- Code must build and pass tests on Go 1.22. Tests must not assume the host OS or architecture.

## Do and don't
- Do say which rounds were tried. A quiet run covers those rounds on this machine only.
- Don't call a module free of clashes.

## Definition of done
`make test` and `make lint` pass, and `ROADMAP.md`, the README and docs are updated when relevant.
