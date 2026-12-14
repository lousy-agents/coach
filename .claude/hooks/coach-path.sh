#!/usr/bin/env bash
# SessionStart hook: build coach from this tree and put it on the session PATH,
# only when COACH_SELF_REVIEW=1. The self-review Stop hook runs `coach`, and a
# released binary can be older than the tree's `--worktree` behavior.
set -uo pipefail

if [[ "${COACH_SELF_REVIEW:-}" != "1" || -z "${CLAUDE_ENV_FILE:-}" ]]; then
  exit 0
fi

project_dir="${CLAUDE_PROJECT_DIR:-$PWD}"
bin_dir="${XDG_STATE_HOME:-$HOME/.local/state}/coach/bin"
mkdir -p "$bin_dir" || exit 1

# This hook runs alongside setup-mise.sh, which may not have put the mise-pinned
# Go on PATH yet, so find mise ourselves and fall back to whatever go is present.
export PATH="$HOME/.local/bin:$PATH"
build_coach() {
  if command -v mise >/dev/null 2>&1 && mise exec -- go version >/dev/null 2>&1; then
    mise exec -- go build -o "$bin_dir/coach" ./cmd/coach
  else
    go build -o "$bin_dir/coach" ./cmd/coach
  fi
}

# SessionStart stdout is injected into the conversation, so build output goes to stderr.
if ! (cd "$project_dir" && build_coach >&2); then
  echo "coach self-review: could not build coach from $project_dir; the Stop hook will report coach as missing." >&2
  exit 1
fi

path_line="$(printf 'export PATH=%q:$PATH' "$bin_dir")"
if ! grep -qxF "$path_line" "$CLAUDE_ENV_FILE" 2>/dev/null; then
  printf '%s\n' "$path_line" >>"$CLAUDE_ENV_FILE"
fi
