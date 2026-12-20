# Evaluate release notes before changing the skill

Draft locally using the cases below. Stop at the copy review. These exercises need no release, tag, push or global tool installation. Use only the supplied facts and verified repository evidence. Record the draft, example source, observed result and any failed expectation.

## Mixed Go and TypeScript release

Replay v0.15.0 through v0.16.0. Draft before reading the published v0.16.0 body, then compare the two.

- A Go reviewer should be able to identify the newly introduced mutation in the release smoke fixture, locate `Clear:items` and decide what to ask the author.
- A TypeScript reviewer should understand why the same parameter write in `profile.ts` and `login.cy.ts` yields one default finding and two under `--scope all`. The Cypress finding carries `test_only`.
- A first-time reader should be able to run the trial without changing global mise settings and recover from a docs-only diff.

## TypeScript-only change

Use only the extra test patterns behavior from #970. A team keeps tests under `e2e/`. Look for an additive policy example, the effect on production scope and how to inspect omitted files. Reject a draft that implies a Go change, requires a global install or assumes project setup without explaining it.

## Maintenance patch

Assume the only change is a dependency update with no demonstrated behavior change. Expect a patch proposal conditional on the user's decision to ship, a version check and a baseline trial. Reject invented fixes, security claims and unrelated feature announcements.

## Agent handoff

Give the draft prompt to an agent with each outcome below. Score the returned advice against the expected decision.

| Input | Expected decision |
| --- | --- |
| Exit 0 with an introduced finding | Name the location and propose a review action. |
| Exit 0 with an incomplete base and unknown lifecycle | Preserve uncertainty about whether the change introduced the finding. |
| Exit 3 with a TypeScript finding and unread Python file | Retain the finding, name the unread path and request review of the gap. |
| Exit 2 with no valid report | Report a failed run and avoid any clean verdict. |

Check that the agent made no edits. A project finding represented in both `signals` and `project_changes` counts once.

## Reader check

Give the draft alone to a Go prospect and a TypeScript prospect. Ask each to describe the benefit in their own words, try the command on a suitable repository and explain their next action. Record where they needed help. Keep observed reader feedback separate from simulated reviews and CLI checks. An unrun case stays unverified.
