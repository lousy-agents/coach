#!/usr/bin/env sh
set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ] || [ -z "$1" ]; then
  echo "usage: smoke-release-archive.sh <coach archive .tar.gz> [repository directory (default .)]" >&2
  exit 2
fi
archive="$1"
repository="${2:-.}"

fail() {
  echo "smoke-release-archive: $*" >&2
  exit 1
}

[ -f "$archive" ] || fail "archive not found: $archive"

unpacked="$(mktemp -d)"
trap 'rm -rf "$unpacked"' EXIT

tar -xzf "$archive" -C "$unpacked" || fail "could not extract $archive"

binary="$unpacked/coach"
[ -f "$binary" ] || fail "$archive holds no coach binary at its root"

status=0
version="$("$binary" --version 2>&1)" || status=$?
[ "$status" -eq 0 ] || fail "'coach --version' exited $status: $version"
[ -n "$version" ] || fail "'coach --version' printed nothing"
echo "smoke-release-archive: $archive reports: $version"

# A baseline scan of this repository prints thousands of lines; the job log keeps its first screen, and more of it when
# the scan fails.
scan_output="$unpacked/scan.out"
status=0
(cd "$repository" && "$binary" codesignal --baseline --fail-on-incomplete-coverage) >"$scan_output" 2>&1 || status=$?
if [ "$status" -ne 0 ]; then
  head -n 40 "$scan_output"
  fail "'coach codesignal --baseline --fail-on-incomplete-coverage' exited $status in $repository"
fi
head -n 8 "$scan_output"
echo "smoke-release-archive: baseline scan of $repository completed with complete coverage"
