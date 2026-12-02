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
