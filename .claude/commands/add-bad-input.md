Add a test for this input that pkgclash must refuse: $ARGUMENTS

1. Make the input from a real command run, not by hand: a log saved from `go test` goes in `tests/testdata/logs/`, other output in `tests/testdata/bad/`. A broken module goes in `badModules` in `tests/integration_test.go`.
2. Add a log to `TestBadLogs` in `plugin/scripts/pkgclash_test.go`; `TestBadLogsAgainstRealModule` picks up files in `tests/testdata/bad/` by itself. A module in `badModules` is run alone, with `-fail`, and with its own real `go test` log.
3. Run `make test`. It must exit 2 with nothing on standard output, with and without `-fail`. If it doesn't, fix the tool, and describe the input in `examples/README.md`.
