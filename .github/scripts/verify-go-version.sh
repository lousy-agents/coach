#!/usr/bin/env sh
set -eu

mise_file="${1:-mise.toml}"
expected_version="$(mise config get --file "$mise_file" tools.go)"
if [ -z "$expected_version" ]; then
  echo "verify-go-version: expected non-empty tools.go pin in $mise_file" >&2
  exit 1
fi

actual_raw="$(go version)"
actual_token="$(printf '%s\n' "$actual_raw" | awk '{print $3}')"
expected_token="go${expected_version#go}"

if [ "$actual_token" != "$expected_token" ]; then
  echo "verify-go-version: expected $expected_token (from $mise_file tools.go), got $actual_token ($actual_raw)" >&2
  exit 1
fi

echo "verify-go-version: $actual_token matches $mise_file tools.go ($expected_version)"
