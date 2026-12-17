# 0002: Refuse anything that could produce a false all clear

**Decision:** a log that is cut off, from another module, from a failed build or a passing run, or missing a package that has tests here, exits 2. So does a module where a package doesn't build, fails or hangs alone, or whose test binary's exit code doesn't match its output, or where fewer than two packages run any test. Exit code 2 never comes with a report.

**Why:** earlier tools in this family passed their own tests and still reported a failed build or an unreadable report as all clear. Here, a quiet run on a module where one package's `TestMain` returns before `m.Run` would look exactly like a healthy module, and a JSON log cut between two packages looks complete.

**Cost:** a log must be saved whole, and `-pkgs` must match what CI ran. A module with one broken package has to leave it out with `-pkgs`.

**Alternatives:** explaining whatever failing packages a log names. A cut log can lose failing packages, and the result would look complete.
