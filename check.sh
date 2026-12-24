#!/bin/sh
# The project's check: Notturno runs it when a goal is closed (.notturno.json, "check"; internal/backlog/guard.go).
# go vet and the whole test suite, on Linux: there directly, elsewhere in a Linux container (the service runs only on
# Linux, and some tests of internal/app need tmux and Unix sockets).
set -e
cd "$(dirname "$0")"
if [ "$(uname)" = Linux ]; then
	GO=go
	[ -x "$HOME/sdk/go/bin/go" ] && GO="$HOME/sdk/go/bin/go"
	"$GO" vet ./...
	"$GO" test -count=1 ./... 2>&1 | grep -E -- '--- FAIL|^ok|^FAIL|_test.go:[0-9]+|panic:' || true
	"$GO" test -count=1 ./... >/dev/null 2>&1
else
	command -v docker >/dev/null || { echo "check.sh: outside Linux the suite runs in a container: docker is needed"; exit 1; }
	trap 'git checkout -- go.sum 2>/dev/null || true' EXIT
	docker run --rm -v "$PWD":/src -v "$(go env GOMODCACHE)":/go/pkg/mod -e GOPROXY=off -e GOFLAGS=-mod=mod -w /src golang:1.26 sh -c '
		git config --global --add safe.directory "*"; git config --global user.email t@t; git config --global user.name t
		(apt-get update -qq >/dev/null 2>&1 && apt-get install -y -qq tmux >/dev/null 2>&1)
		go vet ./... || exit 1
		go test -count=1 ./... > /tmp/out 2>&1; rc=$?
		grep -E -- "--- FAIL|^ok|^FAIL|_test.go:[0-9]+|panic:" /tmp/out
		exit $rc'
fi
