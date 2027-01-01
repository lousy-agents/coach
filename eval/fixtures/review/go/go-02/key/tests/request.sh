#!/bin/sh
# Runs the request's hidden tests. Exit 0: they pass. Exit 1: they fail. Anything else: they could not be run.
work=$(mktemp -d) || exit 3
trap 'rm -rf "$work"' EXIT
go test -c -o "$work/request" ./tests/request || exit 3
cd tests/request || exit 3
# test2json on its own exits 1 for every failure, also for a crash.
{ "$work/request" -test.paniconexit0 -test.v=test2json -test.timeout 100s 2>&1; echo $? >"$work/status"; } | go tool test2json
exit "$(cat "$work/status" || echo 3)"
