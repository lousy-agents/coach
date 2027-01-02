#!/usr/bin/env bash
# Installs coach's packed npm packages from a registry on this machine, with the package managers that mise pins.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: run.sh <full|portable> <folder of the six tarballs>" >&2
  exit 2
fi
suite="$1"
packages="$2"
here="$(cd "$(dirname -- "$0")" && pwd)"
root="$(cd "$here/../../.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

"$root/.github/scripts/build-smoke-fixture.sh" "$root/testdata/release-smoke" "$work/fixture"
findings="$(jq -r '.baseline.baseline_signals' "$root/testdata/release-smoke/expected.json")"

pnpm="$(mise where pnpm)/node_modules/pnpm/bin/pnpm.cjs"
[ -f "$pnpm" ] || pnpm="$(mise which pnpm)"
arguments=(--packages "$packages" --suite "$suite" --fixture "$work/fixture" --findings "$findings" --pnpm "$pnpm" --bun "$(mise which bun)")
if [ "$suite" = full ]; then
  # The lowest Node that the package promises. It is not in mise.toml, because nothing else here runs on it.
  lowest_node="node@24.0.0"
  mise install "$lowest_node"
  arguments+=(--mise "$(command -v mise)" --lowest-node "$(mise where "$lowest_node")/bin/node")
fi
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  arguments+=(--summary "$GITHUB_STEP_SUMMARY")
fi
mise exec -- node "$here/run.mjs" "${arguments[@]}"
