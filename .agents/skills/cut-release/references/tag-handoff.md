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
| The `verify-release-commit` job failed | The tagged commit is not on `main`, or no `ci.yml` run passed on it (#1397). Report the job's message and the runs it lists. Do not rerun the release workflow to get past it. If the only job that the message names under `main`'s run is `npm-install (darwin-arm64, …)`, as cancelled, it never finished on a Mac, most often because GitHub had none: the user re-runs that job in `main`'s run until the whole run is green, and then re-runs the release workflow (`docs/development/validation-and-ci.md`, `status`). The tag and its version stay. If `main`'s run was cancelled with other jobs unfinished, the user may re-run that `ci.yml` run and then re-run the release workflow. Otherwise start again from Phase 1 with a tested commit and the next version: a rule on the repository keeps release tags from being moved or deleted. Use the last published release as `PREV_TAG`, not the tag that failed, or the notes miss everything since. |
| The `release` run failed before GoReleaser created the release | Read the failing step with `gh run view <id> --log-failed` and report it. Offer `gh run rerun <id> --failed` only for a transient failure (network, runner) and only if the user agrees. |
| The release exists but assets are missing, or a rerun is otherwise needed | Stop and report which assets are missing. A rerun reruns GoReleaser, which collides with the assets already uploaded, so the user decides whether to delete the release (never the tag) and fix the workflow or `.goreleaser.yaml` before rerunning. The rerun needs no schema check: the tag already decides which schemas the release holds. |
| `npm-pack` failed because a signature or digest does not match | Read cosign's own message above the failure first. If cosign only couldn't reach a server, the user re-runs the failed jobs. Otherwise the files on the public GitHub release may have been changed: stop, report it as a possible attack on the release, and do not re-run. Nothing went to npm. |
| `npm-pack` failed for another reason, or `npm-publish` failed | The GitHub release is sound, and npm users still get the version before it. Report the message. After the cause is gone, the user re-runs the failed jobs; packages that npm has are skipped. If a later version is out by then, `next` goes back, and the user points it forward again. If npm asks for a sign-in, the package's trusted publisher is missing, wrong or expired: fix it on npm, and never add a token. If npm says that a version is staged, someone staged it by hand: find out who, and the user rejects it on npm. If npm says that it has a version and never shows it, the number is used up: the main package was not sent, so release a patch. |
| `npm-visible` failed because its time passed | npm has not shown the packages that the message lists. The user re-runs the failed jobs. If npm still does not show one, they re-run the job `npm-publish`: "Re-run failed jobs" leaves it out, because it succeeded. If npm never shows the main package, its number is used up: release a patch. |
| A job says that a version is public with other content | Someone else published that version. Stop and report it as a possible attack. Do not re-run. |
| `npm-install-published` failed | The job's name gives the platform. `latest` did not move, so a plain install with a current npm does not get it. Yarn 4 with a version range can, and so can npm on an old Node.js. Report the error. After a network or runner failure, or "npm shows no …" or "npm installed no …", the user re-runs the failed jobs: npm was slow to show a package that exists. If it fails that way again, read the `http fetch` lines above the message: they name what npm met. If the message says that npm sent content that does not match its published integrity, stop and report it as a possible attack. Do not re-run. If the package is bad, the user deprecates it right away: follow "Take back a bad version" in `js/coach/README.md`. |
| `npm-latest` failed, or was cancelled because three releases waited for it | The version is public and tested, and `latest` may have moved on some packages. That harms nobody, because the main package names exact versions. Report the message. The user re-runs the failed jobs, unless a later version is out. If npm refuses again, the user moves the tag by hand on all six, the main package last: `npm dist-tag add <package>@<version> latest`. For a pre-release the tag is `pre-release`, never `latest`. |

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
