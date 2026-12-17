# Security

Report vulnerabilities through [GitHub's private vulnerability reporting](https://github.com/GillMacedo/pkgclash/security/advisories/new), not in a public issue.

`pkgclash` builds and runs the tests of the packages you point it at, many times and several at once, the same as `go test ./...` would. Only run it on code you trust. A wrong blame or a missed clash is a normal bug. A case where it reads a log or runs something you didn't ask for is a security issue, so report that privately. It doesn't use the network itself; your tests might.
