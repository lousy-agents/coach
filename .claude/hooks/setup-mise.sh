#!/usr/bin/env bash
# SessionStart hook: make the repository's pinned toolchain available in a
# Claude Code cloud session.
#
# A cloud container starts without this repository's mise-pinned Go and Node.
# Without this hook, Bash tools either fail or silently use the wrong toolchain.
#
# Local sessions are left alone: developers manage their own mise install, and
# rewriting their PATH from a session hook would be an unpleasant surprise.
#
# This deliberately does NOT run project dependency installs or build steps.
# Its job is the toolchain only; pulling module/npm deps into every session
# start would slow sessions that only read code.
#
# mise itself is installed with npm (global prefix ~/.local) when missing or
# older than min_version in mise.toml — not via curl, cargo, or apt.
set -euo pipefail

if [[ "${CLAUDE_CODE_REMOTE:-}" != "true" ]]; then
  exit 0
fi

# Default rather than expand bare: under `set -u` an unset CLAUDE_PROJECT_DIR
# aborts the hook before it can report anything useful, and the whole toolchain
# bootstrap silently does not happen. The harness does set it, but a hook that
# hard-fails on a missing environment variable is a hook that fails invisibly.
project_dir="${CLAUDE_PROJECT_DIR:-$PWD}"
# Redirect: `cd` writes the resolved directory to stdout when CDPATH is set, and
# SessionStart stdout is injected into the conversation context.
cd "$project_dir" >/dev/null

# Name the directory that was actually searched. Without this the next command
# fails as `sed: mise.toml: No such file or directory`, which does not say which
# directory the hook resolved — the one fact needed to tell a missing
# CLAUDE_PROJECT_DIR apart from a wrong one.
if [[ ! -f mise.toml ]]; then
  echo "mise.toml not found in $project_dir; skipping toolchain bootstrap." >&2
  exit 1
fi

# The cloud environment may cache ~/.local on disk but does not persist PATH, so
# a mise installed by an earlier session is present but not yet reachable.
export PATH="$HOME/.local/bin:$PATH"

mise_version="$(sed -n 's/^min_version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' mise.toml)"

if [[ ! "$mise_version" =~ ^[0-9]{4}\.[0-9]+\.[0-9]+$ ]]; then
  echo "mise.toml must define min_version as YYYY.M.PATCH" >&2
  exit 1
fi

# Returns 0 when $1 >= $2 for YYYY.M.PATCH versions.
#
# Every field is compared with an explicit 10# radix. Bash arithmetic reads a
# leading zero as octal, so a zero-padded month like 2026.08.0 would otherwise
# raise "value too great for base", and `[[ ]]` returns 2 — which `if` treats as
# false, silently skipping the month comparison and deciding a stale mise is
# current. Both callers' inputs are digit-only by the time they reach here, so
# 10# cannot fail.
mise_version_ge() {
  local installed="$1" required="$2"
  local i1 i2 i3 r1 r2 r3
  IFS=. read -r i1 i2 i3 <<< "$installed"
  IFS=. read -r r1 r2 r3 <<< "$required"
  if [[ "10#$i1" -ne "10#$r1" ]]; then
    [[ "10#$i1" -gt "10#$r1" ]]
    return
  fi
  if [[ "10#$i2" -ne "10#$r2" ]]; then
    [[ "10#$i2" -gt "10#$r2" ]]
    return
  fi
  [[ "10#$i3" -ge "10#$r3" ]]
}

needs_install=false
if ! command -v mise >/dev/null 2>&1; then
  needs_install=true
else
  # grep exits 1 when no version token matches; keep that non-fatal so the
  # empty-version branch below can trigger a reinstall under pipefail.
  installed_version="$(mise --version 2>/dev/null | grep -oE '[0-9]{4}\.[0-9]+\.[0-9]+' | head -n1 || true)"
  if [[ -z "$installed_version" ]] || ! mise_version_ge "$installed_version" "$mise_version"; then
    needs_install=true
  fi
fi

if [[ "$needs_install" == true ]]; then
  # SessionStart stdout is injected into the conversation context, so npm's
  # progress output goes to stderr.
  #
  # Best-effort for the same reason as `mise trust` below: when a stale but
  # working mise is already on PATH, a transient npm failure (registry blip,
  # network policy) must not cost the session its PATH export entirely.
  npm install \
    --global \
    --prefix "$HOME/.local" \
    --no-audit \
    --no-fund \
    "mise@$mise_version" >&2 ||
    echo "npm install of mise@$mise_version failed; continuing with the mise already on PATH." >&2
fi

if ! command -v mise >/dev/null 2>&1; then
  echo "no mise on PATH after install attempt; skipping toolchain bootstrap." >&2
  exit 1
fi

# Best-effort: confirmed `mise trust` can exit non-zero (e.g. an unreadable or
# missing config), and under this script's `set -e`, an unguarded failure here
# would abort the toolchain bootstrap entirely before `mise install` ever runs
# — the one step this whole hook exists to perform.
mise trust mise.toml >/dev/null 2>&1 || echo "mise trust failed; continuing without it" >&2

# Prints the [tools] pin for $1, but only when it is a plain version number:
# the pin reaches npm, the Go toolchain switch and `mise link`, so anything
# else is refused.
tool_pin() {
  local pin
  pin="$(sed -n '/^\[tools\]/,/^\[/ s/^'"$1"'[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' mise.toml | head -n1)"
  [[ "$pin" =~ ^[0-9]+(\.[0-9]+)*$ ]] || return 1
  printf '%s' "$pin"
}

# Returns 0 when version $1 satisfies pin $2 the way mise reads a pin: equal,
# or the pin followed by more dot-separated fields (1.26.50 does not satisfy
# 1.26.5).
version_satisfies() {
  [[ "$1" == "$2" || "$1" == "$2".* ]]
}

# Prints the version that the tool under root $2 reports for itself. Go is
# asked with GOROOT unset and GOTOOLCHAIN=local, so that neither an inherited
# GOROOT nor a toolchain switch answers for a different tree.
installed_version() {
  local tool="$1" root="$2" version
  if [[ "$tool" == go ]]; then
    version="$(env -u GOROOT GOTOOLCHAIN=local "$root/bin/go" env GOVERSION 2>/dev/null)" || return 1
    version="${version#go}"
  else
    version="$("$root/bin/$tool" --version 2>/dev/null)" || return 1
  fi
  [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || return 1
  printf '%s' "$version"
}

# Links root $3 into mise as $1@$2, only after the tool there reports a version
# satisfying the pin, so that a session never runs a tool other than the
# pinned one under the pinned name.
link_verified() {
  local tool="$1" pin="$2" root="$3" version
  if ! version="$(installed_version "$tool" "$root")" || ! version_satisfies "$version" "$pin"; then
    echo "$tool at $root does not report a version matching the pin $pin; not linking it." >&2
    return 0
  fi
  if mise link -f "$tool@$pin" "$root" >/dev/null 2>&1; then
    echo "linked $tool $version from $root for the pin $pin." >&2
  else
    echo "mise link of $tool@$pin at $root failed." >&2
  fi
}

# Cloud sessions refuse dl.google.com, where mise downloads Go. GOTOOLCHAIN
# resolves the exact release instead: from the image when the image's Go is that
# release, otherwise from proxy.golang.org, checked against sum.golang.org
# unless the environment turns that check off (GOSUMDB=off, GONOSUMDB).
link_go() {
  local pin="$1" system_go goroot
  if ! system_go="$(command -v go 2>/dev/null)"; then
    echo "no go on PATH to resolve go$pin with; Go stays missing." >&2
    return 0
  fi
  if ! goroot="$(env -u GOROOT GOTOOLCHAIN="go$pin" "$system_go" env GOROOT)" || [[ -z "$goroot" ]]; then
    echo "could not resolve go$pin through the Go toolchain proxy; Go stays missing, and $system_go is not the pinned Go." >&2
    return 0
  fi
  link_verified go "$pin" "$goroot"
}

# Prints the newest version of npm package $1 that satisfies pin $2.
npm_resolve() {
  local listed
  # From $HOME, so that a project .npmrc cannot point the lookup at a registry
  # other than the one the global install uses.
  listed="$(cd "$HOME" && npm view "$1@$2" version --json 2>/dev/null)" || return 1
  printf '%s\n' "$listed" | grep -oE '"[0-9]+\.[0-9]+\.[0-9]+"' | tr -d '"' | sort -V | tail -n1 | grep .
}

# Cloud sessions refuse the GitHub API that mise resolves pnpm through, but
# mise's npm backend installs the same pinned pnpm from the npm registry, with
# install scripts off. A cloud-only alias in mise's global conf.d points pnpm at
# that backend. It is written on every start, before mise installs anything,
# because a pnpm that mise installed through the npm backend can outlive the
# config folder, and mise then reads it under its usual layout and finds no
# pnpm. The alias reaches every project that uses this mise config folder.
use_npm_backend_for_pnpm() {
  local conf_d="${MISE_CONFIG_DIR:-${XDG_CONFIG_HOME:-$HOME/.config}/mise}/conf.d"
  local alias_file="$conf_d/coach-cloud-pnpm.toml"
  if ! {
    [[ ! -d "$alias_file" ]] &&
      mkdir -p "$conf_d" &&
      printf '[tool_alias]\npnpm = "npm:pnpm"\n' >"$alias_file.tmp.$$" &&
      mv -f "$alias_file.tmp.$$" "$alias_file"
  } 2>/dev/null; then
    rm -f -- "$alias_file.tmp.$$" 2>/dev/null || true
    echo "could not point mise's pnpm at the npm backend in $conf_d; pnpm may stay missing." >&2
    return 1
  fi
}

# mise has no backend for bun that avoids GitHub, and its npm backend skips the
# `bun` package's install script, which leaves a placeholder that cannot run.
# So bun comes from its platform package, which ships the binary and needs no
# script, at exactly the pinned version, and is linked into mise. npm checks the
# tarball against the registry's integrity hash. Each version gets its own
# folder, and a version already installed and working is not installed again.
link_bun() {
  local pin="$1" version prefix root arch
  if ! version="$(npm_resolve bun "$pin")" || [[ "$version" != "$pin" ]]; then
    echo "could not resolve bun@$pin from the npm registry; bun stays missing." >&2
    return 0
  fi
  case "$(uname -m)" in
    x86_64 | amd64) arch=x64 ;;
    aarch64 | arm64) arch=aarch64 ;;
    *)
      echo "no npm build of bun for $(uname -m); bun stays missing." >&2
      return 0
      ;;
  esac
  prefix="$HOME/.local/share/mise-npm-fallback/bun/$version"
  root="$prefix/lib/node_modules/@oven/bun-linux-$arch"
  if ! installed_version bun "$root" >/dev/null; then
    npm install --global --prefix "$prefix" --ignore-scripts --no-audit --no-fund "@oven/bun-linux-$arch@$version" >&2 || {
      echo "npm install of @oven/bun-linux-$arch@$version failed; bun stays missing." >&2
      return 0
    }
  fi
  link_verified bun "$pin" "$root"
}

# Gives mise each of the tools whose usual download host the cloud network
# refuses and that this hook links. With "missing" it fills tools mise does
# not have; with "stale" it only replaces a link that now answers with a
# version outside its pin.
fill_unreachable_tools() {
  local mode="$1" tool pin root version
  for tool in go bun; do
    pin="$(tool_pin "$tool")" || continue
    root="$(mise where "$tool@$pin" 2>/dev/null)" || root=""
    if [[ -n "$root" ]]; then
      # A tool mise installed itself is mise's to manage, so only a link is
      # checked: a link keeps its name when what it points at changes.
      [[ -L "$root" ]] || continue
      version="$(installed_version "$tool" "$root")" && version_satisfies "$version" "$pin" && continue
    elif [[ "$mode" == stale ]]; then
      continue
    fi
    case "$tool" in
      go) link_go "$pin" ;;
      bun) link_bun "$pin" ;;
    esac
  done
  return 0
}

install_log="${XDG_STATE_HOME:-$HOME/.local/state}/coach/setup-mise-install.log"
{ mkdir -p "$(dirname "$install_log")" && : >>"$install_log"; } 2>/dev/null || install_log=/dev/null

if tool_pin pnpm >/dev/null; then use_npm_backend_for_pnpm || true; fi

# Install every tool in [tools]. When that fails, first give mise the tools a
# blocked network kept out, then retry; if that still fails (e.g. a future
# optional tool), fall back to the tools every coach session needs so one bad
# pin cannot leave the session with no Go or Node at all.
if mise install >"$install_log" 2>&1; then
  fill_unreachable_tools stale
else
  fill_unreachable_tools missing
  if ! mise install >>"$install_log" 2>&1; then
    echo "mise install did not complete for every tool (output in $install_log); installing go and node." >&2
    # Best-effort for the same reason as `mise trust` above: an unguarded failure
    # here aborts before the PATH export below, which would leave the session
    # with no PATH entry at all — strictly worse than the partial toolchain this
    # fallback exists to salvage.
    mise install go node >>"$install_log" 2>&1 ||
      echo "mise install go node failed; the session toolchain may be incomplete." >&2
  fi
fi

if [[ -n "${CLAUDE_ENV_FILE:-}" ]]; then
  # `mise bin-paths` exits non-zero when a tool in [tools] is not installed —
  # exactly the state the fallback above leaves behind. Persisting ~/.local/bin
  # alone still beats writing nothing, because it keeps mise itself reachable so
  # the session can retry the install by hand.
  bin_paths="$(mise bin-paths 2>/dev/null | paste -sd: - || true)"

  # An empty PATH element resolves to the current working directory, so only
  # emit tool bin paths when mise actually reports some.
  if [[ -n "$bin_paths" ]]; then
    path_line="$(printf 'export PATH=%q:%q:$PATH' "$HOME/.local/bin" "$bin_paths")"
  else
    path_line="$(printf 'export PATH=%q:$PATH' "$HOME/.local/bin")"
  fi

  # SessionStart fires on start and on every resume. This guard is exact-line,
  # so it only suppresses an identical re-append on resume; a toolchain bump
  # that changes bin_paths intentionally appends a new (shadowing) line.
  if ! grep -qxF "$path_line" "$CLAUDE_ENV_FILE" 2>/dev/null; then
    printf '%s\n' "$path_line" >> "$CLAUDE_ENV_FILE"
  fi
fi
