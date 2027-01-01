#!/usr/bin/env bash
# Installs one version of coach, or of noshow-scan, from the registry that npm is set to use, in an empty folder with an
# empty cache. Fails unless the installed command reports that version, or noshow-scan's program scans an empty folder.
#
# npm can show a package to one machine some minutes later than to another. For COACH_INSTALL_TEST_SECONDS, which is 0
# unless it is set, a version or a platform package that is missing is looked for again. npm gives no reason when it
# leaves out a platform package, so every reason but foreign content counts as missing, and the end shows what npm met.
set -euo pipefail

release=coach
if [ "$#" -eq 2 ] && [ "$1" = noshow-scan ]; then
  release="$1"
  shift
fi
if [ "$#" -ne 1 ]; then
  echo "usage: run-published.sh [noshow-scan] <version>" >&2
  exit 2
fi
version="$1"
name="@lousy-agents/$release"
seconds="${COACH_INSTALL_TEST_SECONDS:-0}"
if ! [[ "$seconds" =~ ^(0|[1-9][0-9]*)$ ]]; then
  echo "run-published: COACH_INSTALL_TEST_SECONDS must be a number of seconds, not '$seconds'" >&2
  exit 2
fi
pause=$((seconds / 28 + 1))
# npm waits five minutes for a connection that hangs, and does so for each retry.
export npm_config_fetch_timeout=60000
folder="$(mktemp -d)"
trap 'rm -rf "$folder"' EXIT

# Prints what npm did not show, and nothing if the install is complete. Each try gets a cache of its own, because npm
# keeps an answer without the package for minutes.
try_install() {
  set -e
  mkdir "$1"
  cd "$1"
  export npm_config_cache="$1/cache"
  echo '{ "name": "published-install", "private": true }' >package.json
  installed=true
  npm install --no-audit --no-fund "$name@$version" >&2 2>"$1/errors" || installed=false
  cat "$1/errors" >&2
  # npm leaves out a platform package with foreign content as silently as a missing one.
  if grep -q 'seems to be corrupted' "$1/errors"; then
    echo "run-published: npm sent content that does not match its published integrity. Do not re-run this job." >&2
    return 1
  fi
  if [ "$installed" = false ]; then
    grep -qE '^npm error code (E404|ETARGET)' "$1/errors" || return 1
    echo "npm shows no $name@$version"
    return
  fi
  # shellcheck disable=SC2016 # the template belongs to JavaScript
  platform="$name-$(node -p '`${process.platform}-${process.arch}`')"
  if grep -qF "\"$platform\"" "node_modules/$name/package.json" && [ ! -e "node_modules/$platform" ]; then
    echo "npm installed no $platform"
  fi
}

try=1
while true; do
  missing="$(try_install "$folder/$try")"
  [ -n "$missing" ] || break
  if [ "$SECONDS" -ge "$seconds" ]; then
    grep -rhE 'http fetch|optional' "$folder/$try/cache/_logs" >&2 || true
    echo "run-published: $missing" >&2
    exit 1
  fi
  echo "run-published: $missing, so trying again" >&2
  sleep "$pause"
  try=$((try + 1))
done
cd "$folder/$try"
if [ "$release" = noshow-scan ]; then
  mkdir empty
  # shellcheck disable=SC2016 # the program belongs to JavaScript
  node -e '
    const [name, version] = process.argv.slice(1);
    const installed = require(`./node_modules/${name}/package.json`).version;
    if (installed !== version) throw new Error(`npm installed ${name} ${installed}, not ${version}`);
    const program = require(`./node_modules/${name}`).binaryPath();
    const deadline = new Date(Date.now() + 60_000).toISOString();
    const input = JSON.stringify({ schema_version: "1", root: require("node:path").resolve("empty"), ignored: [], deadline });
    const { status, stdout, stderr, error } = require("node:child_process").spawnSync(program, [], { input, encoding: "utf8" });
    if (error || status !== 0) throw new Error(`${program} ended with ${status}: ${error?.message ?? stderr}`);
    const answer = JSON.parse(stdout);
    if (answer.schema_version !== "1" || !answer.report) throw new Error(`${program} answered ${stdout}`);
  ' "$name" "$version"
  echo "run-published: noshow-scan $version installs and runs here"
  exit 0
fi
reported="$(node_modules/.bin/coach --version)"
if [ "$reported" != "$version" ]; then
  echo "run-published: coach --version printed '$reported', not '$version'" >&2
  exit 1
fi
echo "run-published: coach $version installs and runs here"
