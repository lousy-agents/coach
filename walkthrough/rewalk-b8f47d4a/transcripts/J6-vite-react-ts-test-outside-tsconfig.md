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
