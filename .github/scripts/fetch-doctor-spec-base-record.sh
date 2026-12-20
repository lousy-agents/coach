#!/usr/bin/env sh
# Writes the base branch's pkg/doctor/spec-digests.json to OUT, or an empty record when the base has none, so the
# doctor-spec-history task can check that a change keeps every released entry (AC-8.6).
#
# Usage: fetch-doctor-spec-base-record.sh REPO OUT
#   COACH_DOCTOR_SPEC_BASE_SHA  the base commit the CI event names (preferred; all zeros or empty means none)
#   COACH_DOCTOR_SPEC_BASE_REF  the base branch, used when no commit is named (default main)
#
# It fetches into a throwaway repository, so REPO's history, refs and FETCH_HEAD are left as they were.
set -eu

repo="$1"
out="$2"
record=pkg/doctor/spec-digests.json
base_sha="${COACH_DOCTOR_SPEC_BASE_SHA:-}"
base_ref="${COACH_DOCTOR_SPEC_BASE_REF:-main}"

if [ "$base_sha" = "0000000000000000000000000000000000000000" ]; then
  base_sha=""
fi

if [ -n "$base_sha" ]; then
  if ! printf '%s' "$base_sha" | grep -Eq '^[0-9a-f]{40}$'; then
    echo "fetch-doctor-spec-base-record: $base_sha is not a commit SHA" >&2
    exit 1
  fi
  target="$base_sha"
else
  if ! git check-ref-format --branch "$base_ref" >/dev/null 2>&1 || [ "${base_ref#-}" != "$base_ref" ]; then
    echo "fetch-doctor-spec-base-record: $base_ref is not a branch name" >&2
    exit 1
  fi
  target="refs/heads/$base_ref"
fi

remote="$(git -C "$repo" remote get-url origin)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
git -C "$work" init -q
git -C "$work" fetch -q --no-tags --depth=1 "$remote" -- "$target"

if git -C "$work" cat-file -e "FETCH_HEAD:$record" 2>/dev/null; then
  git -C "$work" show "FETCH_HEAD:$record" > "$out"
else
  printf '{"versions": []}\n' > "$out"
fi
