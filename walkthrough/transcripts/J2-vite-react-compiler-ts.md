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
