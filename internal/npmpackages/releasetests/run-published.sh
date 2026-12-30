#!/usr/bin/env bash
# Installs one version of coach from the registry that npm is set to use, in an empty folder with an empty cache, and
# fails unless the installed command reports that version.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: run-published.sh <version>" >&2
  exit 2
fi
version="$1"
folder="$(mktemp -d)"
trap 'rm -rf "$folder"' EXIT
cd "$folder"
export npm_config_cache="$folder/cache"
echo '{ "name": "published-install", "private": true }' >package.json
npm install --no-audit --no-fund "@lousy-agents/coach@$version"
reported="$(node_modules/.bin/coach --version)"
if [ "$reported" != "$version" ]; then
  echo "run-published: coach --version printed '$reported', not '$version'" >&2
  exit 1
fi
echo "run-published: coach $version installs and runs here"
