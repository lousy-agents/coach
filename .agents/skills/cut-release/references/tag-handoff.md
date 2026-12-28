# Tag hand-off failures

Recovery goes through the CI `release` job (see Hard stops in `SKILL.md`).

| Case | Action |
| --- | --- |
| `NEXT_TAG` already exists on `origin` | Stop before tagging. Report it with `git show NEXT_TAG --no-patch` and ask whether to pick the next version. |
| A stale local `NEXT_TAG` exists | Report where it points. The user decides whether to delete the local tag. |
| The schema check exits 1 before the tag is pushed | The tag would freeze a noshow report schema that `main` has changed, or that breaks the rules for schemas. Report the files it lists. If a change in the merge queue would change them, wait until it has merged or left the queue, then run the check again. If the queue on GitHub does not list that pull request, its branch was left behind: ask the user to delete the `gh-readonly-queue/main/` branch that the check names. In every other case, run the check on the tip of `origin/main`. If that exits 0, start again from Phase 1 with that commit: show the commits it adds, and confirm the notes again. If it fails too, `main` needs a merged pull request that does what the message says first. |
| The schema check exits 2, or its script is missing | It could not compare, so nothing is known. Report its message and do not tag. Run it again after a network failure. If the script is missing, go to the top of the checkout. If it is missing there too, the checkout is older than the check: update it to `origin/main`. |
| The check passed but `git tag` failed | No tag was made. Report git's message. If git has no name or email for the tagger, ask the user to set them. Then ask again to run the command of Phase 5, whole. |
| The tag was made but the push failed | Follow [After a failed push](#after-a-failed-push). |
| The schema check exits 1 after the push, for the merge queue | The release is sound. Leave the tag, and don't stop the release run. Ask the user at once to take the pull request that the check names out of the queue. It has to keep the released files, and add a folder for a new `spec_version` beside them. Then run the check again. |
| The schema check exits 1 after the push, for `main` | The release is sound, and `main` is not: its CI and every pull request now fail. Leave the tag, and don't stop the release run. Offer a pull request that puts each listed file back with `git checkout NEXT_TAG -- <file>`. If `main` had edited it, the edit moves to a new `spec_version` (`docs/noshow/spec.md`, Versioning). |
| A lightweight tag was pushed | Stop. Report it and leave it in place; the user decides what to do with it. |
| The `verify-release-commit` job failed | The tagged commit is not on `main`, or no `ci.yml` run passed on it (#1397). Report the job's message and the runs it lists. Do not rerun the release workflow to get past it. If `main`'s run was cancelled, the user may re-run that `ci.yml` run and then re-run the release workflow. Otherwise start again from Phase 1 with a tested commit and the next version: a rule on the repository keeps release tags from being moved or deleted. Use the last published release as `PREV_TAG`, not the tag that failed, or the notes miss everything since. |
| The `release` run failed before GoReleaser created the release | Read the failing step with `gh run view <id> --log-failed` and report it. Offer `gh run rerun <id> --failed` only for a transient failure (network, runner) and only if the user agrees. |
| The release exists but assets are missing, or a rerun is otherwise needed | Stop and report which assets are missing. A rerun reruns GoReleaser, which collides with the assets already uploaded, so the user decides whether to delete the release (never the tag) and fix the workflow or `.goreleaser.yaml` before rerunning. The rerun needs no schema check: the tag already decides which schemas the release holds. |

## After a failed push

The tag exists in this checkout. First find out whether it reached `origin`:

```sh
git ls-remote origin refs/tags/NEXT_TAG && git rev-parse refs/tags/NEXT_TAG
```

- **It fails:** `origin` can't be reached, so nothing is known. Try again later.
- **It prints the same ID twice:** the push went through. Go on with Phase 5, after the push.
- **It prints two different IDs:** someone else released this version. Stop, report both, and change nothing on their release.
- **It prints one ID:** only the local tag exists. Ask to run the command below. It checks the schemas again, because `main` may have moved since.

```sh
.github/scripts/check-noshow-schemas-before-tag.sh . TARGET_SHA &&
  git push origin refs/tags/NEXT_TAG
```

If this check exits 1, follow its row above. Before you start again from Phase 1, ask the user to delete the local tag.
