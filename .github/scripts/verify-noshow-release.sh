#!/usr/bin/env bash
# Refuses to publish noshow-scan's npm packages unless a maintainer must approve the environment that publishes them,
# and noshow-install-desktop.yml, started by hand, passed on exactly the released commit. Every error fails closed.
#
# Usage: verify-noshow-release.sh <released commit>
# Needs GITHUB_REPOSITORY and a GH_TOKEN with actions: read. Writes run=<id of the run that passed> to GITHUB_OUTPUT.
set -euo pipefail

fail() {
  echo "verify-noshow-release: $*" >&2
  exit 1
}

sha="${1:-}"
[[ -n "$sha" ]] || fail "usage: verify-noshow-release.sh <released commit>"
[[ -n "${GITHUB_REPOSITORY:-}" ]] || fail "GITHUB_REPOSITORY is not set"
repo="$GITHUB_REPOSITORY"
environment=noshow-release
workflow=noshow-install-desktop.yml

# GitHub creates an environment that a job names and that does not exist, with no protection at all.
rules="$(gh api "repos/${repo}/environments/${environment}")" || fail "could not read the environment ${environment}: create it first"
jq -e 'any(.protection_rules[]?; .type == "required_reviewers" and ((.reviewers // []) | length > 0))' <<<"$rules" >/dev/null ||
  fail "the environment ${environment} has no required reviewer, so nobody would approve the release"

# npm trusts the workflow file and the environment, not the ref, so the environment itself must keep branches out.
tagsOnly="${environment} must allow only v* tags under Deployment branches and tags"
jq -e '.deployment_branch_policy.custom_branch_policies == true' <<<"$rules" >/dev/null || fail "${tagsOnly}"
policies="$(gh api "repos/${repo}/environments/${environment}/deployment-branch-policies?per_page=100")" ||
  fail "could not list the deployment rules of ${environment}"
jq -e '(.branch_policies // []) | length > 0 and all(.type == "tag" and .name == "v*")' <<<"$policies" >/dev/null &&
  jq -e '.total_count == (.branch_policies | length)' <<<"$policies" >/dev/null ||
  fail "${tagsOnly}"

again="Start it on ${sha} (a tag of that commit will do), wait until it passes, and run the failed jobs again."
runs="$(gh api "repos/${repo}/actions/workflows/${workflow}/runs?head_sha=${sha}&per_page=100")" ||
  fail "could not list the runs of ${workflow} for ${sha}"
candidates="$(jq -r --arg sha "$sha" --arg repo "$repo" --arg path ".github/workflows/${workflow}" '
  .workflow_runs[]?
  | select(.head_sha == $sha
      and .path == $path
      and .head_repository.full_name == $repo
      and .event == "workflow_dispatch"
      and .status == "completed"
      and .conclusion == "success")
  | "\(.id) \(.html_url)"' <<<"$runs")" || fail "could not read the runs of ${workflow} for ${sha}"
[[ -n "$candidates" ]] || fail "no run of ${workflow} started by hand has passed on ${sha}. ${again}"

problems=""
while read -r id url; do
  jobs="$(gh api "repos/${repo}/actions/runs/${id}/jobs?filter=latest&per_page=100")" || fail "could not list the jobs of ${url}"
  # A run can conclude success with a job skipped, so each job that must have run is looked for. An answer that is
  # empty, cut short or only a first page proves nothing, so it is a gap too. -s turns no answer into an empty list.
  gaps="$(jq -r -s '
    if length != 1 or (.[0].jobs | type) != "array" or (.[0].jobs | length) == 0 or .[0].total_count != (.[0].jobs | length)
    then "the answer about its jobs is empty or partial"
    else .[0].jobs as $jobs
      | [$jobs[] | select(.conclusion != "success") | "\(.name) concluded \(.conclusion)"]
        + (if any($jobs[]; .name == "pack") then [] else ["pack did not run"] end)
        + [("darwin-arm64", "darwin-x64", "win32-x64", "win32-arm64") as $target
            | select([$jobs[] | select(.name | startswith("install (\($target), "))] | length == 0)
            | "install on \($target) did not run"]
      | join(", ")
    end' <<<"$jobs")" || gaps="the answer about its jobs cannot be read"
  if [[ -z "$gaps" ]]; then
    if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
      echo "run=${id}" >>"$GITHUB_OUTPUT"
    fi
    echo "verify-noshow-release: ${sha} passed the Mac and Windows installs in ${url}"
    exit 0
  fi
  problems+=$'\n'"  ${url}: ${gaps}"
done <<<"$candidates"

fail "no run of ${workflow} on ${sha} ran and passed every job. ${again}${problems}"
