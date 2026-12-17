# Changelog

All notable changes are documented here, in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. This project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-17
### Added
- Finds the other Go package whose tests make a package's tests fail when `go test ./...` runs their test binaries at the same time, by bisecting the other packages, and confirms the pair with repeated runs
- Two ways to find the failing packages: rounds of running every package together, `-p` at a time, or a saved `go test` log (plain, `-v` or `-json`)
- Shows the failing tests and failure lines, a hint for common shared resources (fixed ports, fixed paths, SQLite files), and a two-package `go test` command that reproduces the clash
- Stops when a package starts failing alone after running with others, because a run left state behind
- Refuses failed-build, cut-off, foreign, passing and empty logs, and modules where a package doesn't build, fails or hangs alone, or whose test binary's exit code disagrees with its output, with exit code 2
- `-fail`, `-json`, `-pkgs`, `-run`, `-race`, `-tags`, `-timeout`, `-p`, `-rounds`, `-repeat`, `-tries` and `-max` options
- Claude Code plugin with the `finding-go-test-packages-that-clash` skill
