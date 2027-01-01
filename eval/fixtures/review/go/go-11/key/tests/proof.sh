#!/bin/sh
# Runs one hidden test. Exit 0: it passes. Exit 1: it fails. Anything else: it could not be run.
# usage: proof.sh <name> <package directory> [go test flags]
name=$1 package=$2
shift 2
work=$(mktemp -d) || exit 3
trap 'rm -rf "$work"' EXIT
root=$(pwd)
printf '{"Replace":{"%s/%s/zz_%s_test.go":"%s/tests/proofs/%s.txt"}}' "$root" "$package" "$name" "$root" "$name" >"$work/overlay.json"
go test -c "$@" -overlay "$work/overlay.json" -o "$work/proof" "./$package" || exit 3
cd "$package" || exit 3
# test2json on its own exits 1 for every failure, also for a crash.
{ "$work/proof" -test.paniconexit0 -test.v=test2json -test.run "^TestProof" -test.timeout 60s 2>&1; echo $? >"$work/status"; } | go tool test2json
exit "$(cat "$work/status" || echo 3)"
