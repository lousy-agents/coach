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
