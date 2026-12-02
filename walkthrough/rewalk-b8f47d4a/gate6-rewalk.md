# Gate 6 re-walk on the fix head b8f47d4a (PR #1163)

The same twenty cells as the first walkthrough (main f4a68651), driven by the same harness, on a Coach binary built from `claude/gate6-messages` at b8f47d4a. Each cell is a fresh git repository holding a committed scaffold, a fresh empty HOME, and a PATH of only `git`, `node`, `npm`, `npx`, `coach` (plus `mise` where the cell says so). The user follows what Coach prints; where the printed line says to commit the policy, the user commits it first. `npm install` and `mise use -g` ran against the real network.

Result: no cell strands (0 of 20). The cells that reach a complete scan print `No findings in 2 of 3 project files; 1 file (vite.config.ts) is outside every declared layer, so no layer rule was applied to it.` and no worktree warning after the printed `npm install`, and the scaffold's own build or typecheck passes after them. J1 and J3 for Next.js and React Router (no mise) end on the numbered route, one step per line, with the pin command alone on its line and the global-pin disclosure under it; step 1, installing mise, is outside what these cells can do, and J2 and J5 are the same state with mise present (complete). J4 (no terminal) prints the one terminal command, and the refusal says to commit the policy and rerun. J6 follows the printed separate-tsconfig route to a complete scan; it names two files outside every layer (`test/app.test.ts`, `vite.config.ts`).

Known, not fixed here: the first stderr line `typescript_compiler_missing: run ... --check-project` still prints above the route (follow-up filed by the chief).

## Cell table

| cell | scaffold | npm install done | mise | global pin | policy at start | terminal | last Coach command run | exit | "project coverage: complete" printed | the scaffold's own build / typecheck run afterwards (standing check) | transcript |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| J1-vite-react-ts | vite-react-ts | no | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J1-vite-react-ts](#cell-j1-vite-react-ts) |
| J1-vite-react-compiler-ts | vite-react-compiler-ts | no | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J1-vite-react-compiler-ts](#cell-j1-vite-react-compiler-ts) |
| J1-vite-vanilla-ts | vite-vanilla-ts | no | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J1-vite-vanilla-ts](#cell-j1-vite-vanilla-ts) |
| J1-next-16.4.6 | next-16.4.6 | no | absent | absent | none | yes | `coach codesignal --baseline --check-project --project-language typescript` | 0 | no | not run (no `node_modules` in this cell) | [J1-next-16.4.6](#cell-j1-next-1646) |
| J1-react-router-8.5.3 | react-router-8.5.3 | no | absent | absent | none | yes | `coach codesignal --baseline --check-project --project-language typescript` | 0 | no | not run (no `node_modules` in this cell) | [J1-react-router-8.5.3](#cell-j1-react-router-853) |
| J2-vite-react-ts | vite-react-ts | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J2-vite-react-ts](#cell-j2-vite-react-ts) |
| J2-vite-react-compiler-ts | vite-react-compiler-ts | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J2-vite-react-compiler-ts](#cell-j2-vite-react-compiler-ts) |
| J2-vite-vanilla-ts | vite-vanilla-ts | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J2-vite-vanilla-ts](#cell-j2-vite-vanilla-ts) |
| J2-next-16.4.6 | next-16.4.6 | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | not run (no `node_modules` in this cell) | [J2-next-16.4.6](#cell-j2-next-1646) |
| J2-react-router-8.5.3 | react-router-8.5.3 | no | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | not run (no `node_modules` in this cell) | [J2-react-router-8.5.3](#cell-j2-react-router-853) |
| J3-vite-react-ts | vite-react-ts | yes | absent | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npm run build` exit 0) | [J3-vite-react-ts](#cell-j3-vite-react-ts) |
| J3-next-16.4.6 | next-16.4.6 | yes | absent | absent | none | yes | `coach codesignal --baseline` | 2 | no | `npx tsc --noEmit -p .` exit 2); `npm run build` exit 0); `npx tsc --noEmit -p .` exit 0) | [J3-next-16.4.6](#cell-j3-next-1646) |
| J3-react-router-8.5.3 | react-router-8.5.3 | yes | absent | absent | none | yes | `coach codesignal --baseline` | 2 | no | `npm run typecheck` exit 0); `npm run build` exit 0) | [J3-react-router-8.5.3](#cell-j3-react-router-853) |
| J4-vite-react-ts | vite-react-ts | no | present | present | none | no (--no-interactive, no terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules` in this cell) | [J4-vite-react-ts](#cell-j4-vite-react-ts) |
| J4-vite-react-compiler-ts | vite-react-compiler-ts | no | present | present | none | no (--no-interactive, no terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules` in this cell) | [J4-vite-react-compiler-ts](#cell-j4-vite-react-compiler-ts) |
| J4-vite-vanilla-ts | vite-vanilla-ts | no | present | present | none | no (--no-interactive, no terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules` in this cell) | [J4-vite-vanilla-ts](#cell-j4-vite-vanilla-ts) |
| J4-next-16.4.6 | next-16.4.6 | no | present | present | none | no (--no-interactive, no terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules` in this cell) | [J4-next-16.4.6](#cell-j4-next-1646) |
| J4-react-router-8.5.3 | react-router-8.5.3 | no | present | present | none | no (--no-interactive, no terminal) | `coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive` | 2 | no | not run (no `node_modules` in this cell) | [J4-react-router-8.5.3](#cell-j4-react-router-853) |
| J5-next-16.4.6 | next-16.4.6 | yes | present | absent | none | yes | `coach codesignal --baseline` | 0 | yes | `npx tsc --noEmit -p .` exit 2); `npm run build` exit 0); `npx tsc --noEmit -p .` exit 0) | [J5-next-16.4.6](#cell-j5-next-1646) |
| J6-vite-react-ts-test-outside-tsconfig | vite-react-ts-test-outside-tsconfig | yes | absent | absent | none | yes (and --scope all) | `coach codesignal --baseline --scope all` | 0 | yes | `npm run build` exit 0); `npm run build` exit 0) | [J6-vite-react-ts-test-outside-tsconfig](#cell-j6-vite-react-ts-test-outside-tsconfig) |

## Transcripts

<a id="cell-j1-vite-react-ts"></a>

### Cell J1-vite-react-ts

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 039edd241b331e6e9f47098228f51f808c4923cb (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
5d208e5 add the Coach project policy
039edd2 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 5d208e56f05c28b36bbcf91a10f245002ccdabad (language: typescript)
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

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user follows the printed route: the package manager's install, then reruns the scan_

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
Repository Baseline for revision 5d208e56f05c28b36bbcf91a10f245002ccdabad (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 5d208e56f05c28b36bbcf91a10f245002ccdabad
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (vite.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 6 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 5d208e56f05c28b36bbcf91a10f245002ccdabad  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 163ms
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
Repository Baseline for revision ad357b10153853d3765e3fbcc8b68ad7c2711455 (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
72ea333 add the Coach project policy
ad357b1 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 72ea333a8ac04c81c1a331e721da487c80296326 (language: typescript)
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

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user follows the printed route: the package manager's install, then reruns the scan_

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
Repository Baseline for revision 72ea333a8ac04c81c1a331e721da487c80296326 (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 72ea333a8ac04c81c1a331e721da487c80296326
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (vite.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 6 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 72ea333a8ac04c81c1a331e721da487c80296326  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 521ms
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
Repository Baseline for revision 856f8a9889fe3ebe0fc39a39894a39567ca7ab8d (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
60b6c46 add the Coach project policy
856f8a9 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 60b6c46b9ff6582a6baf3b718eec07f827549b28 (language: typescript)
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

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user follows the printed route: the package manager's install, then reruns the scan_

**$ npm install --no-audit --no-fund**

```

added 17 packages in 12s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 60b6c46b9ff6582a6baf3b718eec07f827549b28 (not a diff comparison)
tracked files discovered: 13, analyzed: 2, unsupported: 11, excluded: 0, unanalyzable: 0, active signals: 1 (1 file-local, 0 project), diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 60b6c46b9ff6582a6baf3b718eec07f827549b28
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

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 3 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 60b6c46b9ff6582a6baf3b718eec07f827549b28  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 54ms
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
Repository Baseline for revision 91ae1a70345d5bb939f0ff1219113b6c64a79339 (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
093e000 add the Coach project policy
91ae1a7 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: the TypeScript project analysis did not run. This project declares TypeScript ^5, which cannot supply 7.0.2, and mise is not installed.
1) Install and activate mise: https://mise.jdx.dev/getting-started.html
2) Pin TypeScript 7.0.2 in your global mise config. That changes tsc for every directory without its own mise pin; Coach changes nothing in this project. Undo with mise unuse -g npm:typescript. Run:
   mise use -g npm:typescript@7.0.2
3) Rerun in this directory: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 093e00081a4861cc5a2b9659a4cf18886954d3c2 (language: typescript)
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
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the message's step 1 is installing mise, which this cell cannot do; the same state with mise present is the J2 cell_

---

<a id="cell-j1-react-router-853"></a>

### Cell J1-react-router-8.5.3

- scaffold: `create-react-router-8.5.3-default` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise not on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision ab703ebe2ae6ba39ca90220feaa726db96b27f2d (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5.9.3, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
d75bead add the Coach project policy
ab703eb scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: the TypeScript project analysis did not run. This project declares TypeScript ^5.9.3, which cannot supply 7.0.2, and mise is not installed.
1) Install and activate mise: https://mise.jdx.dev/getting-started.html
2) Pin TypeScript 7.0.2 in your global mise config. That changes tsc for every directory without its own mise pin; Coach changes nothing in this project. Undo with mise unuse -g npm:typescript. Run:
   mise use -g npm:typescript@7.0.2
3) Rerun in this directory: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision d75bead8625200811e6e41c00dc4a243fca649bf (language: typescript)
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
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing
  package_manager_version_unverifiable package_manager_kind=mise_project
  package_manager_version_unverifiable package_manager_kind=mise_global

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
  resolve_package_manager (executable=false) package_manager_kind=mise_project
  resolve_package_manager (executable=false) package_manager_kind=mise_global
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the message's step 1 is installing mise, which this cell cannot do; the same state with mise present is the J2 cell_

---

<a id="cell-j2-vite-react-ts"></a>

### Cell J2-vite-react-ts

- scaffold: `create-vite-9.4.0-react-ts` (committed as generated into a fresh git repo; the scaffold's own .gitignore applies)
- starting state: no `npm install`, mise on PATH, no global TypeScript pin, no project policy; interactive terminal
- PATH: `git, node, npm, npx, coach, mise` only; fresh empty HOME

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 6f27767f4db30c89efc3302c308391cf37672e3f (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
364c842 add the Coach project policy
6f27767 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 364c8424b19531a03ee2c25a19c59d4ef66b98aa (language: typescript)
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

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user follows the printed route: the package manager's install, then reruns the scan_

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
Repository Baseline for revision 364c8424b19531a03ee2c25a19c59d4ef66b98aa (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 364c8424b19531a03ee2c25a19c59d4ef66b98aa
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (vite.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 6 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 364c8424b19531a03ee2c25a19c59d4ef66b98aa  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 152ms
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
Repository Baseline for revision 5cb886564d7232433300681552561c522d944750 (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
e4ec50c add the Coach project policy
5cb8865 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision e4ec50c262fa7497cc308eeece7d35c89c9cf6de (language: typescript)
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

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user follows the printed route: the package manager's install, then reruns the scan_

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
Repository Baseline for revision e4ec50c262fa7497cc308eeece7d35c89c9cf6de (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: e4ec50c262fa7497cc308eeece7d35c89c9cf6de
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (vite.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 6 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: e4ec50c262fa7497cc308eeece7d35c89c9cf6de  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 445ms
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
Repository Baseline for revision d4802ce8c5a9f38bf2e683dffdad80641736c8bc (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: src): files could not be determined (the TypeScript compiler check reports typescript_compiler_missing; you can approve this policy now, and install the project's dependencies before the next scan, which checks its file coverage); this preview does not mean the layer is empty
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
ae9e30f add the Coach project policy
d4802ce scaffold as generated
(killed after timeout)
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision ae9e30f08ba69f3c34f56ebe9a700de075adaacf (language: typescript)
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

Next actions:
  prepare_compiler (executable=false) supported=7.0.2 detail=Coach cannot install TypeScript for this project. Run your package manager's install (npm, pnpm, or Bun), then rerun this command to see which TypeScript version it installed.
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user follows the printed route: the package manager's install, then reruns the scan_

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
Repository Baseline for revision ae9e30f08ba69f3c34f56ebe9a700de075adaacf (not a diff comparison)
tracked files discovered: 13, analyzed: 2, unsupported: 11, excluded: 0, unanalyzable: 0, active signals: 1 (1 file-local, 0 project), diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: ae9e30f08ba69f3c34f56ebe9a700de075adaacf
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

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 3 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: ae9e30f08ba69f3c34f56ebe9a700de075adaacf  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 85ms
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
Repository Baseline for revision 91926ec3e198ee0e9ca7162a2549924263775193 (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
1fd7613 add the Coach project policy
91926ec scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript.
Then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision 1fd76132720817971cc7344c110856ea0b8a91c9 (language: typescript)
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
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user runs the pin command the message printed_

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.9s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.9s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

_Note: then reruns the scan_

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 1fd76132720817971cc7344c110856ea0b8a91c9 (not a diff comparison)
tracked files discovered: 17, analyzed: 3, unsupported: 14, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_86a283a7b509), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 1fd76132720817971cc7344c110856ea0b8a91c9
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (next.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 3 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (mise_global)
head_revision: 1fd76132720817971cc7344c110856ea0b8a91c9  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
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
Repository Baseline for revision 171bd1364e56f8f928ad3ca4c1bd87d12c60a26b (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5.9.3, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
cf129e3 add the Coach project policy
171bd13 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_compiler_missing: run coach codesignal --baseline --check-project --project-language typescript
Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript.
Then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: the user reads the scan's compiler message_

**$ coach codesignal --baseline --check-project --project-language typescript**  (TTY)

```
Project readiness for revision cf129e34eef3259307b293766c58086b83c3fdd1 (language: typescript)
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
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
  package_manager: not_checked

Gaps:
  typescript_compiler_missing

Next actions:
  prepare_compiler (executable=false) supported=7.0.2
    detail:
      Coach analyses with TypeScript 7.0.2. This project declares ^5.9.3 (no TypeScript installed). To scan it without changing the project, make 7.0.2 available through mise, with this command:
        mise use -g npm:typescript@7.0.2
      That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript. If mise is not installed, install and activate it first: https://mise.jdx.dev/getting-started.html
```
(exit status 0)

_Note: the user runs the check the first line of the previous output named_

_Note: the user runs the pin command the message printed_

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.5s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.5s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

_Note: then reruns the scan_

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision cf129e34eef3259307b293766c58086b83c3fdd1 (not a diff comparison)
tracked files discovered: 22, analyzed: 6, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_86a283a7b509), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: cf129e34eef3259307b293766c58086b83c3fdd1
  root: .  candidate_files: 6  analyzed_files: 6
matched_layers: app
2 of 6 project files under the configured roots sit outside every declared layer.
No findings in 4 of 6 project files; 2 files (react-router.config.ts, vite.config.ts) are outside every declared layer, so no layer rule was applied to them.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 1 (no extension) files
  unsupported: 1 .css files
  unsupported: 1 .dockerignore files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 3 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (mise_global)
head_revision: cf129e34eef3259307b293766c58086b83c3fdd1  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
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
Repository Baseline for revision 41403bd726dddcb06ea08c738d57de757ea0dff6 (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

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
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
5333b4b add the Coach project policy
41403bd scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 5333b4bf23a148be056dbeb164567c36aa5dd581 (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 5333b4bf23a148be056dbeb164567c36aa5dd581
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (vite.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 6 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 5333b4bf23a148be056dbeb164567c36aa5dd581  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 122ms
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

added 352 packages in 33s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 4ac5e4cb3458088d43745892a0ffd66a4521fb98 (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
fca966f add the Coach project policy
4ac5e4c scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_version_mismatch (.@5.9.3): run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: the TypeScript project analysis did not run. This project declares TypeScript ^5 (installed 5.9.3), which cannot supply 7.0.2, and mise is not installed.
1) Install and activate mise: https://mise.jdx.dev/getting-started.html
2) Pin TypeScript 7.0.2 in your global mise config. That changes tsc for every directory without its own mise pin; Coach changes nothing in this project. Undo with mise unuse -g npm:typescript. Run:
   mise use -g npm:typescript@7.0.2
3) Rerun in this directory: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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
✓ Generating static pages using 3 workers (4/4) in 147ms
  Finalizing page optimization ...

Route (app)
┌ ○ /
└ ○ /_not-found


○  (Static)  prerendered as static content
```
(exit status 0)

_Note: the same typecheck again, now that `npm run build` has run_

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

added 178 packages in 14s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision 489b1e8dca0296f611df9648f3358f6bc2fa1d4d (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5.9.3, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
cc8ccbc add the Coach project policy
489b1e8 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_version_mismatch (.@5.9.3): run coach codesignal --baseline --check-project --project-language typescript
coach codesignal: the TypeScript project analysis did not run. This project declares TypeScript ^5.9.3 (installed 5.9.3), which cannot supply 7.0.2, and mise is not installed.
1) Install and activate mise: https://mise.jdx.dev/getting-started.html
2) Pin TypeScript 7.0.2 in your global mise config. That changes tsc for every directory without its own mise pin; Coach changes nothing in this project. Undo with mise unuse -g npm:typescript. Run:
   mise use -g npm:typescript@7.0.2
3) Rerun in this directory: coach codesignal --baseline --project-language typescript
```
(exit status 2)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 71ms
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
[stderr] mise ✓ npm:typescript@7.0.2  1.8s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.8s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision c6ab2540160848936a916c7da89d161a61453ede (not a diff comparison)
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
[stderr] coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

_Note: the user asks the tool for help if the output names no next step_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]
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

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal: no terminal is available, so Coach will not ask for or write a policy here. Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun here.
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
[stderr] mise ✓ npm:typescript@7.0.2  1.5s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.5s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 812d6b32f981f969fb3241089370ef96fd2cee3c (not a diff comparison)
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
[stderr] coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

_Note: the user asks the tool for help if the output names no next step_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]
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

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal: no terminal is available, so Coach will not ask for or write a policy here. Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun here.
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
[stderr] mise ✓ npm:typescript@7.0.2  1.4s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.4s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision f8a3aad6838d6bb4587ecc98c76ddace6caf5050 (not a diff comparison)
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
[stderr] coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

_Note: the user asks the tool for help if the output names no next step_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]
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

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal: no terminal is available, so Coach will not ask for or write a policy here. Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun here.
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
[stderr] mise ✓ npm:typescript@7.0.2  2.0s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 2.0s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 804b1f3904ec08e099ee1ffb61d08bb7af29f552 (not a diff comparison)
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
[stderr] coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

_Note: the user asks the tool for help if the output names no next step_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]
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

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal: no terminal is available, so Coach will not ask for or write a policy here. Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun here.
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
[stderr] mise ░░░░░░░░░░░░░░░░ 0/1 · 3.0s
[stderr]   npm:typescript@7.0.2  checking package  3.0s
[stderr] mise ✓ npm:typescript@7.0.2  5.0s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 5.0s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline --no-interactive**

```
Repository Baseline for revision 7f795ff40421e951602a557cfb2c6729513b802f (not a diff comparison)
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
[stderr] coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

_Note: the user asks the tool for help if the output names no next step_

**$ coach codesignal --help**

```
usage: coach codesignal (--base <ref> | --baseline) [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage] [--worktree]
   or: coach codesignal --worktree [--format text|json] [--scope production|all] [--min-severity high|medium|advisory|low] [--top N] [--build-target <package>] [--project-config <path>] [--project-language go|typescript] [--no-interactive] [--fail-on-incomplete-coverage]
   or: coach codesignal --baseline --suggest-project-config [--output <path>]
   or: coach codesignal --baseline --suggest-project-config --project-language typescript [--output <path>]
   or: coach codesignal --baseline --check-project --project-language typescript [--project-config <path>] [--format text|json]
   or: coach codesignal --baseline --prepare-compiler --project-language typescript [--project-config <path>]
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

**$ coach codesignal --baseline --suggest-project-config --project-language typescript --no-interactive**

```
[stderr] coach codesignal: no terminal is available, so Coach will not ask for or write a policy here. Run this once in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config. Then commit .lousy-agents/coach.json and rerun here.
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

added 352 packages in 34s
[stderr] npm notice
[stderr] npm notice New major version of npm available! 11.19.1 -> 12.2.3
[stderr] npm notice Changelog: https://github.com/npm/cli/releases/tag/v12.2.3
[stderr] npm notice To update run: npm install -g npm@12.2.3
[stderr] npm notice
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision f80fed26d2dda753d118008e05495c61c2e420fc (not a diff comparison)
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
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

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
  layer "app" (prefixes: app): files cannot be listed yet
  Coach cannot list this policy's files yet because the TypeScript compiler is not set up (this project declares ^5, which cannot supply 7.0.2). You can approve this policy now. Its file coverage is checked on the next scan, which will tell you what to run first.
  discovered directories no declared layer matches: .
Type 'approve' to write this project config, or anything else to cancel without writing:
> 
<<<typed: 'approve\n'>>>
approve
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
de1a259 add the Coach project policy
f80fed2 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
typescript_version_mismatch (.@5.9.3): run coach codesignal --baseline --check-project --project-language typescript
Coach analyses with TypeScript 7.0.2. This project declares ^5 (installed 5.9.3). To scan it without changing the project, make 7.0.2 available through mise, with this command:
  mise use -g npm:typescript@7.0.2
That is a global mise pin: a bare tsc in any directory without its own mise pin, including this project, becomes 7.0.2; undo with mise unuse -g npm:typescript.
Then rerun: coach codesignal --baseline --project-language typescript
```
(exit status 2)

**$ mise use -g npm:typescript@7.0.2**

```
[stderr] mise by @jdx – installing 1 tool
[stderr] mise ✓ npm:typescript@7.0.2  1.9s
[stderr] mise ████████████████ 1/1 · installed 1 tool in 1.9s
mise ~/.config/mise/config.toml tools: npm:typescript@7.0.2
```
(exit status 0)

**$ coach codesignal --baseline**  (TTY)

```
Repository Baseline for revision de1a25989799ff73d5d924a20ce6e6afbf11829e (not a diff comparison)
tracked files discovered: 17, analyzed: 3, unsupported: 14, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_86a283a7b509), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: de1a25989799ff73d5d924a20ce6e6afbf11829e
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
1 of 3 project files under the configured roots sit outside every declared layer.
No findings in 2 of 3 project files; 1 file (next.config.ts) is outside every declared layer, so no layer rule was applied to it.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 1 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .ico files
  unsupported: 3 .json files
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
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (mise_global)
head_revision: de1a25989799ff73d5d924a20ce6e6afbf11829e  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK (as in the first walkthrough): the scaffold's own build or typecheck, run after the remedies above. Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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
✓ Generating static pages using 3 workers (4/4) in 145ms
  Finalizing page optimization ...

Route (app)
┌ ○ /
└ ○ /_not-found


○  (Static)  prerendered as static content
```
(exit status 0)

_Note: the same typecheck again, now that `npm run build` has run_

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
Repository Baseline for revision c8de92f535bdffa1c48b3f3789537777348040f9 (not a diff comparison)
tracked files discovered: 19, analyzed: 3, unsupported: 15, excluded: 1, unanalyzable: 0, active signals: 0, diagnostics: 0
No active CodeSignal findings.

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 5 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files
  excluded: 1 test_only typescript files
coach codesignal: this scan checked files one by one. It did not analyze the TypeScript project because no project policy was found. Next, in a terminal: coach codesignal --baseline --project-language typescript --suggest-project-config (it asks you to review and approve a policy), then commit .lousy-agents/coach.json
```
(exit status 0)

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
coach codesignal: wrote .lousy-agents/coach.json (untracked). The next scan reads it from disk. Next: commit .lousy-agents/coach.json, then coach codesignal --baseline
```
(exit status 0)

_Note: the user follows the printed next step: commit the policy, then scan_

**$ git add .lousy-agents/coach.json && git commit -q -m 'add the Coach project policy' && git log --oneline | head -3**

```
4f5c0cb add the Coach project policy
c8de92f add test/app.test.ts
df6ecb7 scaffold as generated
```
(exit status 0)

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision 4f5c0cbade45c792c8a7f65fc580416d8063df19 (not a diff comparison)
tracked files discovered: 20, analyzed: 4, unsupported: 16, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 2, project diagnostics: 1
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: INCOMPLETE; the project results below may be partial
  not evaluated: architecture.layer_bypass, architecture.layer_violation
  cause: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To accept it as unanalysed, scan with --scope production instead. To analyse it, add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists it. A files entry is a literal path, so a glob belongs in include. If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves it out. Your build's config for the root is not named here, because no single config is known to cover test/app.test.ts. Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits.

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 4f5c0cbade45c792c8a7f65fc580416d8063df19
  root: .  candidate_files: 3  analyzed_files: 3
matched_layers: app
No active CodeSignal findings, but the analysis is incomplete: project analysis did not complete.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Diagnostics:
path: , kind: project_coverage_incomplete, message: project analysis coverage is incomplete; project observations may be partial
path: , kind: project_lifecycle_indeterminate, message: project lifecycle is indeterminate: head coverage incomplete

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 6 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=false
  count: files_analyzed=3
  count: files_seen=8
  count: projects_analyzed=3
  count: tsconfig_count=3
  budget: timeout_ms=60000
  project diagnostic: project_root_sources_unlisted: root ".": 1 TypeScript file listed by no tsconfig.json read in this scan was not analysed (test/app.test.ts). To accept it as unanalysed, scan with --scope production instead. To analyse it, add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists it. A files entry is a literal path, so a glob belongs in include. If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves it out. Your build's config for the root is not named here, because no single config is known to cover test/app.test.ts. Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits.

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 4f5c0cbade45c792c8a7f65fc580416d8063df19  model: incomplete  bypass: not_requested  reachability: incomplete
```
(exit status 0)

_Note: the user follows the printed route: a separate tsconfig.json in a tests directory whose include reaches ../test, committed, then rerun_

**$ mkdir -p tests && printf '{\n  "compilerOptions": {"noEmit": true, "strict": true},\n  "include": ["../test"]\n}\n' > tests/tsconfig.json && git add tests/tsconfig.json && git commit -q -m 'add a tsconfig for the tests' && git status --short**

```
?? package-lock.json
```
(exit status 0)

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision 13c34ba15069d9bef43d3eb03d3f2530af4416dd (not a diff comparison)
tracked files discovered: 21, analyzed: 4, unsupported: 17, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 13c34ba15069d9bef43d3eb03d3f2530af4416dd
  root: .  candidate_files: 4  analyzed_files: 4
matched_layers: app
2 of 4 project files under the configured roots sit outside every declared layer.
No findings in 2 of 4 project files; 2 files (test/app.test.ts, vite.config.ts) are outside every declared layer, so no layer rule was applied to them.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 7 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=4
  count: files_seen=9
  count: projects_analyzed=4
  count: tsconfig_count=4
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 13c34ba15069d9bef43d3eb03d3f2530af4416dd  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK: the scaffold's own build after the remedy; Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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

✓ built in 142ms
```
(exit status 0)

_Note: the user follows the printed route: a separate tsconfig.json in a tests directory whose include reaches ../test, committed, then rerun_

**$ mkdir -p tests && printf '{\n  "compilerOptions": {"noEmit": true, "strict": true},\n  "include": ["../test"]\n}\n' > tests/tsconfig.json && git add tests/tsconfig.json && git commit -q -m 'add a tsconfig for the tests' && git status --short**

```
On branch main
Untracked files:
  (use "git add <file>..." to include in what will be committed)
	package-lock.json

nothing added to commit but untracked files present (use "git add" to track)
```
(exit status 1)

**$ coach codesignal --baseline --scope all**  (TTY)

```
Repository Baseline for revision 13c34ba15069d9bef43d3eb03d3f2530af4416dd (not a diff comparison)
tracked files discovered: 21, analyzed: 4, unsupported: 17, excluded: 0, unanalyzable: 0, active signals: 0, diagnostics: 0
policy: .lousy-agents/coach.json (pcfg_3a787fc99e7b), same as HEAD.
language: typescript (from the policy)
project coverage: complete

Project scope:
inclusion: TypeScript files are those the snapshot tsconfig includes. Under --scope production the project rules leave out a test file, as the file-local rules do; under --scope all a test file the tsconfig includes is analyzed too.
pattern_set: ts-source-sink-registry@1
head_revision: 13c34ba15069d9bef43d3eb03d3f2530af4416dd
  root: .  candidate_files: 4  analyzed_files: 4
matched_layers: app
2 of 4 project files under the configured roots sit outside every declared layer.
No findings in 2 of 4 project files; 2 files (test/app.test.ts, vite.config.ts) are outside every declared layer, so no layer rule was applied to them.
Project summary: active=0, introduced=0, existing=0, resolved=0, baseline=0, unknown=0

Coverage:
  unsupported: 2 .css files
  unsupported: 1 .gitignore files
  unsupported: 1 .html files
  unsupported: 7 .json files
  unsupported: 1 .md files
  unsupported: 1 .png files
  unsupported: 4 .svg files

Project coverage: phase=ts_sidecar_build, complete=true
  count: files_analyzed=4
  count: files_seen=9
  count: projects_analyzed=4
  count: tsconfig_count=4
  budget: timeout_ms=60000

Project provenance:
language: typescript
config_digest: pcfg_3a787fc99e7badf13e20dffa34ab4def3b16601a619df84b52fb54e9d6558be7
analyzer: coach-ts-project-sidecar@1 sha256:e4874604ef9dd88c9cb9d6f83a01d6f76755969c37bc12c1556046b57a4b10e9 (protocol 1)
selected_roots: .
runtime: node v24.22.3 (path)
compiler: 7.0.2 (project)
head_revision: 13c34ba15069d9bef43d3eb03d3f2530af4416dd  model: complete  bypass: not_requested  reachability: complete

Next actions:
  record_baseline: retain the reported HEAD revision for a future `--base <revision>` comparison; Coach persists nothing
  review_policy_coverage: inspect selected roots and matched/unmatched layers against intent; revise the committed policy if they do not express it
```
(exit status 0)

_Note: STANDING CHECK: the scaffold's own build after the remedy; Output of these non-Coach commands is elided to its last 15 lines._

**$ git status --short**

```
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
