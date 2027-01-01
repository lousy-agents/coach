#!/usr/bin/env sh
# Writes the files of the commit that noshow's speed is compared with to OUT, a new folder (#1376).
#
# Usage: fetch-noshow-latency-base.sh REPO OUT
#   COACH_NOSHOW_LATENCY_BASE  the commit to compare with; without it:
#     in GitHub Actions, the commit before the one that is checked: main for a pull request, whose merge commit
#     is checked out, and the commit ahead in the merge queue or on main
#     elsewhere, the commit where the branch left origin/main
#
# A shallow clone does not hold the commit, so it is then fetched into a throwaway repository. REPO's history, refs and
# FETCH_HEAD are left as they were.
set -eu

repo="$1"
out="$2"
# A git hook gets GIT_DIR and the like, which would send every command below to the clone that the hook belongs to.
# shellcheck disable=SC2046 # one name to a word
unset $(git rev-parse --local-env-vars)
base="${COACH_NOSHOW_LATENCY_BASE:-}"

if [ -z "$base" ] && [ "${GITHUB_ACTIONS:-}" = "true" ]; then
  # The commit object names its parents even where a shallow clone hides them from rev-parse.
  base="$(git -C "$repo" cat-file commit HEAD | sed -n -e '/^$/q' -e 's/^parent //p' | head -n 1)"
  if [ -z "$base" ]; then
    echo "fetch-noshow-latency-base: there is no commit before HEAD to compare with" >&2
    exit 1
  fi
elif [ -z "$base" ]; then
  if ! base="$(git -C "$repo" merge-base HEAD refs/remotes/origin/main)"; then
    echo "fetch-noshow-latency-base: this clone does not hold the commit where the branch left origin/main." >&2
    echo "Fetch origin/main with its history, or set COACH_NOSHOW_LATENCY_BASE to the full SHA of a commit to compare with." >&2
    exit 1
  fi
fi

if ! printf '%s' "$base" | grep -Eq '^[0-9a-f]{40}$'; then
  echo "fetch-noshow-latency-base: $base is not a commit SHA" >&2
  exit 1
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
from="$repo"
if ! git -C "$repo" cat-file -e "$base^{tree}" 2>/dev/null; then
  remote="$(git -C "$repo" remote get-url origin)"
  from="$work/repository"
  git init -q "$from"
  git -C "$from" fetch -q --no-tags --depth=1 "$remote" -- "$base"
fi

mkdir -p "$out"
git -C "$from" archive --format=tar --output="$work/base.tar" "$base"
tar -xf "$work/base.tar" -C "$out"
# Only a commit from before the package was renamed has pkg/doctor. Without this, the timing code would find no package
# there to compare with. Remove it once every commit that is compared has pkg/noshow.
if [ -d "$out/pkg/doctor" ] && [ ! -d "$out/pkg/noshow" ]; then
  mv "$out/pkg/doctor" "$out/pkg/noshow"
  find "$out/pkg/noshow" -type f \( -name '*.go' -o -name '*.json' \) -exec sed -i.bak -e 's/doctor/noshow/g' -e 's/Doctor/Noshow/g' {} +
  find "$out/pkg/noshow" -name '*.bak' -exec rm -f {} +
fi
echo "noshow's speed is compared with $base"
