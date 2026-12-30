#!/usr/bin/env bash
# Finds out whether GitHub never started the Apple silicon install test of this
# run because it had no Mac to give, and only then writes missing=true to
# GITHUB_OUTPUT. A cancelled job and one without a runner look the same in the
# list of jobs, so the reason that GitHub attaches to the job decides. On any
# doubt or error it writes nothing, and the status check then fails.
#
# Needs GITHUB_REPOSITORY, GITHUB_RUN_ID, GITHUB_RUN_ATTEMPT and a GH_TOKEN with
# actions: read (jobs) and checks: read (reasons).
set -euo pipefail

readonly mac_job="npm-install (darwin-arm64, macos-latest, portable)"
readonly never_acquired="The job was not acquired by Runner of type hosted even after multiple attempts"

blocks() {
  echo "check-mac-runner-missing: $*"
  exit 0
}

# GitHub can fail or lag for a moment, so ask a few times for an answer that the
# jq condition accepts.
ask() {
  local path="$1" usable="$2" answer try
  for try in 1 2 3 4; do
    if answer="$(gh api "repos/${GITHUB_REPOSITORY}/${path}?per_page=100")" && jq -e "$usable" <<<"$answer" >/dev/null; then
      echo "$answer"
      return 0
    fi
    [[ "$try" -eq 4 ]] || sleep "${ANNOTATION_RETRY_SECONDS:-5}"
  done
  return 1
}

jobs_of_attempt() {
  ask "actions/runs/${GITHUB_RUN_ID}/attempts/${1}/jobs" \
    '.total_count == (.jobs | length) and all(.jobs[] | select(.name | startswith("npm-install (")); .conclusion != null)'
}

jobs="$(jobs_of_attempt "$GITHUB_RUN_ATTEMPT")" || blocks "GitHub gave no complete list of the jobs of this run"

unfinished="$(jq -c '[.jobs[] | select((.name | startswith("npm-install (")) and .conclusion != "success")]' <<<"$jobs")"
jq -e --arg name "$mac_job" 'length == 1 and .[0].name == $name' <<<"$unfinished" >/dev/null ||
  blocks "not only the Apple silicon install test is without a success: $(jq -r 'map("\(.name): \(.conclusion)") | join("; ")' <<<"$unfinished")"
jq -e '.[0] | .conclusion == "cancelled" and .runner_id == 0 and .steps == []' <<<"$unfinished" >/dev/null ||
  blocks "${mac_job} had a runner or was not cancelled"

# A failure on a Mac in an earlier attempt still counts. A re-run also copies the
# jobs that it leaves alone, under a new id and without the reason, so the reason
# comes from the first attempt in which the job ended at the same time.
ended="$(jq -r '.[0].completed_at' <<<"$unfinished")"
last_on_a_mac="success"
id=""
for ((attempt = 1; attempt <= GITHUB_RUN_ATTEMPT; attempt++)); do
  jobs="$(jobs_of_attempt "$attempt")" || blocks "GitHub gave no complete list of the jobs of attempt ${attempt}"
  mac="$(jq -c --arg name "$mac_job" '.jobs[] | select(.name == $name)' <<<"$jobs")"
  [[ -n "$mac" ]] || continue
  if ! jq -e '.runner_id == 0 and .steps == []' <<<"$mac" >/dev/null; then
    last_on_a_mac="$(jq -r '.conclusion' <<<"$mac")"
  elif [[ -z "$id" && "$(jq -r '.completed_at' <<<"$mac")" == "$ended" ]]; then
    id="$(jq -r '.id' <<<"$mac")"
  fi
done
[[ "$last_on_a_mac" == "success" ]] || blocks "${mac_job} got a Mac in an earlier attempt and ended there as ${last_on_a_mac}"

annotations="$(ask "check-runs/${id}/annotations" 'any(.[]; .annotation_level == "failure")')" ||
  blocks "GitHub gave no reason why ${mac_job} ended"
reasons="$(jq -c '[.[] | select(.annotation_level == "failure") | .message]' <<<"$annotations")"
jq -e --arg reason "$never_acquired" '. == [$reason]' <<<"$reasons" >/dev/null ||
  blocks "${mac_job} ended for another reason: ${reasons}"

echo "missing=true" >>"$GITHUB_OUTPUT"
echo "::warning title=Not tested on Apple silicon::GitHub had no Mac for ${mac_job}. This attempt installed no npm package of this change on Apple silicon."
cat >>"$GITHUB_STEP_SUMMARY" <<EOF
### npm install not tested on Apple silicon

GitHub had no Mac free for \`${mac_job}\`, so the job never started, and \`status\` doesn't fail for it.
This attempt installed no npm package of this change on Apple silicon. To test it, re-run that job.
A release tag on this commit needs a run without this gap.
EOF
