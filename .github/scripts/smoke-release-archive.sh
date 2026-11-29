#!/usr/bin/env sh
set -eu

if [ "$#" -ne 4 ] || [ -z "$1" ] || [ -z "$2" ] || [ -z "$3" ] || [ -z "$4" ]; then
  echo "usage: smoke-release-archive.sh <coach archive .tar.gz> <checksums.txt> <release smoke directory> <evidence file to write>" >&2
  exit 2
fi
archive="$1"
checksums="$2"
smoke="$3"
evidence="$4"
script_directory="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"

fail() {
  echo "smoke-release-archive: $*" >&2
  exit 1
}

echo "smoke-release-archive: runner image: ${ImageOS:-unknown} ${ImageVersion:-unknown}; arch: $(uname -m); $(git --version)"

[ -f "$archive" ] || fail "archive not found: $archive"
[ -f "$checksums" ] || fail "checksums file not found: $checksums"

name="$(basename "$archive")"
listed="$(awk -v name="$name" '$2 == name || $2 == "*" name { print $1 }' "$checksums")"
[ -n "$listed" ] || fail "$name is not listed in $checksums"
digest="$(sha256sum "$archive" | awk '{ print $1 }')"
[ "$digest" = "$listed" ] || fail "checksum of $name is $digest, but $checksums lists $listed"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

tar -xzf "$archive" -C "$work" || fail "could not extract $archive"
binary="$work/coach"
[ -f "$binary" ] || fail "$archive holds no coach binary at its root"

status=0
"$binary" --version >"$work/version.out" 2>"$work/version.err" || status=$?
[ "$status" -eq 0 ] || fail "'coach --version' exited $status: $(cat "$work/version.out") $(cat "$work/version.err")"
[ -s "$work/version.out" ] || fail "'coach --version' printed nothing on standard output"
# The bytes, not a command substitution's result, which would strip trailing newlines: one newline-terminated line.
version="$(head -n 1 "$work/version.out")"
[ -n "$version" ] || fail "'coach --version' printed a blank first line on standard output"
exact_bytes="$(printf '%s\n' "$version" | wc -c)"
[ "$(wc -c <"$work/version.out")" -eq "$exact_bytes" ] || fail "'coach --version' did not print exactly one newline-terminated line on standard output"
echo "smoke-release-archive: $name reports: $version"

expected_tree="$(jq -r '.tree' "$smoke/expected.json")"
expected_baseline="$(jq -r '.baseline.baseline_signals' "$smoke/expected.json")"
expected_introduced="$(jq -r '.diff.introduced_signals' "$smoke/expected.json")"
[ "$expected_baseline" -gt 0 ] || fail "expected baseline_signals must be greater than zero, got $expected_baseline"
[ "$expected_introduced" -gt 0 ] || fail "expected introduced_signals must be greater than zero, got $expected_introduced"

repository="$work/fixture"
built="$("$script_directory/build-smoke-fixture.sh" "$smoke" "$repository" 2>&1)" || fail "could not build the fixture repository: $built"
tree="$(printf '%s\n' "$built" | sed -n 's/^tree=//p')"
first_commit="$(printf '%s\n' "$built" | sed -n 's/^first_commit=//p')"
[ "$tree" = "$expected_tree" ] || fail "the fixture's tree is $tree, but $smoke/expected.json names $expected_tree"

# expect_equal <label> <actual> <expected>
expect_equal() {
  [ "$2" = "$3" ] || fail "$1 is $2, expected $3"
}

# scan <label> <expected jq path prefix> <arguments...>: runs the extracted binary in the fixture and leaves its report
# in $work/report.json.
scan() {
  label="$1"
  shift
  status=0
  (cd "$repository" && "$binary" codesignal "$@" --format json) >"$work/report.json" 2>"$work/report.err" || status=$?
  [ "$status" -eq 0 ] || fail "'coach codesignal $* --format json' exited $status: $(cat "$work/report.err")"
  jq -e '.summary' "$work/report.json" >/dev/null 2>&1 || fail "'coach codesignal $* --format json' did not report a JSON summary"
  echo "smoke-release-archive: $label scan reported: $(jq -c '.summary' "$work/report.json")"
}

summary() {
  jq -r --arg key "$1" --arg fallback "$2" '.summary[$key] // $fallback' "$work/report.json"
}

scan baseline --baseline
expect_equal baseline_signals "$(summary baseline_signals absent)" "$expected_baseline"
expect_equal files_unanalyzed "$(summary files_unanalyzed 0)" "$(jq -r '.baseline.files_unanalyzed' "$smoke/expected.json")"

scan diff --base "$first_commit"
for key in introduced_signals existing_signals resolved_signals unknown_signals; do
  expect_equal "$key" "$(summary "$key" absent)" "$(jq -r --arg key "$key" '.diff[$key]' "$smoke/expected.json")"
done

mkdir -p "$(dirname -- "$evidence")"
jq -n --arg archive "$name" --arg sha256 "$digest" --arg runner "${SMOKE_RUNNER:-}" \
  --arg run_id "${GITHUB_RUN_ID:-}" --arg attempt "${GITHUB_RUN_ATTEMPT:-}" \
  '{archive: $archive, sha256: $sha256, runner: $runner, run_id: $run_id, attempt: $attempt}' >"$evidence"
echo "smoke-release-archive: every assertion passed for $name ($digest); evidence written to $evidence"
