---
name: cut-release
description: "Cut a lousy-agents/coach GitHub Release: read the last tag, propose the next 0.x SemVer, draft customer-facing release notes, push an annotated tag so the release workflow's GoReleaser job publishes the archives and a cosign-signed checksums.txt, then replace GoReleaser's commit changelog with the confirmed notes. Use when asked to 'cut a release', 'cut a coach release', 'ship coach', 'create a GitHub Release', 'write coach release notes', 'bump the coach version', 'tag v0.x', or 'publish the CLI'. Not for rewriting PR commits before merge (use curate-release), snapshot builds, or uploading binaries by hand."
argument-hint: "optional next version such as v0.9.0; omit to have one proposed"
effort: high
allowed-tools: Read, Grep, Glob, Bash(git remote get-url*), Bash(git status*), Bash(git fetch*), Bash(git tag --list*), Bash(git rev-parse*), Bash(git merge-base*), Bash(git log*), Bash(git diff*), Bash(git show*), Bash(git ls-remote*), Bash(gh auth status*), Bash(gh release view*), Bash(gh run list*), Bash(gh run view*), Bash(gh run watch*), Bash(gh pr view*), Bash(.github/scripts/check-noshow-schemas-before-tag.sh . *)
---

# Cut Release

Cut one `lousy-agents/coach` release. Pushing an annotated `vX.Y.Z` tag starts the `release` job in `.github/workflows/release.yml`; GoReleaser creates the GitHub Release, attaches the archives, and fills the body with a commit changelog. This skill replaces that body with customer notes the user confirmed.

The run is human-in-the-loop at two points: the user confirms the version, notes, and any README change (Phase 3), and the user approves the tag push (Phase 5). Before Phase 4, keep the checkout and remote read-only. Write the notes and any disposable trial builds or fixtures outside the checkout.

`PREV_TAG`, `NEXT_TAG`, `TARGET_SHA`, and `NOTES_FILE` are placeholders: write their values into every command, because shell variables do not survive between commands or turns.

## When to Use

- The user asks to cut, ship, tag, or publish a coach version.
- The user asks for a new GitHub Release of the `coach` CLI, or for release notes for one.
- The user asks to bump the version after user-facing work landed on `main`.

Use another path when:

- The user wants a PR's commits rewritten before merge — that is `curate-release`.
- The user wants a snapshot build — the `snapshot` job in `release.yml` already runs on pull requests.
- The origin is not `lousy-agents/coach` and the user did not name it as the target.

## Hard stops

The CI `release` job is the only publisher, because it signs `checksums.txt` with cosign and attests provenance and a laptop publish does neither. Stop and report instead of running any of these:

- `gh release create`, `gh release delete`, `gh release upload`
- `goreleaser release` in any form, or uploading `dist/` from the laptop
- `git tag` without `-a`, or moving, deleting, or force-pushing an existing tag
- Proposing `v1.0.0` without the user asking for it
- Rewriting commit history (that belongs to `curate-release`)
- `npm publish`, `npm stage`, `npm dist-tag` or `npm deprecate`: the release workflow publishes and tags

The only release-mutating command this skill runs is `gh release edit NEXT_TAG --title … --notes-file NOTES_FILE`.

## Procedure

### Phase 0 — Preflight

1. Confirm `git remote get-url origin` is `lousy-agents/coach` (or the fork the user named) and `gh auth status` succeeds.
2. Read `.github/workflows/release.yml` and `.goreleaser.yaml`. Confirm the workflow triggers on `v*.*.*` tags and runs `goreleaser release --clean`, and note the `changelog.filters.exclude` patterns for Phase 2.

If a check fails, stop and report it using [./references/preflight.md](./references/preflight.md).

### Phase 1 — Pin the range

1. `git fetch origin --tags --prune`
2. `git tag --list 'v*' --sort=-version:refname` — `PREV_TAG` is the first `vMAJOR.MINOR.PATCH` tag with no suffix (use a suffixed line such as `-rc.1` only if the user asked to cut from it) and with a published release: `gh release view PREV_TAG` finds one that is no draft. Pass over a tag whose release never came out, because its changes belong in these notes.
3. `TARGET_SHA` is `git rev-parse origin/main`. `git merge-base --is-ancestor PREV_TAG TARGET_SHA` must succeed; if it does not, or no tag exists, stop and ask the user which tag to cut from.
4. `gh run list --workflow=ci.yml --commit TARGET_SHA --json databaseId,status,conclusion` must show `completed`/`success`. If it is in progress, run `gh run watch <id> --exit-status` in the background or with a 600000 ms timeout; if it failed or was cancelled, stop and report it using [./references/preflight.md](./references/preflight.md).

### Phase 2 — Research and classify

1. `git log PREV_TAG..TARGET_SHA --no-merges --format='%h %s'`, and `git log PREV_TAG..TARGET_SHA --merges --format='%s'` for PR numbers. `gh pr view <N> --json title,closingIssuesReferences` gives the issues each PR closed.
2. Set aside subjects matching the exclude patterns from Phase 0. The rest are candidate stories.
3. Read `git diff PREV_TAG...TARGET_SHA --stat` and the diff under `cmd/`, `internal/`, `pkg/`, `js/`, and `README.md`.
4. Propose `NEXT_TAG` as `v0.Y.Z` from the bump table in [./references/semver-and-notes.md](./references/semver-and-notes.md#bump-table), above every tag that Phase 1 lists, one without a release included.
5. If no `feat`/`fix` commits remain, list any excluded-type commits whose diff touches `cmd/`, `internal/`, `pkg/`, or `js/` and ask the user whether they justify a cut; if there are none, stop and report that there is nothing to cut.

### Phase 3 — Draft notes and confirm

When revising the notes guidance, use [the evaluation cases](./evals/release-notes.md) to check prospective readers’ decisions.

Help a prospective Go or TypeScript user decide whether to try Coach. Give their coding agent a concrete review task and show the evidence a person can check.

1. Read [./references/semver-and-notes.md](./references/semver-and-notes.md) for the voice, required sections, and quality gate.
2. Read `gh release view PREV_TAG --json body --jq .body` for context. Use v0.16.0 as the format reference. Verify the headline example against the candidate or its passing acceptance evidence. Record the source of the example for the user.
3. Set `NOTES_FILE` to the absolute path printed by `printf '%s\n' "${TMPDIR:-/tmp}/coach-release-notes-NEXT_TAG.md"`. Write the body there. Check the title and body against the quality gate.
4. Inspect the README that will ship with `TARGET_SHA`. Propose updating stale literal latest-release claims or install pins. Leave placeholders such as `@<version>` and historical compatibility examples alone.
5. Show `PREV_TAG`, `NEXT_TAG`, `TARGET_SHA`, the bump reason, `NOTES_FILE`, the title, full notes, example evidence and any proposed README change. Ask the user to confirm the version, copy and any README change.
6. Ask the user to hold every pull request that changes `pkg/noshow/schemas/` until the tag is out, and name the open ones: such a merge sends this release back to Phase 1.
7. End the turn. Continue only after the user says yes; apply any edits they request and re-confirm.

### Phase 4 — README prep PR, only if confirmed

Skip to Phase 5 when Phase 3 proposed no README change. The version itself comes from the tag (GoReleaser sets `main.version` via ldflags).

1. Confirm `git status --porcelain` is empty, then `git switch -c release/NEXT_TAG origin/main`.
2. Edit only the confirmed README lines and commit as `chore(release): prepare NEXT_TAG`.
3. Push, run `gh pr create --base main` filling `.github/PULL_REQUEST_TEMPLATE.md`, and end the turn with the PR URL.
4. When the user reports it merged, run `git fetch origin main`, then set `TARGET_SHA` to `gh pr view <N> --json mergeCommit --jq .mergeCommit.oid`. If `git log <old TARGET_SHA>..TARGET_SHA --no-merges` shows commits other than the prep commit, show them and re-confirm the notes. Re-run the Phase 1 CI check for the new `TARGET_SHA`.

### Phase 5 — Tag hand-off

1. Confirm `git ls-remote origin refs/tags/NEXT_TAG` succeeds and prints nothing and `git rev-parse -q --verify refs/tags/NEXT_TAG` fails (no stale local tag).
2. From the top of the checkout, run `.github/scripts/check-noshow-schemas-before-tag.sh . TARGET_SHA`. It fetches `main` and its merge queue and compares noshow's report schemas, because a tag freezes them and `main` may have changed one since `TARGET_SHA` was picked, or be about to. Unless it exits 0, stop and follow [./references/tag-handoff.md](./references/tag-handoff.md).
3. Show this command, ask "May I run this command to tag and push NEXT_TAG?", and end the turn. If npm is switched on (`js/coach/README.md`, "Release to npm"), say in the question that the tag also publishes six npm packages, which nobody approves and which can never be replaced. If you can't tell, say that it may. The command repeats the check, because `main` can also move while the user decides:

   ```sh
   .github/scripts/check-noshow-schemas-before-tag.sh . TARGET_SHA &&
     git tag -a NEXT_TAG TARGET_SHA -m "NEXT_TAG" &&
     git push origin NEXT_TAG
   ```

4. After the user approves, run exactly that command. If it fails, stop and follow [./references/tag-handoff.md](./references/tag-handoff.md).
5. Run the check of step 2 once more. The tag is public now, so exit 1 no longer stops the release: carry on, and tell the user at once what the check found and the repair in [./references/tag-handoff.md](./references/tag-handoff.md). On exit 2, run it again; if it still fails, tell the user that this last look is missing.
6. Poll `gh run list --workflow=release.yml --branch NEXT_TAG --json databaseId --jq '.[0].databaseId'` until it prints an ID. Then wait for the job `release` alone, which takes several minutes: repeat `gh run view <id> --json jobs --jq '.jobs[]|select(.name=="verify-release-commit" or .name=="release")|[.name,.status,.conclusion]|@tsv'` until `release` is completed. Do not wait for the whole run, because its npm jobs go on for longer, and Phase 7 follows them.

If `verify-release-commit` or `release` fails, or the release lacks archives, stop and follow [./references/tag-handoff.md](./references/tag-handoff.md).

### Phase 6 — Replace the changelog body

1. If `NOTES_FILE` no longer exists (a long PR wait can outlive the temp directory), rewrite it from the notes the user confirmed.
2. `gh release view NEXT_TAG --json assets --jq '[.assets[].name]'` lists `coach_darwin_arm64.tar.gz`, `coach_darwin_x86_64.tar.gz`, `coach_linux_arm64.tar.gz`, `coach_linux_x86_64.tar.gz`, `coach_windows_x86_64.zip`, `checksums.txt`, and `checksums.txt.bundle`.
3. `gh release edit NEXT_TAG --title "NEXT_TAG — <headline>" --notes-file NOTES_FILE`
4. Compare `gh release view NEXT_TAG --json name,body` with the approved title and `NOTES_FILE`. Allow only a trailing newline difference in the body. Keep the draft if verification fails.
5. Delete `NOTES_FILE` after the copy matches. Try the pinned command in a disposable repository with the prerequisites described in the notes. Report any installation or output discrepancy separately from publication. Get approval before changing published copy.

### Phase 7 — npm, only if it is switched on

`gh run view <id> --json jobs --jq '.jobs[]|[.name,.conclusion]|@tsv'` lists the jobs of the release run. If `npm-pack` was skipped, npm is switched off: say so and finish. The GitHub release stands whatever happens here.

1. The npm jobs publish without an approval. Never publish or move a tag yourself. Watch them with `gh run watch <id> --exit-status`, in the background or with a 600000 ms timeout, and start it again while the run goes on. On a failure, follow the npm rows of [./references/tag-handoff.md](./references/tag-handoff.md).
2. After `npm-latest` succeeds, `npm view @lousy-agents/coach dist-tags` shows `NEXT_TAG`'s version as `latest`. A pre-release moves `next` and `pre-release`, and never `latest`.

### noshow-scan's packages, only if they are switched on

If `noshow-npm-pack` was not skipped, `release.yml` also publishes `@lousy-agents/noshow-scan` (`js/noshow-scan/README.md`, "Release to npm"). Start the run of `noshow-install-desktop.yml` on the commit to release before you tag. A reviewer approves `noshow-npm-publish` and later `noshow-npm-latest`, so the run waits for a person: judge coach's `npm-*` jobs on their own, and do not wait for the whole run. Never approve for the user.

## Done when

- An annotated tag `NEXT_TAG` on the confirmed `TARGET_SHA` exists on `origin`.
- The `release` job succeeded and the GitHub Release has every asset listed in Phase 6.
- The published title and body match the approved copy.
- If npm is switched on, `npm-latest` succeeded.
- The final message leads with the release URL, then lists anything skipped or left for the user (for example, an earlier release whose body is still a GoReleaser changelog).
