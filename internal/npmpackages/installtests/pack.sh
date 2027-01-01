#!/usr/bin/env bash
# Builds coach's release archives under a version that no release uses, and packs them for npm. Needs GoReleaser.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: pack.sh <empty folder for the six tarballs>" >&2
  exit 2
fi
root="$(cd "$(dirname -- "$0")/../../.." && pwd)"
# The g keeps a commit of digits alone from being a number with a leading zero, which is no valid version.
tag="v0.0.0-test.g$(git -C "$root" rev-parse --short=12 HEAD)"
notes="$(mktemp)"
trap 'rm -f "$notes"' EXIT
echo "Not a release" >"$notes"

cd "$root"
# The tag does not exist: validation would refuse it, and the changelog, which the notes replace, would look for it.
GORELEASER_CURRENT_TAG="$tag" goreleaser release --clean --skip=announce,publish,sign,validate --release-notes="$notes"
mise exec -- node js/coach/scripts/pack.mjs --archives dist --tag "$tag" --out "$1"
mise exec -- node js/coach/scripts/check-packages.mjs --archives dist --tag "$tag" --packages "$1"
mise exec -- node js/coach/scripts/send-packages.mjs --packages "$1" --tag "$tag" --registry https://registry.npmjs.org/ --minutes 0 --with nothing
