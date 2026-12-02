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
