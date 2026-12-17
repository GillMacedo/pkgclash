# 0001: One standard-library Go file, run as a skill

**Decision:** all logic lives in `plugin/scripts/pkgclash.go`, with no dependencies, and Claude runs it with `go run`. No MCP server.

**Why:** anyone who has this problem already has Go. A skill with a script gives Claude everything it needs; an MCP server would add a binary to install and nothing an agent can't get from the command's output or `-json`.

**Cost:** one long file. Functions are kept separate and exported where tests use them.
