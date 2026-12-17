# Examples

- `clinic/`: a made-up module. `billing` and `booking` both start a stub server on port 47613; `booking` holds it for its whole run and `billing` binds 400 ms after starting, so `billing` fails when they overlap. `export` and `reports` both create `../export-work` (the directory `examples/export-work`), with `reports` 400 ms later. `patients` uses `httptest.NewServer` and `t.TempDir()` and stays quiet next to anything. `money` has no tests.
- `logs/clinic.txt` and `logs/clinic.json`: real output of `go test -count=1 ./...` and `go test -count=1 -json ./...` in `clinic/`, Go 1.27.4 on linux/arm64, 2026-12-17.

Test data in `../tests/testdata/logs/`, all real output of the same module on the same day:

- `clinic-verbose.txt`: `go test -count=1 -v ./...`. `clinic-go122.json`: `go test -count=1 -json ./...` with Go 1.22.12.
- `build-failed.txt`, `build-failed.json`, `build-failed-go122.json`: the same commands (with `2>&1`) after adding a file to `billing` that doesn't compile.
- `setup-failed.txt`, `setup-failed.json`: after adding a test file to `reports` that imports a package that doesn't exist.
- `passed.txt`, `passed.json`: `go test ./booking ./export ./patients ./money`.
- `other-module.txt`: a run of a different small module.

`../tests/testdata/bad/` holds other input that must be refused: empty and blank files, random bytes, prose, the clinic log in UTF-16, `go vet` output of the broken build, and `clinic.json` with line 6 cut short.
