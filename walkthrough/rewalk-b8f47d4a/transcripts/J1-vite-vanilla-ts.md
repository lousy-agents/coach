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
