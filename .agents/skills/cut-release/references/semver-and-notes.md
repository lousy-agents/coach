# SemVer and release notes

## Bump table

| Signal in the Phase 2 research | Bump |
| --- | --- |
| New user-visible command, flag, signal ID, or platform path | MINOR |
| Bug, reliability, or security fix with no new capability | PATCH |
| Behavior break on 0.x | MINOR, and the notes say what broke and how to adapt |
| Only excluded types | See Phase 2 step 5 |
| Only `fix(deps)` bumps | PATCH, and only if the user wants a cut for them |

## Reader and evidence

Write for someone deciding whether to try Coach on a Go or TypeScript change and for the agent they may ask to review it. Use [v0.16.0](https://github.com/lousy-agents/coach/releases/tag/v0.16.0) as the format reference. Verify each claim against the release candidate because capabilities and defaults change.

Pick a decision the release helps the reader make. Show the input, a verified result and the next action. Use a small disposable repository outside the checkout or a passing acceptance scenario at `TARGET_SHA`. Keep the command, fixture and observed output with the approval evidence. Identify illustrative scenarios as examples. Omit unsupported claims about speed, adoption or accuracy.

For a Go diff, the repository's release smoke fixture gives a repeatable starting point. From a clean source tree at the target revision, substitute an absolute, fresh temporary directory for `TRIAL`.

    .github/scripts/build-smoke-fixture.sh testdata/release-smoke TRIAL/repo
    mise exec -- go build -o TRIAL/coach ./cmd/coach
    (cd TRIAL/repo && ../coach codesignal --base HEAD~1)

A local build identifies itself as a development build. Verify the pinned installation separately after publication. For a TypeScript scope change, compare the same operation in production and test files under the default scope and `--scope all`. Check project prerequisites before promising project results.

## Release structure

Use the GitHub title `NEXT_TAG — <benefit>`. Open the body with a concrete review question or decision and what the release helps the reader do. Skip internal release labels. Use these sections in order.

1. **`## What’s new`**. Group related changes by benefit. Give each affected language a relevant example when the evidence supports it. Explain the output in plain language and put prerequisites, boundaries, changed defaults and migration steps beside that example. A single-language release needs only that language. For a dependency patch, describe the verified effect or scope of maintenance without inventing a feature.
2. **`## Try it`**. Give one copyable, pinned trial, its prerequisites, what to look for and what to try after a quiet result. Prefer a one-off run that preserves global tool settings. Exercise the headline capability. For a dependency-only patch, check the version and run a baseline.
3. **`## What you can trust`**. Explain what a developer can inspect and what an agent should check before reporting success. State the experimental 0.x local CLI scope and the advisory meaning of findings. Distinguish local analysis from what a hosted agent may transmit. Explain what remains uncertain in terms of the decision at hand.
4. **`## Binaries`**. Check platform names against the release configuration. Include `checksums.txt` and the cosign bundle `checksums.txt.bundle`.
5. **`## Related`**. Link relevant issues, the previous release and any setup guide a new user needs. Pin repository links to the release tag.

### Example trial and handoff

For a diff release, start in a Git repository with mise and at least two commits.

    mise exec github:lousy-agents/coach@NEXT_TAG -- coach codesignal --base HEAD~1

Explain the introduced count. If the last commit changed only documentation, suggest replacing `--base HEAD~1` with `--baseline --top 10`. Adapt the trial to the release.

For a review workflow, include a reusable instruction under What’s new. For example, with Coach installed and uncommitted changes present, offer this prompt.

> Run `coach codesignal --worktree --format json --fail-on-incomplete-coverage --no-interactive`. Report `scope.tool_version`, new findings with locations and any unknown classifications. Check findings even on exit 0. On exit 3, show `incomplete_causes` and name what still needs review. Report other failures. Suggest the next step and wait before editing.

## Quality gate

Read the proposed title and body without the commit log. Revise until the answers are clear.

- Can a new reader tell which review decision this release helps with and whether it applies to their language?
- Can they run the pinned trial, recognize a meaningful result and choose what to do next? Does each excerpt match its evidence?
- Can an agent follow the handoff without silently changing code or policy? Does it distinguish findings, gaps and failed runs?
- Does `## What you can trust` explain what readers can verify? Are important caveats near the relevant claims?
- Are the sections in order, commands and links pinned, and internal commit subjects, merge messages and SHAs absent?

Use the evaluation cases linked from SKILL.md when changing this guidance.
