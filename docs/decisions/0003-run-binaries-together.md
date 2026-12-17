# 0003: Run prebuilt test binaries together, and bisect with repeats

**Decision:** build each package's test binary once with `go test -c`, and start the binaries directly in their package directories, several at once. A set of packages counts as clashing when the failing package fails in any of `-tries` runs with it.

**Why:** `go test` builds before it runs, so packages with different build times overlap by chance. Prebuilt binaries start together, which makes overlap, and so the clash, much more likely to repeat. Clashes depend on timing, so one quiet run proves little; repeats make bisecting reliable enough, and the final count ("failed 5 of 5 runs") shows how strong the evidence is.

**Cost:** many runs of the tests. Big modules need `-pkgs` or `-run`.
