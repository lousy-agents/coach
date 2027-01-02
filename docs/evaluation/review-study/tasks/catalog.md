# Task shapes from past work

> **Go: replaced.** What this page says about Go describes the first set of Go tasks. Since 1 January 2027, `go-01` to `go-08` follow [mistakes in public projects unrelated to Coach](go-mistakes.md). The TypeScript part still holds.

What the synthetic tasks of the [review study](../design.md) are modelled on: changes really made in repositories of the same owner. The specifications are in [`go.md`](go.md) and [`typescript.md`](typescript.md). Every program, name and request there is written fresh; no code or text was copied.

Read on 2026-12-31. Counts are of commits on each default branch, merges left out.

## Repositories

"Source" is non-test Go or TypeScript, without `dist`, `vendor` and agent definitions.

| Repository | Public | Licence | Source lines | Commits touching source / all | Used for |
| --- | --- | --- | --- | --- | --- |
| lousy-agents/coach | Yes | BSD-2-Clause | About 127,000 (nearly all Go) | Go 1,182, TypeScript 105 / 3,507 | Go |
| zpratt/lousy-agents | Yes | BSD-2-Clause-Patent | About 34,200 TypeScript | 286 / 1,935 | TypeScript |
| zpratt/lousy-iam | Yes | MIT | About 4,900 TypeScript | 31 / 135 | TypeScript |
| lousy-agents/lousy-docs | Yes | MIT | About 4,000 TypeScript | 69 / 875 | Read, no task yet: mostly browser UI, which needs a browser to prove |
| zpratt/infra-diff | Yes | MIT | About 280 TypeScript | 11 / 37 | The TypeScript pilot only: small, and close to lousy-iam |
| zpratt/lousy-api-eval | Yes | MIT | 21 lines, the rest is tests | 1 commit touches source | Read, no task: it holds tests for programs that live elsewhere |

**Go rests on Coach alone.** None of the others holds Go. The Go tasks therefore copy the style of one codebase, and that is the codebase of the tool under test. The Go tasks from unrelated projects are what limits this. The TypeScript tasks have no such counterweight: all twelve are modelled on lousy-agents and lousy-iam.

## Size of a change

Changed source lines and files per commit, as quartiles.

| Repository, language | Commits | Lines: 25% / half / 75% | Files: 25% / half / 75% | Commits that also change tests |
| --- | --- | --- | --- | --- |
| coach, Go | 1,182 | 16 / 44 / 121 | 1 / 2 / 5 | 64% |
| coach, Go, `feat` only | 114 | 67 / 204 / 586 | 2 / 4 / 9 | |
| lousy-agents, TypeScript | 286 | 18 / 66 / 226 | 1 / 2 / 5 | 75% |
| lousy-agents, TypeScript, `feat` only | 49 | 109 / 291 / 720 | 3 / 5 / 9 | |
| lousy-iam, TypeScript | 31 | 10 / 45 / 156 | 1 / 3 / 5 | 84% |

A task of 100 to 250 lines in two to five files is therefore a normal feature here.

## How work was requested

Issues, by the shape of their text (matched by length and by the words "shall" or "acceptance criteria"):

| Repository | Title only | Short note | Long report | Specification with acceptance criteria |
| --- | --- | --- | --- | --- |
| coach | 1 | 18 | 334 | 237 |
| lousy-agents | 16 | 32 | 27 | 64 |
| lousy-iam | 0 | 2 | 1 | 8 |

Nearly all were written or filed by the owner, and most commits in coach were written by a coding agent. The specifications use four request styles after this: **one line**, **short note**, **report** (problem, evidence, ask) and **criteria** (objective and requirements).

## What later corrections fixed

From two random samples of `fix` commits (seed 20261231: 70 of 515 eligible in Go, 70 of 158 in the TypeScript repositories), and from the review comments on the pull requests that the tasks name. One reader sorted them, so the order is a judgement and no rates are given. Dependency updates, wording and styling are left out.

| Problem that a later change fixed | Seen in | Example |
| --- | --- | --- |
| One path skips a rule that its sibling follows, such as a dry run that still writes in one of three places | Both | lousy-agents `ce65268a` |
| Two kinds of failure reported as one: missing and unreadable, too large and failed | Both | coach `a1bb2e1e`, lousy-agents `42e14f8d` |
| A limit on the wrong thing, or reported too late | Both | coach `068500d7`, lousy-agents `50c83aef` |
| A wait or a read with no limit | Go | coach `5760b033` |
| A default overwrites a value the user gave | TypeScript | [lousy-iam #30](https://github.com/zpratt/lousy-iam/pull/30) |
| Output breaks its contract: `null` for an empty list, a stack trace inside JSON | Both | coach `5c0233dd`, lousy-agents `5d8e4dd8` |
| Input accepted without a check: a file where a directory is needed, an empty string, a prototype key | TypeScript | lousy-agents `1711fb55`, `e4cc0c01` |
| Settings read from the wrong directory | TypeScript | lousy-agents `802854c4` |
| Order depends on the machine, the map or the clock | Both | lousy-agents `3ae1292a`, coach `f03409ae` |
| A resource left open on an error path | Both | [coach #122](https://github.com/lousy-agents/coach/pull/122), lousy-iam `f7623bf` |
| A shutdown or a cancel mistaken for another failure | Go | [coach #125](https://github.com/lousy-agents/coach/pull/125) |

## How the shapes were chosen

- The most common kinds of feature first: a new flag or output format, a new setting, a listing or walk, a call to another system, a change to an existing file, an endpoint, a worker.
- **Left out:** changes to Coach's own rules, their fixtures and the evaluation module, and any change whose message says that it fixes something Coach reported.
- Nobody ran Coach on a candidate, and no shape was kept or dropped for what Coach would say about it.
- Each specification lists where every problem class of the [design](../design.md#6-ground-truth) would fit. That list comes from the design's classes, not from Coach.
- Work from a private project is marked "private" and carries over as a generic shape only. None is used so far.
