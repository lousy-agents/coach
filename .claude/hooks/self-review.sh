#!/usr/bin/env bash
# Stop hook: run the coach self-review at the end of a turn, only when the
# developer opts in with COACH_SELF_REVIEW=1. Unset, it exits 0 before reading
# anything, so the default session is unchanged.
#
# The review is the checked-in coach-self-review.sh that the eval generator
# also ships, so the opt-in loop and the evaluated loop share one script.
# Each reviewed turn appends one JSON line (session, wall time, blocked, and a
# null "right" for a later verdict) to a log under the user's state directory,
# outside the repository.
set -uo pipefail

if [[ "${COACH_SELF_REVIEW:-}" != "1" ]]; then
  exit 0
fi

project_dir="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel 2>/dev/null || pwd)}"
log_file="${COACH_SELF_REVIEW_LOG:-${XDG_STATE_HOME:-$HOME/.local/state}/coach/self-review.log}"
state_bin="${XDG_STATE_HOME:-$HOME/.local/state}/coach/bin"
review="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/eval/internal/evalgen/coach-self-review.sh"
payload="$(cat)"

# coach-path.sh builds coach here at session start; the Stop hook's own
# environment need not carry the session PATH export.
if [[ -x "$state_bin/coach" ]]; then
  export PATH="$state_bin:$PATH"
fi

session_id=null
if command -v jq >/dev/null 2>&1; then
  sid="$(printf '%s' "$payload" | jq -r '.session_id // empty | tostring' 2>/dev/null)"
else
  sid="$(printf '%s' "$payload" | tr -d '\n' | sed -n 's/.*"session_id" *: *"\([^"]*\)".*/\1/p')"
fi
# Kept to a conservative charset so the hand-built JSON line stays valid.
sid="$(printf '%s' "$sid" | tr -cd 'A-Za-z0-9_.-')"
[[ -n "$sid" ]] && session_id="\"$sid\""

now_ms() {
  local t
  t="$(date +%s%N 2>/dev/null)"
  if [[ "$t" =~ ^[0-9]+$ ]]; then echo $((t / 1000000)); else echo $(($(date +%s) * 1000)); fi
}

log_turn() {
  mkdir -p "$(dirname "$log_file")" 2>/dev/null || return 0
  printf '{"time":"%s","session_id":%s,"wall_ms":%s,"blocked":%s,"exit":%s,"right":null}\n' \
    "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$session_id" "$(($(now_ms) - started))" "$1" "$2" >>"$log_file" 2>/dev/null || true
}

started="$(now_ms)"

# A worktree review is measured against HEAD. Without one, the review would
# report a failure to run, which blocks the agent for a repository problem it
# cannot fix, so say what is missing and let the turn end.
if ! git -C "$project_dir" rev-parse --verify --quiet HEAD >/dev/null 2>&1; then
  echo "coach self-review skipped: no base commit (HEAD) in $project_dir, so there is nothing to review against. Commit once to enable it." >&2
  log_turn false 1
  exit 1
fi

stderr_file="$(mktemp)"
trap 'rm -f "$stderr_file"' EXIT
printf '%s' "$payload" | sh "$review" exit2 2>"$stderr_file"
rc=$?
cat "$stderr_file" >&2

if [[ $rc -eq 2 ]]; then
  log_turn true "$rc"
else
  log_turn false "$rc"
fi
exit "$rc"
