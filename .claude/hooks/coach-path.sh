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

# SessionStart stdout is injected into the conversation, so build output goes to stderr.
if ! (cd "$project_dir" && go build -o "$bin_dir/coach" ./cmd/coach >&2); then
  echo "coach self-review: could not build coach from $project_dir; the Stop hook will report coach as missing." >&2
  exit 1
fi

path_line="$(printf 'export PATH=%q:$PATH' "$bin_dir")"
if ! grep -qxF "$path_line" "$CLAUDE_ENV_FILE" 2>/dev/null; then
  printf '%s\n' "$path_line" >>"$CLAUDE_ENV_FILE"
fi
