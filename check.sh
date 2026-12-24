#!/bin/sh
# The project's check: Notturno runs it when a goal is closed (.notturno.json, "check"; internal/backlog/guard.go).
# go vet and the tests, with Go alone on any system. The tests of what only the server does are compiled on Linux
# only (internal/app/server_linux_test.go): CI, on Linux, runs them all. Packages that did not change come from Go's
# test cache.
set -e
cd "$(dirname "$0")"
GO=go
[ -x "$HOME/sdk/go/bin/go" ] && GO="$HOME/sdk/go/bin/go"
"$GO" vet ./...
"$GO" test ./... 2>&1 | grep -E -- '--- FAIL|^ok|^FAIL|_test.go:[0-9]+|panic:|^---' || true
"$GO" test ./... >/dev/null 2>&1
