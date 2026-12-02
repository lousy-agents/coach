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
