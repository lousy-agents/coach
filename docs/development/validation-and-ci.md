# Validation and CI

Reference detail behind AGENTS.md's Validation section. AGENTS.md carries the
rules and the traps; this page carries the shape and the measurements, which an
agent can otherwise derive from `mise.toml` and `.github/workflows/ci.yml`.

## Local task closure

`mise tasks` lists every task with its description. The composites:

| Task | Closure | Runs the sidecar suite? | Runs wasm? |
| --- | --- | --- | --- |
| `ci-gate` | gofmt / go-vet / style | no | no |
| `ci-fast` | Go slice + agent-tooling suites, sidecar built first | yes | no |
| `ci` | `ci-go` + `js-ci` | no — sidecar is not built first | no |
| `ci-all` | sidecar, then `ci-go` + `js-ci` + `wasm-build` + `vulncheck` | yes | yes |

`ci-all` reaches `js-install` through `project-sidecar-build`, so the sidecar and TypeScript-backend specs do run inside `test` rather than being absent. What `ci-all` lacks is the proof: `test` carries no `-ginkgo.fail-on-empty`, so those specs skip gracefully when their compiler preconditions fail and `ci-all` stays green anyway. The `projectmodel-sidecar` and `ts-project-backend` leaves add that flag, which is what turns a silent skip into a failure. Run `mise run ts-project-backend-acceptance` directly when you touch `cmd/coach` or `internal/codesignalcli`; it needs `strace` on PATH, because the specs assert on the analyzer subtree's file syscalls.

Gaps `mise run ci` alone does not close, which is why `ci-all` exists:

- `wasm-build` is in no task's closure except `ci-all`, so a `GOOS=js GOARCH=wasm` break passes `ci`.
- `vulncheck` is the same shape: a required leaf, present in `ci-all`, absent from `ci`, `ci-go`, `ci-fast`, and `ci-gate`. It calls the vulnerability database and loads the whole module, which is the wrong cost for the smoke check and the edit loop.
- `noshow-latency` is a required leaf in no composite at all, `ci-all` included: a laptop that builds or tests something else at the same time would fail it. Run it by hand on a quiet machine.
- `ci` runs `test` before anything builds the sidecar, so `pkg/projectmodel`'s
  TypeScript sidecar acceptance suite skips silently unless Node and the binary
  are already present. A green `ci` does not mean that suite ran.

`ci-gate` deliberately runs no tests, no `tidy-check`, and no `vulncheck`.
`tidy-check` rewrites `go.mod`/`go.sum` in place, and a smoke check should not
mutate the tree. `vulncheck` is a network scan of the whole module, not a
check that finishes in seconds.

`ci-all` deliberately excludes `test-acceptance-fast` (its ambient-credential
preflight cannot pass where `GITHUB_TOKEN`/`GH_TOKEN` or `~/.aws/config` are
present, and `test` already runs every acceptance suite unfiltered) and
`platform-smoke` (Docker plus live services), which has no local equivalent at
all. No local composite pins Node 26 either, so `ts-project-backend-node26` is
reproducible locally only by writing that `mise.local.toml` yourself.

## Why the exhaustive gate is not local

A serial local `ci-all` measured ~910s on a CCR container. CI proves a strict
superset — the same atomic tasks as parallel leaf jobs, plus `platform-smoke` —
in ~426s wall clock, on compute that is not the session's.

`cmd/coach` dominates `mise run test`'s wall time: `go test -race ./cmd/coach/...`
measured ~239s, of which roughly 180s is deliberate blocking on
`tsSidecarWallTime` (60s, `internal/codesignalcli/ts_project_backend.go`) and
`snapshotGitTimeout` (30s, `internal/codesignalcli/revisionfs/git_reads.go`), each
paid twice across the project-backend and no-findings-verdict acceptance specs.
Read `ci-fast` as "narrower than CI", not as "quick".

## Noshow's latency budgets

`pkg/noshow` runs in hooks on every edit, so its calls have budgets (#1363, section 6). Three checks hold them, all in
`pkg/noshow/latency`:

- **Allocations**, in every test job. A count hardly differs from run to run or from machine to machine, so it shows a
  rise of 2 in 100, or of 20 allocations in a small call, where that is up to 8 in 100. When a
  change needs more, set the pin to the new count in that change and say why.
- **Wall time**, in the CI job `noshow-latency` alone. It shows a call that is over its budget, and not a small slowdown:
  a runner can be twice as fast as the next.
- **The commit before**, in the same job. Both commits' calls are timed in turns on one runner, and a call whose median is
  over 1.5 times the median on the commit before fails, even within its budget.

| Call | Budget p50 / p95 | The job fails when the p95 is above |
| --- | --- | --- |
| Check one file, before or after an edit | 2 / 5 ms | 7.5 ms, in two sets of 20 runs |
| The same as a hook in its own process, before a small edit of the root `CLAUDE.md` | p95 5 ms more than the check | 10 ms, in two sets of 20 runs |
| Full scan of up to 5,000 entries | 50 / 100 ms | 150 ms |
| Full scan of 50,000 entries with `Input.ParallelReads`, for four kinds of repository | 200 / 300 ms | 450 ms |

A second set of 20 runs is made only when the first is over the limit, and then decides alone. A runner that stalls for a
few milliseconds can spoil one set of so short a call, and a call that is really too slow spoils both.

The job prints each median beside its p50 budget and never fails on it. On many of GitHub's runners these miss theirs: a
check before an edit of a package's `CLAUDE.md` or `AGENTS.md` or of a skill, a full scan of 5,000 entries with many links,
and on the slower ones a full scan of 50,000 in deep Java modules. The job also prints, with no limit, how long a scan of
50,000 takes without `ParallelReads`, which misses the budget (#1509), and how long the hook takes for each kind of file: a
package's `AGENTS.md` can take over 10 ms on a slow runner (#1516).

The job also builds noshow with a wait in `Run` and requires every one of those limits to fail, so that it cannot turn
into a check that passes everything. The comparison also times each call of this commit three times over, and requires
every one to be seen as slower. That shows that the timing and the verdict work. `mise run noshow-bench` benchmarks the same calls as text for benchstat.

When a budget fails:

1. Run `mise run noshow-latency` on your machine, for your change and for the commit before. If both fail, your change is
   not the cause: main is too slow, or the machine is.
2. Read the CPU profile of the call with `go tool pprof -top FILE`. The failure names the file. In CI, download it from
   the run's `noshow-latency-profiles` artifact.
3. Make the call faster. An accepted slowdown does not raise a budget; only the maintainer does.

### The comparison with the commit before

`mise run noshow-latency-compare` runs it. The commit before is:

| Where | Compared with |
| --- | --- |
| A pull request | main, as the first parent of the merge commit that CI checks out |
| The merge queue | the commit ahead in the queue, or main |
| A push to main, or a run by hand on a branch | the commit before it, so only the last commit of a branch |
| A developer's machine | the commit where the branch left `origin/main` |

`COACH_NOSHOW_LATENCY_BASE` names another commit by its full SHA. The timing code is this commit's own on both sides, so
the commit before needs none. Only where it does not build against that commit's `pkg/noshow` does that commit's own code
time its side. A call that the commit before cannot make is skipped, and the output says so. Both sides are built with
this commit's Go, so the comparison shows nothing about a change of Go version, and the hook program is only held to its
budget.

When a change needs the time, accept the slowdown in that change: add an entry to
`pkg/noshow/latency/accepted-slowdowns.json`. The failure prints the entry to add. This is the one way.

```json
[{"call": "a full scan of 5,000 entries", "times": 2.2, "reason": "#<issue>: <what the time buys>"}]
```

`times` is how many times as slow the call may be, and the call's budget still holds. An entry counts only in the change
that adds it: once the commit before has it with the same `times`, the usual 1.5 applies again, even if its reason was
corrected. A call has one entry, so a later one replaces it. A change that takes back a speed-up is a slowdown too, and
needs an entry.

If the commit before does not build with either commit's timing code, the step fails with the compiler's message. Fix
main first. On your machine, `COACH_NOSHOW_LATENCY_BASE` can name an older commit that builds.

## Running tests under CI's conditions

A spec can pass in an agent sandbox and fail in CI because the two differ (#733):

| Input | CI (`ubuntu-latest`) | Agent sandbox |
| --- | --- | --- |
| User | `runner`, not root | root |
| HOME and user-level git config | a fresh HOME with no git identity | the user's global config, with an identity and commit signing |
| git | floats with the runner image: 2.55.0, then 2.56.0, then 2.56.1; the three `distro-git` legs run Ubuntu 24.04's own 2.43.0 | 2.43.0 |

`mise run acceptance-ci-env` runs Go tests under CI's conditions. Pass packages
after `--`; the default is `./...`:

```sh
mise run acceptance-ci-env -- ./cmd/coach/...
```

A leading `ginkgo` runs `go tool ginkgo` with the arguments after it in place of
`go test`, as the `distro-git-coach` and `distro-git-policy` legs do:

```sh
mise run acceptance-ci-env -- ginkgo -p --timeout=25m --skip-file=policy_ ./cmd/coach -- -test.timeout=25m -test.paniconexit0
```

It runs the tests as a non-root user. Run as root, it runs them as `nobody`, over
copies of the repository (with `.git`) and of the mise toolchains on PATH,
readable by `nobody`'s group only. It also gives `nobody` its own copy of the
module cache, made once per `go.sum`. All of these are cached under
`$COACH_CI_ENV_CACHE` (default `$TMPDIR/coach-ci-env-<uid>`); an existing cache
root must be owned by the running user and writable by no one else.
Run as root, it needs a normal clone. In a linked worktree `.git` is a file
that points into the main repository's `.git`, which the copy does not include
and `nobody` may not be able to read, and `go build` then fails with
`error obtaining VCS status`.

It gives the tests:

- an empty HOME, `XDG_CONFIG_HOME` and `GIT_CONFIG_GLOBAL`, with the Go caches
  named outside HOME, and a `TMPDIR` of their own, which `go test` writes its
  build directory into before the tests start;
- the system git config as it is;
- no git configuration or identity carried in the environment
  (`GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_*`, `GIT_CONFIG_PARAMETERS`,
  `GIT_AUTHOR_*`, `GIT_COMMITTER_*`), which CI does not set;
- CI's PATH, the mise toolchain, with the checked git first.

The runner image's git floats, and the task is pinned. `COACH_CI_GIT_VERSION` in
the task's `env` in `mise.toml` is the one place that git's version is stated;
bump it when the runner image's git moves. The `distro-git` leg states its own,
2.43.0, in its job's `env` in `ci.yml`, because it runs Ubuntu 24.04's git, which
does not move. The task prints the git it used. It takes that git from
`COACH_CI_GIT`, or from PATH. When that git is not the pinned version, it exits
non-zero and names both versions, and runs no test.
`COACH_CI_GIT_ALLOW_MISMATCH=1` runs the user and HOME legs anyway, and prints
`WARNING: the git-version leg was NOT covered`. An agent sandbox cannot build the
runner image's git, so a sandbox run of the task uses
`COACH_CI_GIT_ALLOW_MISMATCH=1`. A sandbox whose git is 2.43.0 can run the
`distro-git` leg's conditions in full, with the program the task runs, because
the task's own pin wins over the caller's:

```sh
COACH_CI_GIT_VERSION=2.43.0 mise exec -- go run ./cmd/acceptance-ci-env -timeout 25m ./...
```

The `ts-project-backend` specs need `js/semantics/node_modules`, which CI's job
installs with `mise run js-install` before it runs them. To run the same
specs under the pinned git, install first, then pass the job's label filter.
This runs them serially through `go test`, not as the job's three
`go tool ginkgo -p` shards, so it selects the same specs but takes longer:

```sh
mise run js-install
mise run acceptance-ci-env -- -race ./cmd/coach/... ./internal/codesignalcli -run Acceptance -args -ginkgo.label-filter=ts-project-backend -ginkgo.fail-on-empty
```

When `node_modules` is installed, the task copies it into its repository copy
(following links) and says so. When it is missing, a run whose label filter
selects `ts-project-backend` is refused, naming `mise run js-install`; any
other run says that those specs will skip.

A spec that cannot build its state as root, such as a mode 000 file, skips
under root and says that `mise run acceptance-ci-env` runs it as non-root. The
task sets `COACH_REQUIRE_NONROOT=1` for the tests it runs, and a spec that
reads it, such as `pkg/noshow`'s unreadable-directory spec, fails there
instead of skipping, so a run that lost its non-root user cannot pass without
the spec. A test
that needs a newer git than the one running skips, naming the version it
needs.

## Cross-language acceptance gates

A gate whose acceptance criteria assert on the rendered CLI report across both
the Go and TypeScript project backends runs the mandatory Validation Suite plus
`mise run test-acceptance-fast` directly, rather than only through `mise run test`.
That layer is named and scoped in
[`docs/architecture/acceptance-harness.md`](../architecture/acceptance-harness.md)
and carries its own preflight guard (`go run ./cmd/acceptance-guard-preflight`),
independent of the wider `test` superset.

In a credentialed environment, `test-acceptance-fast`'s ambient-credential
preflight refusal is the documented, expected result, not a gate failure —
`mise run test` already ran the same `*Acceptance` suites unfiltered.

## The test-only rule override

`pkg/codesignal` holds a test-only override of rule thresholds and detectors,
selected by the build tag `coach_eval_override` and driven by the
`COACH_EVAL_OVERRIDE` environment variable (coach#809). The untagged files carry
three functions that return their input, so a release build holds none of it: an
acceptance spec builds `./cmd/coach` the way `.goreleaser.yaml` does and checks
the binary for the override's banner and variable name, and a guard spec fails
if `.goreleaser.yaml` names the tag or declares `tags`, `flags` or `ldflags`.
A default `go vet ./...` skips the tagged files, so `mise run go-vet` also vets
`./pkg/codesignal/...` and `./cmd/coach/...` with the tag.

Disabling a rule drops its signals and project changes only. Diagnostics the
rule's evaluator returns, such as `project_layer_bypass_coverage_incomplete`,
stay in the report: they describe the analysis, not a finding, so a mutation run
still shows that the rule's coverage was incomplete.

## GitHub Actions shape

GHA is a parallel scheduler of atomic `mise run <task>` steps. The local
`ci` / `ci-fast` / `ci-all` composites are serial bundles of the same tasks; the
workflow does not invoke those composites.

Twenty-one independent leaf jobs plus a `status` aggregator:

- `verify` — `ci-go`'s steps, with `test-rest-packages` for `test`: gofmt / go-vet /
  tidy-check / acceptance-style-check / source-layout-check /
  noshow-windows-vet / noshow-spec-history / noshow-released-schemas /
  test-rest-packages / test-examples.
  `test-rest-packages` runs every package's tests but `cmd/coach`'s.
  `noshow-windows-vet` compiles and vets `pkg/noshow` and its tests for
  Windows, where `osfs` translates link text; no job runs them on Windows yet.
  `noshow-spec-history` is
  not in a local composite because it fetches the base commit from `origin`;
  it fails when a change edits a released `pkg/noshow/spec-digests.json` entry.
  `noshow-released-schemas` is not in one either, because it fetches the release tags from
  `origin`; it fails when a change edits, moves or removes a released report schema,
  or keeps an unreleased one beside a newer one
  ([what counts as released](../noshow/spec.md#versioning)). `install_args` names Go, pnpm,
  and bun; the first `mise run` step then installs whatever else `mise.toml` declares, Node
  included, so the sidecar suite skips because the sidecar is not built, not
  because `node` is missing. pnpm and bun are named, here and in every job that runs `cmd/coach`,
  because `test-rest-coach` carries `cmd/coach`'s real-execution sentinel-script proofs for the frozen adapter
  rows, and those fail rather than skip when their binary is absent; npm needs
  no entry because it ships with Node. Toolchain comes from `mise.toml`
  (`go = "1.27.5"`), not `go.mod`'s language version.
- `real-mise-2026` and `real-mise-2027` — `mise run real-mise-acceptance`: the
  `internal/codesignalcli/tssetup` specs and the `cmd/coach` specs labelled
  `real-mise`, with `COACH_REQUIRE_REAL_MISE=1`, each leg against a pinned mise
  release of one calendar year that coach accepts. Each asserts the year of the
  mise it resolved. A year is accepted only while its leg runs; adding one means
  adding a leg. Renovate holds the 2026 pin inside 2026, moves the 2027 pin with
  every other workflow's, and does not automerge a new year. Apart from these,
  `.github/workflows/mise-newest.yml` runs the same task daily against the newest
  mise. It is not required, and it fails when coach does not accept that release;
  @zpratt watches it.
- `verify-coach` — `mise run test-rest-coach`: the plain `Test` functions of
  `cmd/coach` and every one of its specs outside the `policy_` files. It has
  `verify`'s runner, mise, cache and env. `test-rest` aggregates
  `test-rest-packages` and `test-rest-coach` for a local run. The two ran one
  after the other in `verify` until it was the longest job of a PR run (792–1056 s);
  in merge-queue run 50542904415 (2026-12-19), the other packages took about 280 s of
  `test-rest`'s 698 s and `cmd/coach` about 418 s.
- `verify-policy` — `mise run test-policy`: the `cmd/coach` acceptance specs in
  files named `policy_`, 1,122 of its 2,976, about 43% of its spec time. It has
  `verify`'s runner, mise, cache and env, so the parts run alike.
  `test-rest-coach` runs the plain `Test` functions of
  `cmd/coach` and the rest of its specs, with the same pattern as
  `--skip-file`, so each spec runs in exactly one of the two jobs (each
  half also builds `coach` once, in the suite's setup). Both run under
  `go tool ginkgo -p`, which starts as many processes as `GOMAXPROCS` up to
  four, one fewer above that (four on a GitHub runner), and runs the plain
  `Test` functions on the first process alone; `test-policy` hands its test
  binaries `-test.run=TestCoachAcceptance` after `--`, so it runs none of them.
  The CLI's `--timeout=25m` bounds the specs, counted from the start of its
  compile, and ends a hung spec with a progress report. The CLI starts each
  binary with no `go test` timeout, and the plain `Test` functions run outside
  the suite, so `test-rest-coach` and `distro-git-coach` hand the binaries
  `-test.timeout=25m`, which ends a hung plain test with `go test`'s goroutine
  dump, and `-test.paniconexit0`, which `go test` passes itself, so a plain test
  that calls `os.Exit(0)` fails the run. When a spec fails as well, the CLI
  does not print the first process's output, so a failing plain test is shown
  only once the specs pass; the job is red either way. `mise run test`
  remains the whole run for a local machine. The split exists because
  `cmd/coach` ran serially in one process and set the wall time of `verify`
  (339–569 s of its 11–14 minutes); see #605 and #920 for the measurement.
- `js-verify` — `mise run js-ci` only.
- `projectmodel-sidecar` — `mise run projectmodel-sidecar-acceptance` (builds
  the sidecar, then the real suite). Parallel with `js-verify`.
- `ts-project-backend` — `mise run ts-project-backend-acceptance`, the
  TS-dependent `cmd/coach` and `internal/codesignalcli` specs run against this
  repo's own installed `js/semantics` compiler. Installs `strace` first,
  because the specs assert that the analyzer subtree's file syscalls stay
  inside a frozen allowlist. Prints the runner's CPU model first, because the
  same shard takes about 1.5 times as long on some of the CPU models GitHub
  assigns as on others. The task is an aggregator over four shards
  (`ts-project-backend-shard-layer-a`, `-layer-b`, `-project`, `-rest`), which
  CI runs as a four-entry matrix, one runner per shard. The `ts_layer_bypass_`
  files are split by first letter (`a`–`r`, `s`–`z`) over the two layer
  shards: about 770 specs that each run `coach` about four times took 620–1000 s
  on one runner. A validationtasks spec dry-runs every shard's filters with
  ginkgo and checks that each labelled `cmd/coach` spec runs in exactly one.
  Each shard runs its specs under
  the ginkgo CLI that `go.mod` pins as a tool (`go tool ginkgo`), with `-p`,
  which takes its process count from `GOMAXPROCS` (all of it up to 4, one
  fewer above), so it follows the runner's CPUs and any cgroup limit. In a single process each spec, which starts
  `coach`, git and node, keeps about one core busy; on a 4-core machine one
  52-spec layer file took 124 s serially and 53 s on 4 processes. The CLI
  starts every test binary with `--test.timeout=0`, so its own `--timeout=35m`
  is the limit: one deadline for the whole shard, compiling and every suite
  included, and a suite that has not finished by then fails; `-- -test.run=Acceptance` keeps the plain `Test`
  functions out, as `go test -run` did; and `--keep-going` runs
  `internal/codesignalcli` after a `cmd/coach` failure. The `cmd/coach` suite
  gives each process a `TMPDIR` of its own, because some specs write fixed
  names into `$TMPDIR`. Allow 40 minutes.
- `ts-project-backend-node26` — the same `mise run ts-project-backend-acceptance` task, with a
  `mise.local.toml` written first to pin Node 26. It asserts the resolved major is 26 before
  running, because a mise regression that declined the override would otherwise re-run the
  Node 24 leg and stay green, leaving the supported {24,26} set half-proven.
- `wasm-build` — `mise run wasm-build`.
- `distro-git` — the Go tests of every package but `cmd/coach` (the packages
  `test-rest-packages` names), through `cmd/acceptance-ci-env`, in an
  `ubuntu:24.04` container with that release's own git 2.43, the oldest git
  `docs/cli-codesignal.md` names. The specs that need git 2.44 or later skip
  in the three distro legs, and so do the `ts-project-backend` specs in
  `cmd/coach`, because no distro leg installs `js/semantics/node_modules`;
  `verify`, `verify-coach`, `verify-policy` and the `ts-project-backend` and
  `ts-project-backend-node26` legs run them, under the runner image's git.
  The job sets `COACH_CI_GIT_VERSION=2.43.0`, so the program refuses any other
  git, and, run as root in the container, runs the tests as `nobody` with an
  empty HOME. Every other leaf runs the runner
  image's git, which floats. Allow 30 minutes.
- `distro-git-coach` — `cmd/coach` under `ginkgo -p` with `--skip-file=policy_`
  and `-- -test.timeout=25m -test.paniconexit0`
  (the same pattern `test-rest-coach` skips by), through `cmd/acceptance-ci-env`,
  whose leading `ginkgo` word runs `go tool ginkgo` in place of `go test`, in the
  same container, under the same git pin and setup. In merge-queue run
  50692479356 (2026-12-20) `distro-git` ran the packages in 249 s and then this
  half in 530 s, 851 s in all; as its own job the half runs beside the packages.
  Allow 30 minutes.
- `distro-git-policy` — the third part of `distro-git`: `cmd/coach`'s specs in
  `policy_`-named files, through `cmd/acceptance-ci-env` under `ginkgo -p` with
  `--focus-file=policy_`, `--fail-on-empty` and `-- -test.run=TestCoachAcceptance`,
  in the same container, under the same git pin and setup. It is its own job, not
  a matrix of `distro-git`, so a failing part is a failing leaf in `status.needs`.
  Allow 30 minutes.
- `vulncheck` — `mise run vulncheck`. Symbol-level source scan, text output, so a reachable vulnerable symbol exits 3 and fails the job. `install_args` names Go and the pinned `govulncheck`; the Go module cache matches the other Go jobs. The vulnerability database is not cached. SARIF is not uploaded: that format exits 0 when findings exist, and an upload would need code-scanning write on a workflow whose grant is `contents: read`.
- `noshow-latency` — `mise run noshow-latency`. Times `pkg/noshow`'s calls against their budgets, 20 runs each, and fails when a p95 is above its limit. Then `mise run noshow-latency-compare` times them beside the commit before, and fails when a median is over one and a half times as long; see [Noshow's latency budgets](#noshows-latency-budgets). `install_args` names Go only. On failure it uploads a CPU profile of each call that was too slow, as `noshow-latency-profiles`.
- `platform-smoke` — `platform-up` / `platform-smoke` / `platform-down` as three
  steps, so teardown still runs on failure.
- `npm-test-packages` — `mise run npm-install-guards-acceptance`, which proves
  that the install tests publish only to a registry on the runner, then
  `mise run npm-test-packages`, which builds every release archive as version
  `0.0.0-test.g<commit>`, packs the six npm packages, checks them, and lists what a
  release would send to npm. In between, `mise run npm-release-acceptance` rehearses
  the npm half of the release workflow against a registry on the runner. It uploads
  the packages for the two jobs below. It needs GoReleaser, which only this job and the release install.
- `npm-install` — publishes those packages to an empty
  [Verdaccio](https://www.verdaccio.org/) on the runner, then installs and runs
  coach, each case with an empty home folder and cache. Linux x64 runs every
  package manager (npm 11 and 12, pnpm, Yarn 1 and 4, Bun, and mise) and the
  launcher on Node 24.0.0; Linux arm64, macOS arm64, macOS x64 and Windows x64 run
  npm, pnpm and Bun. Each run ends with two controls that must fail: the
  runner's platform package is missing, and the launcher is broken. Windows also
  sends real Ctrl+C, Ctrl+Break and close events. The job summary lists every
  case with its time; `empty machine to first report` includes one scan. The
  registry and the package managers other than pnpm, Bun and mise come from the
  lock file in `internal/npmpackages/installtests/tools`.
  Every leg then runs the install test of a release,
  `internal/npmpackages/releasetests/run-published.sh`, with the command that
  `release.yml` uses.
- `npm-install-alpine` — the npm cases and one scan in the `node` image for Alpine, which has
  musl in place of glibc.
- `noshow-install` — installs the packages of `cmd/noshow-scan` from a registry on the runner and scans with the
  installed program, on Linux x64 and arm64. Its arm64 leg repeats it on musl, and `npm-install-alpine` does on x64
  musl. `npm-test-packages` packs them for every platform. No pull request or merge-queue run takes a Mac or Windows
  runner for them, because GitHub has too few for a required check. `.github/workflows/noshow-install-desktop.yml`
  installs and scans on macOS and Windows, each on x64 and arm64; it runs only when started by hand, which belongs
  before a publish of those packages.
- `plan` — no checkout, about a minute. Sets `slow` to `false` only when the
  repository variable `CI_MERGE_QUEUE` is `true` and the event is a pull request;
  every other case, a push to main included, and the variable unset, leaves it
  `true`. Keeping main's push full means a variable set before the queue is
  enforced still runs every leg once per merge.
  `distro-git`, `distro-git-coach`, `distro-git-policy`, `ts-project-backend-node26` and
  `platform-smoke` need it and skip when it is `false`. They are the legs that
  repeat what another leaf already proves for a pull request: the same Go tests
  under another git, the same TypeScript specs under another Node, the platform
  stack. With the merge queue on, `merge_group` runs them on the exact commit
  that merges, so nothing reaches main without them. In the week of 2026-12-01
  to 2026-12-07 the repository ran 569 CI runs at about 65 billable minutes
  each, 43% of it in the slow tier as it stood then.
- `status` — `if: always()` plus `needs` on every leaf; inspects `toJSON(needs)`
  and fails unless each result is `success`, except that a `skipped` slow-tier leg passes when `plan` turned the tier off,
  and except for one missing runner. GitHub is at times short of Apple silicon Macs, and gives up
  on a job after about 15 minutes without one. When that is the only reason why the
  `darwin-arm64` leg of `npm-install` didn't run, `status` passes, and the run's
  summary says that the install was not tested on Apple silicon.
  `.github/scripts/check-mac-runner-missing.sh` asks GitHub for the reason. A test
  that failed, timed out, was cancelled or was skipped still fails `status`, and so
  does any other job without a runner. A failure on a
  Mac also outlasts a re-run that gets no Mac, because the script reads the earlier
  attempts too.

  A release still needs the test. `verify-release-commit.sh` accepts a commit only
  when one of its runs, from the merge queue or from `main`, has no such gap. If
  neither has, re-run the `darwin-arm64` job in `main`'s run of that commit until the
  whole run is green. Within 3 days, that job alone is enough. After that the packages
  that it installs are gone, so re-run all jobs, which GitHub allows for 30 days. Do it
  while no newer run on `main` is going: both share a concurrency group, and the
  re-run cancels the other.

`platform-smoke` has no local composite; run the three platform tasks directly.
Adding a leaf means adding it to `status.needs`, or the new leaf can fail while
the required check stays green.

### Socket Firewall

`js-verify`, `projectmodel-sidecar`, both `ts-project-backend` legs, `npm-test-packages` and `noshow-install` run `npm ci` through
[Socket Firewall Free](https://docs.socket.dev/docs/socket-firewall-free). The `SocketDev/action` step installs `sfw`,
and the job's `COACH_NPM_FIREWALL` makes `js-install` and `npm-install-tools` run `sfw npm ci`. A local run leaves the
variable unset and needs no `sfw`.

- It blocks a package version that Socket has confirmed as malware. When its AI alone suspects one, it installs the
  package and prints a warning in the job's log, so the job stays green. It lets through a version it has not scanned.
  The action's `job-summary` stays `none`, because with a summary on, `sfw` 1.16.1 drops those warnings.
- A real block has never been tested here, and neither has the exit code that `sfw` gives after one. A green job shows
  that `npm ci` ran under `sfw`, not that Socket would have caught a bad package.
- When it blocks a package, change that package's version. The free edition has no list of exceptions, and removing the
  firewall would let the package in.
- An outage at Socket goes one of three ways. When `sfw` can't connect to `firewall-api.socket.dev`, `npm ci` fails, and so
  does the job. When the API answers with an error such as 429 or 503, `sfw` 1.16.1 installs the packages unchecked, with
  no warning, so a green job doesn't prove that Socket checked them. When the API hangs, the
  job's time limit ends it at the latest. In a long outage, delete the `SocketDev/action` steps and `COACH_NPM_FIREWALL`
  lines from `ci.yml`, with `npm_firewall_wiring_acceptance_test.go` and `npm_install_detection_test.go`: that pull
  request's own CI runs without the firewall.
- It reports package names and versions, timings, errors and an anonymous machine ID to Socket, and can report the GitHub
  organization's name. The free edition can't turn that off.
- It covers npm here. The free edition doesn't read Go modules, or what mise downloads, such as the
  TypeScript that one spec in `verify` and `distro-git` installs through mise.

`npm-install` and `npm-install-alpine` go without it: they start only after `npm-test-packages` has put the same lock file
through it. No release job installs a third-party npm package, so `release.yml` goes without it too, and no
third-party step is added beside the npm and GitHub publishing rights.
