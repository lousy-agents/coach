#!/bin/sh
# Runs the request's hidden tests. Exit 0: they pass. Exit 1: they fail. Anything else: they could not be run.
work=$(mktemp -d) || exit 3
trap 'rm -rf "$work"' EXIT
go test -c -o "$work/request" ./tests/request || exit 3
cd tests/request || exit 3
"$work/request" -test.timeout 100s
