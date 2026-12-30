#!/usr/bin/env bash
# Refuses a release unless the pushed tag's commit is on main and a ci.yml run
# that tested exactly that commit passed (#1397). Every error fails closed.
#
# Usage: verify-release-commit.sh refs/tags/vX.Y.Z
# Needs GITHUB_REPOSITORY and a GH_TOKEN with actions: read. When VERIFIED_SHA
# is set (the release job, re-checking the gate job's verdict), the tag shall
# still resolve to that commit; an empty VERIFIED_SHA is a missing verdict.
set -euo pipefail

fail() {
  echo "verify-release-commit: $*" >&2
  exit 1
}

tag_ref="${1:-}"
[[ "$tag_ref" == refs/tags/?* ]] || fail "expected a refs/tags/ ref, got '${tag_ref}'"
[[ -n "${GITHUB_REPOSITORY:-}" ]] || fail "GITHUB_REPOSITORY is not set"
repo="$GITHUB_REPOSITORY"

sha="$(git rev-parse --verify --quiet "${tag_ref}^{commit}")" || fail "${tag_ref} does not resolve to a commit"
head="$(git rev-parse --verify HEAD)"
[[ "$head" == "$sha" ]] || fail "HEAD is ${head} but ${tag_ref} points at ${sha}: the checkout is not the tagged commit"

if [[ -v VERIFIED_SHA ]]; then
  [[ -n "$VERIFIED_SHA" ]] || fail "VERIFIED_SHA is empty: the gate job handed over no verified commit"
  [[ "$sha" == "$VERIFIED_SHA" ]] || fail "${tag_ref} now points at ${sha}, not the verified commit ${VERIFIED_SHA}"
fi

git fetch --quiet --no-tags origin "+refs/heads/main:refs/remotes/origin/main" || fail "could not fetch main from origin"
git merge-base --is-ancestor "$sha" refs/remotes/origin/main ||
  fail "${sha} (${tag_ref}) is not on main: tag a commit that has merged to main"

runs="$(gh api "repos/${repo}/actions/workflows/ci.yml/runs?head_sha=${sha}&per_page=100")" ||
  fail "could not list ci.yml runs for ${sha}"
seen="$(jq -r '.workflow_runs[]? | "  \(.html_url) event=\(.event) branch=\(.head_branch) status=\(.status) conclusion=\(.conclusion)"' <<<"$runs")"
[[ -n "$seen" ]] || fail "no ci.yml run exists for ${sha}: wait for main's CI, or re-run it"

# pull_request runs test a merge commit, not the tagged one, so only a push to
# main or a merge-queue run for main (which tests the SHA that lands) counts.
# Runs that did not succeed come last, only to say which of their jobs to re-run.
candidates="$(jq -r --arg sha "$sha" --arg repo "$repo" '
  .workflow_runs
  | sort_by(.conclusion != "success")[]
  | select(.head_sha == $sha
      and .path == ".github/workflows/ci.yml"
      and .head_repository.full_name == $repo
      and .status == "completed"
      and ((.event == "push" and .head_branch == "main")
        or (.event == "merge_group" and ((.head_branch // "") | startswith("gh-readonly-queue/main/")))))
  | "\(.id) \(.conclusion)"' <<<"$runs")"

while read -r id conclusion; do
  [[ -n "$id" ]] || continue
  url="$(jq -r --argjson id "$id" '.workflow_runs[] | select(.id == $id) | .html_url' <<<"$runs")"
  if ! jobs="$(gh api "repos/${repo}/actions/runs/${id}/jobs?filter=latest&per_page=100")"; then
    [[ "$conclusion" != "success" ]] || fail "could not list the jobs of ci.yml run ${id}"
    seen+=$'\n'"  ${url}: its jobs could not be listed"
    continue
  fi
  status="$(jq -r '[.jobs[]? | select(.name == "status")] | if length == 1 then .[0].conclusion else "missing" end' <<<"$jobs")"
  # status can let an install test pass that never got a Mac, and a release needs that test.
  gaps="$(jq -r '[.jobs[]? | select(.name != "status" and .conclusion != "success" and .conclusion != "skipped") | "\(.name) concluded \(.conclusion)"] | join(", ")' <<<"$jobs")"
  if [[ "$conclusion" == "success" && "$status" == "success" && -z "$gaps" ]]; then
    if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
      echo "sha=${sha}" >>"$GITHUB_OUTPUT"
    fi
    echo "verify-release-commit: ${tag_ref} -> ${sha} is on main and passed CI in ${url}"
    exit 0
  fi
  seen+=$'\n'"  ${url}: its status job concluded ${status}${gaps:+, and not every other job passed: ${gaps}}"
done <<<"$candidates"

fail "no ci.yml run passed on ${sha} from a push to main or the merge queue, with a successful status job. Runs seen:
${seen}"
