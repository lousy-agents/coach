#!/usr/bin/env bash
# Downloads the archives of a public release, and keeps them only if the release workflow signed their checksums for
# exactly this tag. The packing script checks each archive against those checksums.
#
# Usage: fetch-release-archives.sh vX.Y.Z <new folder>
# Needs gh with a GH_TOKEN, cosign, and GITHUB_REPOSITORY.
set -euo pipefail

fail() {
  echo "fetch-release-archives: $*" >&2
  exit 1
}

[ "$#" -eq 2 ] || fail "usage: fetch-release-archives.sh vX.Y.Z <new folder>"
tag="$1"
folder="$2"
[ -n "${GITHUB_REPOSITORY:-}" ] || fail "GITHUB_REPOSITORY is not set"
[ ! -e "$folder" ] || fail "$folder exists already"

download="$(mktemp -d)"
trap 'rm -rf "$download"' EXIT
gh release download "$tag" --repo "$GITHUB_REPOSITORY" --dir "$download" || fail "could not download the release $tag"
cosign verify-blob \
  --bundle "$download/checksums.txt.bundle" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity "https://github.com/$GITHUB_REPOSITORY/.github/workflows/release.yml@refs/tags/$tag" \
  "$download/checksums.txt" || fail "cosign could not confirm that the release workflow signed checksums.txt for $tag. Its reason is above"
mkdir -p "$(dirname -- "$folder")"
cp -R "$download" "$folder"
