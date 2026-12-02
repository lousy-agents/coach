# Gate 6 walkthrough: bare scaffold to first scan, from Coach's printed output only

Produced by worker-2 for the chief and ux-advocate. **Not graded by the author.** The author wrote many of Coach's messages, so the judgement of them is left to a cold reader. Nothing was fixed in this pass.

## How the cells were run

- Coach built from `main` at `f4a68651` (`go build ./cmd/coach`); real `mise` 2026.11.12; Node v24.22.3 and npm from the host; real network through the session proxy (so `npm install` and `mise use -g` really ran).
- Scaffolds: the five committed on `main` under `cmd/coach/testdata/scaffolds/` (three create-vite 9.4.0, create-next-app 16.4.6, create-react-router 8.5.3), each copied into a fresh git repo as generated, so the scaffold's own `.gitignore` decides what git tracks.
- Each cell has its own empty `HOME` and a `PATH` of symlinks to exactly: git, node, npm, npx, coach, and (only where stated) mise. No other tool is on PATH.
- "TTY" cells run under a pseudo-terminal. Typed answers are shown as `<<<typed: '...'>>>` and appear in the order typed; the answers were fixed after one exploratory run (not in the transcripts) had shown the prompts, and are the same for every scaffold: roots `1`, one layer named `app` with the scaffold's source directory as its prefix (`src` for Vite, `app` for Next and React Router), blank to finish layers, blank for forbidden pairs, blank for a required layer, `approve`. Non-TTY cells run with stdin closed; lines Coach wrote to stderr are prefixed `[stderr] `. In TTY cells stdout and stderr are merged by the terminal and cannot be told apart.
- Where a non-Coach command printed a lot (`npm install`), the transcript keeps its last 12 lines and says so. Coach's own output is verbatim and complete, except that the TTY transcripts have terminal control sequences stripped.
- Each step after the first is the command the previous output printed (noted in the transcript), except where the cell says otherwise: `npm install` (named by the Vite text as "your package manager's install") and `coach codesignal --help` (J4, where nothing was printed).
- One recording artifact: in `J2-vite-react-compiler-ts` the first `--check-project` run was recorded with exit status `killed` by the recording harness after its output had ended (a harness race, not a Coach hang); the cell notes it and reruns the command to capture the real status. Every other exit status is as recorded.
- "exit" is the exit status of that last command. "complete" is whether that last command's output contains the line `project coverage: complete`, found mechanically. Neither is a judgement.

## Denominator: the cells run (20) and the states not run

Journeys (every journey starts at "a scaffold in git and Coach installed"):

- **J1**: no `npm install`, no mise, no global pin, no policy, terminal. 5 scaffolds.
- **J2**: no `npm install`, mise on PATH, no global pin, no policy, terminal. 5 scaffolds.
- **J3**: `npm install` done, no mise, no global pin, no policy, terminal. 3 scaffolds (react-ts, next, react-router).
- **J4**: no `npm install`, mise on PATH and the global pin already set, no policy, no terminal (`--no-interactive`, stdin closed). 5 scaffolds.
- **J5**: `npm install` done, mise on PATH, no global pin, no policy, terminal. 1 scaffold (next).
- **J6**: `npm install` done, no mise, no global pin, no policy, terminal, plus a committed `test/app.test.ts` outside the app tsconfig's include, scanned with `--scope all`; the printed remedy followed literally, then the scaffold's own build. 1 scaffold (react-ts). Added at the chief's request as an independent repro for #1150.

Not run, so absent from any conclusion: a terminal with the global pin already set; mise absent but a pin present (the pin lives in mise, so this state cannot arise without mise); a policy committed by the user before the first scan; `--base` diffs and `--worktree`; `pnpm`, `bun` or `yarn`; a project-local pin (`mise.toml` in the repo); Node not on PATH; vanilla-ts and react-compiler-ts in J3 and J5; react-ts and vanilla/compiler Vite cells after the printed install route in J4; Windows and macOS.

## Cell table

| cell | scaffold | npm install done | mise | global pin | policy at start | terminal | last Coach command run | exit | "project coverage: complete" printed | the scaffold's own build / typecheck run afterwards (standing check) | transcript |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| J1-vite-react-ts | vite-react-ts | no | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J1-vite-react-ts](#cell-j1-vite-react-ts) |
| J1-vite-react-compiler-ts | vite-react-compiler-ts | no | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J1-vite-react-compiler-ts](#cell-j1-vite-react-compiler-ts) |
| J1-vite-vanilla-ts | vite-vanilla-ts | no | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J1-vite-vanilla-ts](#cell-j1-vite-vanilla-ts) |
| J1-next-16.4.6 | next-16.4.6 | no | absent | absent | none | yes | `coach codesignal --baseline --check-project --project-language typescript` | 0 | no | not run (no `node_modules`: nothing was installed in this cell) | [J1-next-16.4.6](#cell-j1-next-1646) |
| J1-react-router-8.5.3 | react-router-8.5.3 | no | absent | absent | none | yes | `coach codesignal --baseline --check-project --project-language typescript` | 0 | no | not run (no `node_modules`: nothing was installed in this cell) | [J1-react-router-8.5.3](#cell-j1-react-router-853) |
| J2-vite-react-ts | vite-react-ts | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J2-vite-react-ts](#cell-j2-vite-react-ts) |
| J2-vite-react-compiler-ts | vite-react-compiler-ts | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J2-vite-react-compiler-ts](#cell-j2-vite-react-compiler-ts) |
| J2-vite-vanilla-ts | vite-vanilla-ts | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J2-vite-vanilla-ts](#cell-j2-vite-vanilla-ts) |
| J2-next-16.4.6 | next-16.4.6 | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | not run (no `node_modules`: nothing was installed in this cell) | [J2-next-16.4.6](#cell-j2-next-1646) |
| J2-react-router-8.5.3 | react-router-8.5.3 | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | not run (no `node_modules`: nothing was installed in this cell) | [J2-react-router-8.5.3](#cell-j2-react-router-853) |
| J3-vite-react-ts | vite-react-ts | yes | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0 | [J3-vite-react-ts](#cell-j3-vite-react-ts) |
| J3-next-16.4.6 | next-16.4.6 | yes | absent | absent | none | yes | `coach codesignal --baseline` | 2 | no | `npx tsc --noEmit -p .` exit 2; `npm run build` exit 0; `npx tsc --noEmit -p .` exit 0 | [J3-next-16.4.6](#cell-j3-next-1646) |
| J3-react-router-8.5.3 | react-router-8.5.3 | yes | absent | absent | none | yes | `coach codesignal --baseline` | 2 | no | `npm run typecheck` exit 0; `npm run build` exit 0 | [J3-react-router-8.5.3](#cell-j3-react-router-853) |
| J4-vite-react-ts | vite-react-ts | no | present | present | none | no (--no-interactive, stdin not a terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules`: nothing was installed in this cell) | [J4-vite-react-ts](#cell-j4-vite-react-ts) |
| J4-vite-react-compiler-ts | vite-react-compiler-ts | no | present | present | none | no (--no-interactive, stdin not a terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules`: nothing was installed in this cell) | [J4-vite-react-compiler-ts](#cell-j4-vite-react-compiler-ts) |
| J4-vite-vanilla-ts | vite-vanilla-ts | no | present | present | none | no (--no-interactive, stdin not a terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules`: nothing was installed in this cell) | [J4-vite-vanilla-ts](#cell-j4-vite-vanilla-ts) |
| J4-next-16.4.6 | next-16.4.6 | no | present | present | none | no (--no-interactive, stdin not a terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules`: nothing was installed in this cell) | [J4-next-16.4.6](#cell-j4-next-1646) |
| J4-react-router-8.5.3 | react-router-8.5.3 | no | present | present | none | no (--no-interactive, stdin not a terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules`: nothing was installed in this cell) | [J4-react-router-8.5.3](#cell-j4-react-router-853) |
| J5-next-16.4.6 | next-16.4.6 | yes | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npx tsc --noEmit -p .` exit 2; `npm run build` exit 0; `npx tsc --noEmit -p .` exit 0 | [J5-next-16.4.6](#cell-j5-next-1646) |
| J6-vite-react-ts-test-outside-tsconfig | vite-react-ts-test-outside-tsconfig | yes | absent | absent | none | yes (and --scope all) | `coach codesignal --baseline --scope all` | 0 | yes | `npm run build` exit 0; `npm run build` exit 0; `npx tsc -p tsconfig.app.json` exit 0 | [J6-vite-react-ts-test-outside-tsconfig](#cell-j6-vite-react-ts-test-outside-tsconfig) |

The standing check (added at the strategist's request after the first pass): in every cell that had a project install, the scaffold's own build or typecheck was run after the remedies above (`npm run build`; for Next also `npx tsc --noEmit -p .` before and after the first build; for React Router `npm run typecheck`, which is `react-router typegen && tsc`). Its output is elided to the last 15 lines and sits at the end of each cell, after a `STANDING CHECK` note. These cells followed only these Coach-printed remedies: `npm install` (Vite text), `mise use -g npm:typescript@7.0.2`, and writing `.lousy-agents/coach.json` through the suggest step; none of them edited a project file.

## Candidate dead ends noticed while running (observations only, not graded)

Each is a place where the printed text, as the author read it, either did not name a next step or named one that was not available in that cell. They are listed so the cold reader can check them against the transcripts, and the author may be wrong about any of them.

1. **J1-next, J1-react-router, J3-next, J3-react-router** end on the text "To scan it without changing the project, make 7.0.2 available through mise, with this command: `mise use -g npm:typescript@7.0.2` ... If mise is not installed: https://mise.jdx.dev/getting-started.html". The cell has no mise, and no command to install mise is printed; the cell stops there.
2. **J1-vite-\*, J2-vite-\*** (before `npm install`): the first scan after the policy is written prints `typescript_compiler_missing: run coach codesignal --baseline --check-project ...` and `no compiler-setup choice is executable here`; the sentence telling the user to run their package manager's install appears only in the output of the second command, `--check-project`.
3. **J1-\*, J2-\*, J3-\*** (suggest step): the coverage preview line says "files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command)". In J3-next and J3-react-router the dependencies were already installed and the later scan reports `typescript_version_mismatch (.@5.9.3)`, so installing the project's dependencies was not the step that was needed there.
4. **J4-\*** (no terminal): the first scan prints findings and coverage with no line about the project analysis not having run, and no next step (in a terminal the same scan prints a hint on its last line). `coach codesignal --help` names `--suggest-project-config ... [--no-interactive]`; running that without a terminal prints: "no controlling terminal is available; refusing to enter guided policy authoring or write a policy config. Draft the schema-1 project-config document yourself, have a human review and commit it, then rerun with --project-config <path>." No schema location is printed.
5. **Every cell that reaches a scan after the policy step** prints `WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD`, the verdict "Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD", and (where `npm install` ran) a `worktree_not_clean` diagnostic naming `package-lock.json` as well as the policy file.
6. **J1/J2 first command in a terminal**: the next-step hint is printed as the last line, on stderr, after the coverage listing.




7. **J6**: after the printed remedy ("add it to the include of the tsconfig.json that covers the root") was applied to `tsconfig.app.json`, the next `coach codesignal --baseline --scope all` printed the same `head_revision` and the same `project_root_sources_unlisted` cause. The diagnostics list `report reflects committed HEAD`, but the remedy sentence does not say to commit. After the edit was committed, the scan read `project coverage: complete`. The scaffold's own build (`npm run build`, and `npx tsc -p tsconfig.app.json`) exited 0 after the remedy, so this cell does **not** reproduce a TS6059 break: the Vite scaffold's tsconfig sets no `rootDir`/`outDir`, and `test/app.test.ts` imports nothing from `src`. #1150's repro presumably needs a tsconfig with a `rootDir` or a composite/outDir setup; this cell is not that.

## Transcripts

<a id="cell-j1-vite-react-ts"></a>

### Cell J1-vite-react-ts

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 5ba9c0a99ef8763805a52ea8f046a97b7479cb1d (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
```
(exit status 2)

_Note: the user follows the command printed on the first line above_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 5ba9c0a99ef8763805a52ea8f046a97b7479cb1d (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user follows the printed prepare_compiler detail: runs the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 28 packages in 9s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 5ba9c0a99ef8763805a52ea8f046a97b7479cb1d (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 5ba9c0a99ef8763805a52ea8f046a97b7479cb1d
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=7
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 5ba9c0a99ef8763805a52ea8f046a97b7479cb1d  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 17)
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 20 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-C1aSjDV5.js   221.92 kB │ gzip: 69.16 kB

✓ built in 118ms
```
(exit status 0)

---

<a id="cell-j1-vite-react-compiler-ts"></a>

### Cell J1-vite-react-compiler-ts

- scaffold: `create-vite-9.4.0-react-compiler-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision cbbe62684b73993a58dfbdffcf61a1e17dad588a (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
```
(exit status 2)

_Note: the user follows the command printed on the first line above_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision cbbe62684b73993a58dfbdffcf61a1e17dad588a (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user follows the printed prepare_compiler detail: runs the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 90 packages in 12s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision cbbe62684b73993a58dfbdffcf61a1e17dad588a (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: cbbe62684b73993a58dfbdffcf61a1e17dad588a
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=7
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: cbbe62684b73993a58dfbdffcf61a1e17dad588a  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 17)
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 22 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-DGszbZ3D.js   223.38 kB │ gzip: 69.74 kB

✓ built in 477ms
```
(exit status 0)

---

<a id="cell-j1-vite-vanilla-ts"></a>

### Cell J1-vite-vanilla-ts

- scaffold: `create-vite-9.4.0-vanilla-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 7073033f765955d5cf426488251205a9b675f1e5 (not a diff comparison)
tracked files discovered: 12, analyzed: 2, unsupported: 10, excluded: 0, unanalyzable: 0, active signals: 1, diagnostics: 0
rule_id: state.hidden_input_mutation
severity: medium
path: src/counter.ts
line: 5
lifecycle: baseline
source_scope: production
changed: false
evidence: writes through parameter element
why it matters: Mutating a caller-owned input can create behavior that is not visible from the function signature, make outcomes dependent on call ordering, introduce temporal coupling, make tests and local reasoning more difficult, and surprise callers that expect an input to remain unchanged.
recommendation: Callers that read element after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling element is the intended contract.
related: src/counter.ts:5

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 2 .json files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
```
(exit status 2)

_Note: the user follows the command printed on the first line above_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 7073033f765955d5cf426488251205a9b675f1e5 (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user follows the printed prepare_compiler detail: runs the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 17 packages in 7s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 7073033f765955d5cf426488251205a9b675f1e5 (not a diff comparison)
tracked files discovered: 12, analyzed: 2, unsupported: 10, excluded: 0, unanalyzable: 0, active signals: 1 (1 file-local, 0 project), diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 7073033f765955d5cf426488251205a9b675f1e5
  root: .  candidate_files: 2  analyzed_files: 2
matched_layers: app
0 of 2 project files under the configured roots sit outside every declared layer.
rule_id: state.hidden_input_mutation
severity: medium
path: src/counter.ts
line: 5
lifecycle: baseline
source_scope: production
changed: false
evidence: writes through parameter element
why it matters: Mutating a caller-owned input can create behavior that is not visible from the function signature, make outcomes dependent on call ordering, introduce temporal coupling, make tests and local reasoning more difficult, and surprise callers that expect an input to remain unchanged.
recommendation: Callers that read element after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling element is the intended contract.
related: src/counter.ts:5
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 2 .json files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=2
  count: files_seen=4
  count: projects_analyzed=1
  count: tsconfig_count=1
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 7073033f765955d5cf426488251205a9b675f1e5  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 16)
> app@0.0.0 build
> tsc && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 9 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                  0.45 kB │ gzip: 0.29 kB
dist/assets/vite-BF8QNONU.svg    8.70 kB │ gzip: 1.60 kB
dist/assets/hero-CLDdwZDr.png   13.05 kB
dist/assets/index-CsUDhMuy.css   4.10 kB │ gzip: 1.46 kB
dist/assets/index-wktXvZw9.js    4.49 kB │ gzip: 2.02 kB

✓ built in 60ms
```
(exit status 0)

---

<a id="cell-j1-next-1646"></a>

### Cell J1-next-16.4.6

- scaffold: `create-next-app-16.4.6-app-router` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision a7024689a75a7a10a034121ca1f38b842ba26ef4 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: the user follows the command printed on the first line above_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision a7024689a75a7a10a034121ca1f38b842ba26ef4 (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=^5 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

---

<a id="cell-j1-react-router-853"></a>

### Cell J1-react-router-8.5.3

- scaffold: `create-react-router-8.5.3-default` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 9319e58c4f646f4ab37a3dd4978a561fc2742d48 (not a diff comparison)
tracked files discovered: 21, analyzed: 6, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 6 .md files
  unsupported: 2 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: the user follows the command printed on the first line above_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 9319e58c4f646f4ab37a3dd4978a561fc2742d48 (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=^5.9.3 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

---

<a id="cell-j2-vite-react-ts"></a>

### Cell J2-vite-react-ts

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 2b84aa013b5e100c2322f90fb89509ed44d6379a (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unconfigured), global_mise (mise_unconfigured).
```
(exit status 2)

_Note: the user follows the command printed on the first line of the previous output_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 2b84aa013b5e100c2322f90fb89509ed44d6379a (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status 0)

_Note: the user follows the printed prepare_compiler detail: runs the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 28 packages in 9s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 2b84aa013b5e100c2322f90fb89509ed44d6379a (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 2b84aa013b5e100c2322f90fb89509ed44d6379a
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=7
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 2b84aa013b5e100c2322f90fb89509ed44d6379a  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 17)
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 20 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-C1aSjDV5.js   221.92 kB │ gzip: 69.16 kB

✓ built in 108ms
```
(exit status 0)

---

<a id="cell-j2-vite-react-compiler-ts"></a>

### Cell J2-vite-react-compiler-ts

- scaffold: `create-vite-9.4.0-react-compiler-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision d14d8286f1eadea5ee67bd2b87da1c5005253a7c (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unconfigured), global_mise (mise_unconfigured).
```
(exit status 2)

_Note: the user follows the command printed on the first line of the previous output_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision d14d8286f1eadea5ee67bd2b87da1c5005253a7c (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status killed)

_Note: the previous --check-project run's exit status was recorded as 'killed' by the recording harness after the output had ended; this reruns it to capture the real exit status_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision d14d8286f1eadea5ee67bd2b87da1c5005253a7c (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status 0)

_Note: the user follows the printed prepare_compiler detail: runs the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 90 packages in 11s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision d14d8286f1eadea5ee67bd2b87da1c5005253a7c (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: d14d8286f1eadea5ee67bd2b87da1c5005253a7c
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=7
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: d14d8286f1eadea5ee67bd2b87da1c5005253a7c  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 17)
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 22 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-DGszbZ3D.js   223.38 kB │ gzip: 69.74 kB

✓ built in 466ms
```
(exit status 0)

---

<a id="cell-j2-vite-vanilla-ts"></a>

### Cell J2-vite-vanilla-ts

- scaffold: `create-vite-9.4.0-vanilla-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision dd645a8c0eed407679eef2bde03135a45b82a11f (not a diff comparison)
tracked files discovered: 12, analyzed: 2, unsupported: 10, excluded: 0, unanalyzable: 0, active signals: 1, diagnostics: 0
rule_id: state.hidden_input_mutation
severity: medium
path: src/counter.ts
line: 5
lifecycle: baseline
source_scope: production
changed: false
evidence: writes through parameter element
why it matters: Mutating a caller-owned input can create behavior that is not visible from the function signature, make outcomes dependent on call ordering, introduce temporal coupling, make tests and local reasoning more difficult, and surprise callers that expect an input to remain unchanged.
recommendation: Callers that read element after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling element is the intended contract.
related: src/counter.ts:5

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 2 .json files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unconfigured), global_mise (mise_unconfigured).
```
(exit status 2)

_Note: the user follows the command printed on the first line of the previous output_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision dd645a8c0eed407679eef2bde03135a45b82a11f (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=~7.0.2 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status 0)

_Note: the user follows the printed prepare_compiler detail: runs the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 17 packages in 7s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision dd645a8c0eed407679eef2bde03135a45b82a11f (not a diff comparison)
tracked files discovered: 12, analyzed: 2, unsupported: 10, excluded: 0, unanalyzable: 0, active signals: 1 (1 file-local, 0 project), diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: dd645a8c0eed407679eef2bde03135a45b82a11f
  root: .  candidate_files: 2  analyzed_files: 2
matched_layers: app
0 of 2 project files under the configured roots sit outside every declared layer.
rule_id: state.hidden_input_mutation
severity: medium
path: src/counter.ts
line: 5
lifecycle: baseline
source_scope: production
changed: false
evidence: writes through parameter element
why it matters: Mutating a caller-owned input can create behavior that is not visible from the function signature, make outcomes dependent on call ordering, introduce temporal coupling, make tests and local reasoning more difficult, and surprise callers that expect an input to remain unchanged.
recommendation: Callers that read element after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling element is the intended contract.
related: src/counter.ts:5
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 2 .json files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=2
  count: files_seen=4
  count: projects_analyzed=1
  count: tsconfig_count=1
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: dd645a8c0eed407679eef2bde03135a45b82a11f  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 16)
> app@0.0.0 build
> tsc && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 9 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                  0.45 kB │ gzip: 0.29 kB
dist/assets/vite-BF8QNONU.svg    8.70 kB │ gzip: 1.60 kB
dist/assets/hero-CLDdwZDr.png   13.05 kB
dist/assets/index-CsUDhMuy.css   4.10 kB │ gzip: 1.46 kB
dist/assets/index-wktXvZw9.js    4.49 kB │ gzip: 2.02 kB

✓ built in 59ms
```
(exit status 0)

---

<a id="cell-j2-next-1646"></a>

### Cell J2-next-16.4.6

- scaffold: `create-next-app-16.4.6-app-router` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision f3c66ca2b20b7781fea1594fdd2ca6d6e8a2cc64 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unconfigured), global_mise (mise_unconfigured).
Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: the user follows the command printed on the first line of the previous output_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision f3c66ca2b20b7781fea1594fdd2ca6d6e8a2cc64 (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=^5 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 0)

_Note: the user runs the command the compiler message printed on its own line_

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.7s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.7s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

_Note: then reruns the scan_

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision f3c66ca2b20b7781fea1594fdd2ca6d6e8a2cc64 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 1
policy: .lousy-agents/coach.json (pcfg_86a283a7b509), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: f3c66ca2b20b7781fea1594fdd2ca6d6e8a2cc64
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=5
  count: projects_analyzed=1
  count: tsconfig_count=1
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_86a283a7b509eca1924dace6e41821c31a74b18f59967e535c6b028a1cf4f800
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (mise_global)
head_revision: f3c66ca2b20b7781fea1594fdd2ca6d6e8a2cc64  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

---

<a id="cell-j2-react-router-853"></a>

### Cell J2-react-router-8.5.3

- scaffold: `create-react-router-8.5.3-default` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision f21d18ef5a6035568a2a6600589350b679ebf90d (not a diff comparison)
tracked files discovered: 21, analyzed: 6, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 6 .md files
  unsupported: 2 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; install the project's dependencies, then rerun this command); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (package_manager_not_checked), project_mise (mise_unconfigured), global_mise (mise_unconfigured).
Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: the user follows the command printed on the first line of the previous output_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision f21d18ef5a6035568a2a6600589350b679ebf90d (language: typescript)
status: needs_prerequisite

Checks:
  project_shape: pass
  policy: pass
  node: pass version=v24.22.3
  runtime: pass kind=node version=v24.22.3 origin=path
  compiler: fail (typescript_compiler_missing) expected_version=7.0.2 declared_version=^5.9.3 origins=project:absent,mise_project:unconfigured,mise_global:unconfigured
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Warnings:
  project_policy_not_committed (root=.lousy-agents/coach.json)

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 0)

_Note: the user runs the command the compiler message printed on its own line_

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.3s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.3s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

_Note: then reruns the scan_

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision f21d18ef5a6035568a2a6600589350b679ebf90d (not a diff comparison)
tracked files discovered: 21, analyzed: 6, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 1
policy: .lousy-agents/coach.json (pcfg_86a283a7b509), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: f21d18ef5a6035568a2a6600589350b679ebf90d
  root: .  candidate_files: 6  analyzed_files: 6
matched_layers: app
2 of 6 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 6 .md files
  unsupported: 2 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=6
  count: files_seen=8
  count: projects_analyzed=1
  count: tsconfig_count=1
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_86a283a7b509eca1924dace6e41821c31a74b18f59967e535c6b028a1cf4f800
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (mise_global)
head_revision: f21d18ef5a6035568a2a6600589350b679ebf90d  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

---

<a id="cell-j3-vite-react-ts"></a>

### Cell J3-vite-react-ts

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: `npm install` already run, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ npm install --no-audit --no-fund**

```

added 28 packages in 10s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision ff604cedbbae44b26f5c57d55f1fc0caf7e290e1 (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 1
No active CodeSignal findings.

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: package-lock.json

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src) matches: src/App.tsx, src/main.tsx
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision ff604cedbbae44b26f5c57d55f1fc0caf7e290e1 (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: ff604cedbbae44b26f5c57d55f1fc0caf7e290e1
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=7
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: ff604cedbbae44b26f5c57d55f1fc0caf7e290e1  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 17)
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 20 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-C1aSjDV5.js   221.92 kB │ gzip: 69.16 kB

✓ built in 109ms
```
(exit status 0)

---

<a id="cell-j3-next-1646"></a>

### Cell J3-next-16.4.6

- scaffold: `create-next-app-16.4.6-app-router` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: `npm install` already run, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ npm install --no-audit --no-fund**

```
[stderr] npm warn ERESOLVE overriding peer dependency
[stderr] npm warn ERESOLVE overriding peer dependency
[stderr] npm warn ERESOLVE overriding peer dependency

added 352 packages in 22s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 8f4cfc0303e7b8d443bb6243627ddc8b1dd07637 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 1
No active CodeSignal findings.

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: package-lock.json

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_version_mismatch, found 5.9.3, supported 7.0.2); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_version_mismatch (.@5.9.3): run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (manifest_declaration), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
Coach analyses with TypeScript 7.0.2. This project declares ^5 (installed 5.9.3). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npx tsc --noEmit -p .**

```
app/layout.tsx(20,50): error TS2304: Cannot find name 'LayoutProps'.
```
(exit status 2)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 33)
  Collecting page data using 3 workers ...
  Generating static pages using 3 workers (0/4) ...
  Generating static pages using 3 workers (1/4) 
  Generating static pages using 3 workers (2/4) 
  Generating static pages using 3 workers (3/4) 
✓ Generating static pages using 3 workers (4/4) in 148ms
  Finalizing page optimization ...

Route (app)
┌ ○ /
└ ○ /_not-found


○  (Static)  prerendered as static content
```
(exit status 0)

_Note: the same typecheck again, now that `npm run build` has run (it writes the types the first run reported missing)_

**$ npx tsc --noEmit -p .**

```

```
(exit status 0)

---

<a id="cell-j3-react-router-853"></a>

### Cell J3-react-router-8.5.3

- scaffold: `create-react-router-8.5.3-default` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: `npm install` already run, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ npm install --no-audit --no-fund**

```

added 178 packages in 16s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 2c8de91e8074b1c11b403cb2dbf4a338f9562c0e (not a diff comparison)
tracked files discovered: 21, analyzed: 6, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 1
No active CodeSignal findings.

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: package-lock.json

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 6 .md files
  unsupported: 2 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_version_mismatch, found 5.9.3, supported 7.0.2); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_version_mismatch (.@5.9.3): run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (manifest_declaration), project_mise (mise_unverifiable), global_mise (mise_unverifiable).
Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (installed 5.9.3). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npm run typecheck**

```

> typecheck
> react-router typegen && tsc
```
(exit status 0)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 38)
rendering chunks...

✓ 3 assets cleaned from React Router server build.
build/client/assets/logo-dark-pX2395Y0.svg
build/client/assets/logo-light-CVbx2LBR.svg
build/server/assets/server-build-w3SWnYCO.css

computing gzip size...
build/server/.vite/manifest.json                0.57 kB │ gzip: 0.24 kB
build/server/assets/logo-dark-pX2395Y0.svg      6.09 kB │ gzip: 2.42 kB
build/server/assets/logo-light-CVbx2LBR.svg     6.12 kB │ gzip: 2.42 kB
build/server/assets/server-build-w3SWnYCO.css   8.06 kB │ gzip: 2.50 kB
build/server/index.js                          11.16 kB │ gzip: 4.07 kB

✓ built in 58ms
```
(exit status 0)

---

<a id="cell-j4-vite-react-ts"></a>

### Cell J4-vite-react-ts

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: mise on PATH with the global pin `npm:typescript@7.0.2` already set, no `npm install`, no project policy; no terminal (`--no-interactive`, as in CI)
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.4s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.4s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision f381667b2a69d8354fbeae2a1daf4c86cbb8f091 (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
```
(exit status 0)

_Note: nothing in the output above names a next step, so the user asks the tool: `coach codesignal --help`_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>] [--no-interactive]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>] [--no-interactive]
  -base string
    	git ref to diff against (mutually exclusive with --baseline)
  -baseline
    	scan every tracked file at HEAD instead of diffing against --base
  -build-target string
    	Go package pattern used to determine production reachability
  -check-project
    	report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)
  -fail-on-incomplete-coverage
    	exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status
  -format string
    	output format: text or json (default "text")
  -min-severity string
    	render only signals at or above this severity (high, medium, advisory, or low) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -no-interactive
    	treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config/--prepare-compiler refuse instead of prompting (also honored via a non-empty CI environment variable)
  -output value
    	write the --suggest-project-config candidate only to this repository-relative path instead of .lousy-agents/coach.json (create-only; Go also omits the stdout candidate)
  -prepare-compiler
    	run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)
  -project-config string
    	repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts
  -project-language string
    	project-analysis language: go or typescript (default "go")
  -scope string
    	source scope: production or all (default "production")
  -suggest-project-config
    	generate a project-config candidate JSON from Go module/workspace discovery at HEAD (requires --baseline; human-reviewed candidate only, never auto-applied); combined with --project-language typescript, runs an interactive guided-authoring session over discovered TypeScript roots instead of emitting a Go candidate directly
  -top string
    	render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -worktree
    	analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD
```
(exit status 0)

_Note: the usage text names `--suggest-project-config ... [--no-interactive]`; the user tries it without a terminal_

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal --baseline --suggest-project-config --project-language typescript: no controlling terminal is available; refusing to enter guided policy authoring or write a policy config. Draft the schema-1 project-config document yourself, have a human review and commit it, then rerun with --project-config <path>.
```
(exit status 2)

---

<a id="cell-j4-vite-react-compiler-ts"></a>

### Cell J4-vite-react-compiler-ts

- scaffold: `create-vite-9.4.0-react-compiler-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: mise on PATH with the global pin `npm:typescript@7.0.2` already set, no `npm install`, no project policy; no terminal (`--no-interactive`, as in CI)
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.7s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.7s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 682bb3cc06256cd9ad79f9c5f012e8b385934635 (not a diff comparison)
tracked files discovered: 18, analyzed: 3, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
```
(exit status 0)

_Note: nothing in the output above names a next step, so the user asks the tool: `coach codesignal --help`_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>] [--no-interactive]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>] [--no-interactive]
  -base string
    	git ref to diff against (mutually exclusive with --baseline)
  -baseline
    	scan every tracked file at HEAD instead of diffing against --base
  -build-target string
    	Go package pattern used to determine production reachability
  -check-project
    	report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)
  -fail-on-incomplete-coverage
    	exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status
  -format string
    	output format: text or json (default "text")
  -min-severity string
    	render only signals at or above this severity (high, medium, advisory, or low) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -no-interactive
    	treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config/--prepare-compiler refuse instead of prompting (also honored via a non-empty CI environment variable)
  -output value
    	write the --suggest-project-config candidate only to this repository-relative path instead of .lousy-agents/coach.json (create-only; Go also omits the stdout candidate)
  -prepare-compiler
    	run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)
  -project-config string
    	repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts
  -project-language string
    	project-analysis language: go or typescript (default "go")
  -scope string
    	source scope: production or all (default "production")
  -suggest-project-config
    	generate a project-config candidate JSON from Go module/workspace discovery at HEAD (requires --baseline; human-reviewed candidate only, never auto-applied); combined with --project-language typescript, runs an interactive guided-authoring session over discovered TypeScript roots instead of emitting a Go candidate directly
  -top string
    	render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -worktree
    	analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD
```
(exit status 0)

_Note: the usage text names `--suggest-project-config ... [--no-interactive]`; the user tries it without a terminal_

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal --baseline --suggest-project-config --project-language typescript: no controlling terminal is available; refusing to enter guided policy authoring or write a policy config. Draft the schema-1 project-config document yourself, have a human review and commit it, then rerun with --project-config <path>.
```
(exit status 2)

---

<a id="cell-j4-vite-vanilla-ts"></a>

### Cell J4-vite-vanilla-ts

- scaffold: `create-vite-9.4.0-vanilla-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: mise on PATH with the global pin `npm:typescript@7.0.2` already set, no `npm install`, no project policy; no terminal (`--no-interactive`, as in CI)
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.3s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.3s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 3a21872cd5cd44319ef03fae9d3d7a11450146de (not a diff comparison)
tracked files discovered: 12, analyzed: 2, unsupported: 10, excluded: 0, unanalyzable: 0, active signals: 1, diagnostics: 0
rule_id: state.hidden_input_mutation
severity: medium
path: src/counter.ts
line: 5
lifecycle: baseline
source_scope: production
changed: false
evidence: writes through parameter element
why it matters: Mutating a caller-owned input can create behavior that is not visible from the function signature, make outcomes dependent on call ordering, introduce temporal coupling, make tests and local reasoning more difficult, and surprise callers that expect an input to remain unchanged.
recommendation: Callers that read element after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling element is the intended contract.
related: src/counter.ts:5

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 2 .json files
  unsupported: 1 .png files
  unsupported: 4 .svg files
```
(exit status 0)

_Note: nothing in the output above names a next step, so the user asks the tool: `coach codesignal --help`_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>] [--no-interactive]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>] [--no-interactive]
  -base string
    	git ref to diff against (mutually exclusive with --baseline)
  -baseline
    	scan every tracked file at HEAD instead of diffing against --base
  -build-target string
    	Go package pattern used to determine production reachability
  -check-project
    	report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)
  -fail-on-incomplete-coverage
    	exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status
  -format string
    	output format: text or json (default "text")
  -min-severity string
    	render only signals at or above this severity (high, medium, advisory, or low) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -no-interactive
    	treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config/--prepare-compiler refuse instead of prompting (also honored via a non-empty CI environment variable)
  -output value
    	write the --suggest-project-config candidate only to this repository-relative path instead of .lousy-agents/coach.json (create-only; Go also omits the stdout candidate)
  -prepare-compiler
    	run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)
  -project-config string
    	repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts
  -project-language string
    	project-analysis language: go or typescript (default "go")
  -scope string
    	source scope: production or all (default "production")
  -suggest-project-config
    	generate a project-config candidate JSON from Go module/workspace discovery at HEAD (requires --baseline; human-reviewed candidate only, never auto-applied); combined with --project-language typescript, runs an interactive guided-authoring session over discovered TypeScript roots instead of emitting a Go candidate directly
  -top string
    	render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -worktree
    	analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD
```
(exit status 0)

_Note: the usage text names `--suggest-project-config ... [--no-interactive]`; the user tries it without a terminal_

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal --baseline --suggest-project-config --project-language typescript: no controlling terminal is available; refusing to enter guided policy authoring or write a policy config. Draft the schema-1 project-config document yourself, have a human review and commit it, then rerun with --project-config <path>.
```
(exit status 2)

---

<a id="cell-j4-next-1646"></a>

### Cell J4-next-16.4.6

- scaffold: `create-next-app-16.4.6-app-router` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: mise on PATH with the global pin `npm:typescript@7.0.2` already set, no `npm install`, no project policy; no terminal (`--no-interactive`, as in CI)
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.3s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.3s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 799f7a0852dabab9d75faa6f6109908dc5118a47 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files
```
(exit status 0)

_Note: nothing in the output above names a next step, so the user asks the tool: `coach codesignal --help`_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>] [--no-interactive]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>] [--no-interactive]
  -base string
    	git ref to diff against (mutually exclusive with --baseline)
  -baseline
    	scan every tracked file at HEAD instead of diffing against --base
  -build-target string
    	Go package pattern used to determine production reachability
  -check-project
    	report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)
  -fail-on-incomplete-coverage
    	exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status
  -format string
    	output format: text or json (default "text")
  -min-severity string
    	render only signals at or above this severity (high, medium, advisory, or low) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -no-interactive
    	treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config/--prepare-compiler refuse instead of prompting (also honored via a non-empty CI environment variable)
  -output value
    	write the --suggest-project-config candidate only to this repository-relative path instead of .lousy-agents/coach.json (create-only; Go also omits the stdout candidate)
  -prepare-compiler
    	run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)
  -project-config string
    	repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts
  -project-language string
    	project-analysis language: go or typescript (default "go")
  -scope string
    	source scope: production or all (default "production")
  -suggest-project-config
    	generate a project-config candidate JSON from Go module/workspace discovery at HEAD (requires --baseline; human-reviewed candidate only, never auto-applied); combined with --project-language typescript, runs an interactive guided-authoring session over discovered TypeScript roots instead of emitting a Go candidate directly
  -top string
    	render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -worktree
    	analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD
```
(exit status 0)

_Note: the usage text names `--suggest-project-config ... [--no-interactive]`; the user tries it without a terminal_

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal --baseline --suggest-project-config --project-language typescript: no controlling terminal is available; refusing to enter guided policy authoring or write a policy config. Draft the schema-1 project-config document yourself, have a human review and commit it, then rerun with --project-config <path>.
```
(exit status 2)

---

<a id="cell-j4-react-router-853"></a>

### Cell J4-react-router-8.5.3

- scaffold: `create-react-router-8.5.3-default` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: mise on PATH with the global pin `npm:typescript@7.0.2` already set, no `npm install`, no project policy; no terminal (`--no-interactive`, as in CI)
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.4s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.4s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 788e140a2a3489ecdbad203273469bb9c381e04d (not a diff comparison)
tracked files discovered: 21, analyzed: 6, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 6 .md files
  unsupported: 2 .svg files
```
(exit status 0)

_Note: nothing in the output above names a next step, so the user asks the tool: `coach codesignal --help`_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>] [--no-interactive]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>] [--no-interactive]
  -base string
    	git ref to diff against (mutually exclusive with --baseline)
  -baseline
    	scan every tracked file at HEAD instead of diffing against --base
  -build-target string
    	Go package pattern used to determine production reachability
  -check-project
    	report a read-only TypeScript project-readiness result for the selected revision (requires --baseline and --project-language typescript)
  -fail-on-incomplete-coverage
    	exit 3 when required project coverage (model or bypass) is incomplete on the side being judged (the head of a --base diff, the working tree under --worktree, the revision under --baseline), or when no project policy was read because the policy HEAD selects is absent on disk; the report is still written to stdout; under --worktree it is also incomplete when part of the working tree could not be read; an incomplete base is reported and does not change the exit status
  -format string
    	output format: text or json (default "text")
  -min-severity string
    	render only signals at or above this severity (high, medium, advisory, or low) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -no-interactive
    	treat this invocation as non-interactive even if a controlling terminal is attached: a scan's interactive compiler-setup and guided-policy-authoring offers are skipped in favor of the plain message-only remediation a piped invocation gets, and --suggest-project-config/--prepare-compiler refuse instead of prompting (also honored via a non-empty CI environment variable)
  -output value
    	write the --suggest-project-config candidate only to this repository-relative path instead of .lousy-agents/coach.json (create-only; Go also omits the stdout candidate)
  -prepare-compiler
    	run the interactive, consented mise TypeScript compiler-setup session for the selected revision, prompting before any installation (requires --baseline and --project-language typescript)
  -project-config string
    	repository-relative path to a project-analysis config; the file must exist on disk and its content is read from disk; scope.policy says whether it matches HEAD's copy; enables opt-in cross-module project facts
  -project-language string
    	project-analysis language: go or typescript (default "go")
  -scope string
    	source scope: production or all (default "production")
  -suggest-project-config
    	generate a project-config candidate JSON from Go module/workspace discovery at HEAD (requires --baseline; human-reviewed candidate only, never auto-applied); combined with --project-language typescript, runs an interactive guided-authoring session over discovered TypeScript roots instead of emitting a Go candidate directly
  -top string
    	render only the first N signals in report order (a positive integer, applied after --min-severity; the order puts lifecycle group first, then severity) and report how many were withheld; summary and coverage still describe the full analysis, and the exit status is unchanged
  -worktree
    	analyze uncommitted supported files from the working tree on top of the analyzed revision; with no --base or --baseline it compares the working tree with HEAD
```
(exit status 0)

_Note: the usage text names `--suggest-project-config ... [--no-interactive]`; the user tries it without a terminal_

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal --baseline --suggest-project-config --project-language typescript: no controlling terminal is available; refusing to enter guided policy authoring or write a policy config. Draft the schema-1 project-config document yourself, have a human review and commit it, then rerun with --project-config <path>.
```
(exit status 2)

---

<a id="cell-j5-next-1646"></a>

### Cell J5-next-16.4.6

- scaffold: `create-next-app-16.4.6-app-router` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: `npm install` already run, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ npm install --no-audit --no-fund**

```
[stderr] npm warn ERESOLVE overriding peer dependency
[stderr] npm warn ERESOLVE overriding peer dependency
[stderr] npm warn ERESOLVE overriding peer dependency

added 352 packages in 23s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 53524005436e2747a4039e6ce3a1ab936c85cdc1 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 1
No active CodeSignal findings.

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: package-lock.json

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'app\n'>>>
app
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: app
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: app): files could not be determined (the TypeScript compiler check reports typescript_version_mismatch, found 5.9.3, supported 7.0.2); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline'_

**$ coach codesignal --baseline**  (TTY)

```
typescript_version_mismatch (.@5.9.3): run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: no compiler-setup choice is executable here: project_package (manifest_declaration), project_mise (mise_unconfigured), global_mise (mise_unconfigured).
Coach analyses with TypeScript 7.0.2. This project declares ^5 (installed 5.9.3). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc outside projects with their own pin becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed: https://mise.jdx.dev/getting-started.html
```
(exit status 2)

_Note: the user runs the command the compiler message printed on its own line_

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  2.0s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 2.0s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

_Note: then reruns the scan_

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 53524005436e2747a4039e6ce3a1ab936c85cdc1 (not a diff comparison)
tracked files discovered: 16, analyzed: 3, unsupported: 13, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_86a283a7b509), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 53524005436e2747a4039e6ce3a1ab936c85cdc1
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 2 .json files
  unsupported: 2 .md files
  unsupported: 1 .mjs files
  unsupported: 5 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=3
  count: files_seen=5
  count: projects_analyzed=1
  count: tsconfig_count=1
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_86a283a7b509eca1924dace6e41821c31a74b18f59967e535c6b028a1cf4f800
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (mise_global)
head_revision: 53524005436e2747a4039e6ce3a1ab936c85cdc1  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK (added after the walkthrough, per the strategist): the scaffold's own build or typecheck, run after the remedies above, to see whether the path to a complete scan left the project buildable. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
?? .lousy-agents/
?? package-lock.json
```
(exit status 0)

**$ npx tsc --noEmit -p .**

```
app/layout.tsx(20,50): error TS2304: Cannot find name 'LayoutProps'.
```
(exit status 2)

**$ npm run build**

```
(output of this non-Coach command elided to its last 15 lines of 33)
  Collecting page data using 3 workers ...
  Generating static pages using 3 workers (0/4) ...
  Generating static pages using 3 workers (1/4) 
  Generating static pages using 3 workers (2/4) 
  Generating static pages using 3 workers (3/4) 
✓ Generating static pages using 3 workers (4/4) in 152ms
  Finalizing page optimization ...

Route (app)
┌ ○ /
└ ○ /_not-found


○  (Static)  prerendered as static content
```
(exit status 0)

_Note: the same typecheck again, now that `npm run build` has run (it writes the types the first run reported missing)_

**$ npx tsc --noEmit -p .**

```

```
(exit status 0)

---

<a id="cell-j6-vite-react-ts-test-outside-tsconfig"></a>

### Cell J6-vite-react-ts-test-outside-tsconfig

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: `npm install` already run, mise not on PATH, no global pin, no project policy; interactive terminal; the repo also has `test/app.test.ts`, committed, outside the `include` of the app tsconfig
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

_Note: added before the first command: `test/app.test.ts` (committed). The scaffold's tsconfig.app.json includes only `src`, tsconfig.node.json only `vite.config.ts`._

**$ npm install --no-audit --no-fund**

```

added 28 packages in 9s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 45524be76c737e48d90e785bad88aa95edfa55db (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 15, excluded: 1, unanalyzable: 0, active signals: 0, diagnostics: 1
No active CodeSignal findings.

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: package-lock.json

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
  excluded: 1 test_only typescript files
coach codesignal: this scan checked files one by one; it did not analyse the TypeScript project, because no project policy was found. Next: coach codesignal --baseline --project-language typescript --suggest-project-config
```
(exit status 0)

_Note: the user follows the command printed on the last line above_

**$ coach codesignal --baseline --project-language typescript --suggest-project-config**  (TTY)

```
Discovered TypeScript roots (directories with a tsconfig.json):
  1. .
Select the roots to include: enter comma-separated numbers from the list above and/or directory paths, then press Enter. At least one repository-relative root is required.
> 
<<<typed: '1\n'>>>
1
Define named layers for architecture-boundary policy. Each layer needs a name and one or more repository-relative path prefixes.
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: 'app\n'>>>
app
Enter comma-separated repository-relative path prefixes for layer "app":
> 
<<<typed: 'src\n'>>>
src
Enter a layer name, or leave blank to finish defining layers:
> 
<<<typed: '\n'>>>

Define forbidden layer-import pairs (a source layer that may not import a destination layer). Leave the source blank to finish.
Enter the source layer name for a forbidden import pair, or leave blank to finish:
> 
<<<typed: '\n'>>>

Enter the name of a required intermediary layer, or leave blank for none:
> 
<<<typed: '\n'>>>

Candidate project config:
  roots: .
  layers:
    - app: src
  forbidden_imports: (none)
  required_layer: (none)
Coverage preview:
  layer "app" (prefixes: src) matches: src/App.tsx, src/main.tsx
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk; commit it to share it. Next: coach codesignal --baseline
```
(exit status 0)

_Note: the user follows 'Next: coach codesignal --baseline', with --scope all added because the task is to scan the test file too_

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision 45524be76c737e48d90e785bad88aa95edfa55db (not a diff comparison)
tracked files discovered: 19, analyzed: 4, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 4, project diagnostics: 1
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: INCOMPLETE; the project results below may be partial
  not evaluated: architecture.layer_bypass, architecture.layer_violation
  cause: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To analyse it, add it to the include of the tsconfig.json that covers the root, or take it out of its exclude; check first whether that file also drives your build. Coach reads each tsconfig.json under a root, and the configs they reference. To accept it as unanalysed, scan with --scope production instead.

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 45524be76c737e48d90e785bad88aa95edfa55db
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
No active CodeSignal findings, but the analysis is incomplete: project analysis did not complete, and the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: project_coverage_incomplete, message: project analysis coverage is incomplete; project observations may be partial
path: , kind: project_lifecycle_indeterminate, message: project lifecycle is indeterminate: head coverage incomplete
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=false
  count: files_analyzed=3
  count: files_seen=8
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000
  project diagnostic: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To analyse it, add it to the include of the tsconfig.json that covers the root, or take it out of its exclude; check first whether that file also drives your build. Coach reads each tsconfig.json under a root, and the configs they reference. To accept it as unanalysed, scan with --scope production instead.

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 45524be76c737e48d90e785bad88aa95edfa55db  model: incomplete  bypass: not_requested  reachability: incomplete
```
(exit status 0)

**$ cat tsconfig.json tsconfig.app.json**

```
{
  "files": [],
  "references": [
    { "path": "./tsconfig.app.json" },
    { "path": "./tsconfig.node.json" }
  ]
}
{
  "compilerOptions": {
    "tsBuildInfoFile": "./node_modules/.tmp/tsconfig.app.tsbuildinfo",
    "target": "es2023",
    "lib": ["ES2023", "DOM"],
    "module": "esnext",
    "types": ["vite/client"],
    "allowArbitraryExtensions": true,
    "skipLibCheck": true,

    /* Bundler mode */
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "verbatimModuleSyntax": true,
    "moduleDetection": "force",
    "noEmit": true,
    "jsx": "react-jsx",

    /* Linting */
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "erasableSyntaxOnly": true,
    "noFallthroughCasesInSwitch": true
  },
  "include": ["src"]
}
```
(exit status 0)

_Note: the user follows the printed remedy literally: 'add it to the include of the tsconfig.json that covers the root'. The root tsconfig.json has `files: []` and references; the config whose include holds `src` is tsconfig.app.json, so `test` is added to that include._

**$ sed -i 's/"include": \["src"\]/"include": ["src", "test"]/' tsconfig.app.json && git diff -- tsconfig.app.json**

```
diff --git a/tsconfig.app.json b/tsconfig.app.json
index 6830b6f..78de928 100644
--- a/tsconfig.app.json
+++ b/tsconfig.app.json
@@ -22,5 +22,5 @@
     "erasableSyntaxOnly": true,
     "noFallthroughCasesInSwitch": true
   },
-  "include": ["src"]
+  "include": ["src", "test"]
 }
```
(exit status 0)

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision 45524be76c737e48d90e785bad88aa95edfa55db (not a diff comparison)
tracked files discovered: 19, analyzed: 4, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 4, project diagnostics: 1
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: INCOMPLETE; the project results below may be partial
  not evaluated: architecture.layer_bypass, architecture.layer_violation
  cause: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To analyse it, add it to the include of the tsconfig.json that covers the root, or take it out of its exclude; check first whether that file also drives your build. Coach reads each tsconfig.json under a root, and the configs they reference. To accept it as unanalysed, scan with --scope production instead.

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 45524be76c737e48d90e785bad88aa95edfa55db
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
No active CodeSignal findings, but the analysis is incomplete: project analysis did not complete, and the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: project_coverage_incomplete, message: project analysis coverage is incomplete; project observations may be partial
path: , kind: project_lifecycle_indeterminate, message: project lifecycle is indeterminate: head coverage incomplete
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json, tsconfig.app.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=false
  count: files_analyzed=3
  count: files_seen=8
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000
  project diagnostic: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To analyse it, add it to the include of the tsconfig.json that covers the root, or take it out of its exclude; check first whether that file also drives your build. Coach reads each tsconfig.json under a root, and the configs they reference. To accept it as unanalysed, scan with --scope production instead.

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 45524be76c737e48d90e785bad88aa95edfa55db  model: incomplete  bypass: not_requested  reachability: incomplete
```
(exit status 0)

_Note: STANDING CHECK: the scaffold's own build, run after the remedy above._

**$ npm run build**

```

> app@0.0.0 build
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 20 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-C1aSjDV5.js   221.92 kB │ gzip: 69.16 kB

✓ built in 131ms
```
(exit status 0)

_Note: the rescan above shows the same head_revision and the same cause: the report says 'report reflects committed HEAD', so the user commits the tsconfig change and scans again_

**$ git add tsconfig.app.json && git commit -q -m 'include test in tsconfig.app.json' && git log --oneline | head -3**

```
[stderr] Author identity unknown
[stderr] 
[stderr] *** Please tell me who you are.
[stderr] 
[stderr] Run
[stderr] 
[stderr]   git config --global user.email "you@example.com"
[stderr]   git config --global user.name "Your Name"
[stderr] 
[stderr] to set your account's default identity.
[stderr] Omit --global to set the identity only in this repository.
[stderr] 
[stderr] fatal: unable to auto-detect email address (got 'root@vm.(none)')
```
(exit status 128)

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision 45524be76c737e48d90e785bad88aa95edfa55db (not a diff comparison)
tracked files discovered: 19, analyzed: 4, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 4, project diagnostics: 1
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: INCOMPLETE; the project results below may be partial
  not evaluated: architecture.layer_bypass, architecture.layer_violation
  cause: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To analyse it, add it to the include of the tsconfig.json that covers the root, or take it out of its exclude; check first whether that file also drives your build. Coach reads each tsconfig.json under a root, and the configs they reference. To accept it as unanalysed, scan with --scope production instead.

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 45524be76c737e48d90e785bad88aa95edfa55db
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
No active CodeSignal findings, but the analysis is incomplete: project analysis did not complete, and the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: project_coverage_incomplete, message: project analysis coverage is incomplete; project observations may be partial
path: , kind: project_lifecycle_indeterminate, message: project lifecycle is indeterminate: head coverage incomplete
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json, tsconfig.app.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=false
  count: files_analyzed=3
  count: files_seen=8
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000
  project diagnostic: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To analyse it, add it to the include of the tsconfig.json that covers the root, or take it out of its exclude; check first whether that file also drives your build. Coach reads each tsconfig.json under a root, and the configs they reference. To accept it as unanalysed, scan with --scope production instead.

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 45524be76c737e48d90e785bad88aa95edfa55db  model: incomplete  bypass: not_requested  reachability: incomplete
```
(exit status 0)

_Note: the commit above failed only because this cell's fresh HOME has no git identity (a recording-environment artifact, not Coach). A repository-local identity is set as environment setup, not as a step of the user's journey, and the commit is repeated._

**$ git add tsconfig.app.json && git commit -q -m 'include test in tsconfig.app.json' && git log --oneline | head -3**

```
d4105ae include test in tsconfig.app.json
45524be add test/app.test.ts
7387d8a scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision d4105ae4e4c3a1838a51921b6dfedc441bb0a7f9 (not a diff comparison)
tracked files discovered: 19, analyzed: 4, unsupported: 15, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), not committed at HEAD.
WARNING: the project policy .lousy-agents/coach.json is on disk and not committed at HEAD; this scan used it.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: d4105ae4e4c3a1838a51921b6dfedc441bb0a7f9
  root: .  candidate_files: 4  analyzed_files: 4
matched_layers: app
2 of 4 project files under the configured roots sit outside every declared layer.
Complete scan found no configured covered match, but the project policy on disk is not committed at HEAD.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: worktree_not_clean, message: working tree is not clean: .lousy-agents/coach.json, package-lock.json
path: , kind: worktree_report_reflects_committed_head, message: report reflects committed HEAD

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=4
  count: files_seen=8
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e8ee7889ff25cb6430a12fc3265e016e09e1f66b1af2af862286fa64811b181b (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: d4105ae4e4c3a1838a51921b6dfedc441bb0a7f9  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
  inspect_diagnostics: resolve or explicitly accept reported limitations before trusting the absence of findings
```
(exit status 0)

_Note: STANDING CHECK: the scaffold's own build, run after the remedy above._

**$ npm run build**

```

> app@0.0.0 build
> tsc -b && vite build

vite v8.4.1 building client environment for production...
transforming...
✓ 20 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                   0.45 kB │ gzip:  0.29 kB
dist/assets/react-CHdo91hT.svg    4.12 kB │ gzip:  2.06 kB
dist/assets/vite-BF8QNONU.svg     8.70 kB │ gzip:  1.60 kB
dist/assets/hero-CLDdwZDr.png    13.05 kB
dist/assets/index-D64VDMd1.css    4.10 kB │ gzip:  1.47 kB
dist/assets/index-C1aSjDV5.js   221.92 kB │ gzip: 69.16 kB

✓ built in 117ms
```
(exit status 0)

_Note: STANDING CHECK, second form: `tsc -p` on the config that was edited._

**$ npx tsc -p tsconfig.app.json**

```

```
(exit status 0)

---
