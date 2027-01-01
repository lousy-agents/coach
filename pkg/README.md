# Go packages

These are the Go packages behind the [`coach`](../README.md) CLI. Coach reports structural risk in Go and TypeScript code, such as hidden mutation of inputs, check-then-act races, tight coupling, and imports that cross the layers you define. It runs locally and calls no model.

You do not need these packages to use Coach. Install the CLI instead. Use a package here only if you want Coach's analysis inside your own Go program.

[`noshow`](./noshow/) is separate. It does not analyze code, and the CLI does not use it. It finds the instructions that a coding agent never loads.

## Which package do you want?

| Package | Use it to | Built for outside use? |
| --- | --- | --- |
| [`semantics`](./semantics/) | Analyze one Go, TypeScript, or TSX file from raw bytes: syntax check, imports, branching metrics, cognitive complexity, and pattern findings. | **Yes.** This is the one to start with. |
| [`noshow`](./noshow/) | Check a repository's coding agent setup, such as `CLAUDE.md`, `AGENTS.md`, and Copilot instructions, for links and Claude Code `@` imports that lead nowhere, and for path patterns that the agent cannot read. | **Yes.** It works on its own. Start with [its introduction](../README.md#noshow-find-the-agent-instructions-that-never-load). |
| [`githubingest`](./githubingest/) | Read files from a GitHub repository as a GitHub App installation, with symlink detection and size budgets. | Yes, but it is optional and unrelated to analysis. |
| [`codesignal`](./codesignal/) | Turn `semantics` results into ranked, change-aware findings (`introduced`, `existing`, `resolved`) with stable fingerprints. This is what `coach codesignal` prints. | Partly. Its API is wide and shaped by the CLI. |
| [`projectmodel`](./projectmodel/) | Build a whole-repository graph for Go and TypeScript projects: modules, packages, import edges, call graphs, and layer membership. | No. Treat it as CLI internals. |
| [`domain`](./domain/) | Hold the project-model types that `codesignal` and `projectmodel` share. | No. You get it as a dependency of the two above. |

If you only want to try Coach's analysis from code, start with [`semantics`](./semantics/). If you work in Node.js, see [`js/semantics`](../js/semantics/), which wraps the same analyzer.

## How they fit together

```text
raw source bytes ──► semantics ──► codesignal ──► coach codesignal report
                                       ▲
git repository  ──► projectmodel ──────┘   (layer policy, project scope)

GitHub repository ──► githubingest ──► bytes   (optional, separate)
```

`semantics` does not import `githubingest`, and `githubingest` does not import `semantics`. If you only analyze bytes, you never pull in a GitHub client.

## Install

All packages are in one module, `github.com/lousy-agents/coach`. It needs Go 1.26.7 or later. In your Go module (run `go mod init` first if you do not have one), add the package you want:

```sh
go get github.com/lousy-agents/coach/pkg/semantics@latest
```

Go builds only the packages you import. `semantics` brings in one third-party module, [`gotreesitter`](https://github.com/odvcencio/gotreesitter), a pure-Go Tree-sitter runtime. You do not need CGO or a C toolchain. `noshow` brings in one other, [`go.yaml.in/yaml/v4`](https://github.com/yaml/go-yaml). Coach v0.16.0 and earlier releases do not have `noshow`. [Its introduction](../README.md#noshow-find-the-agent-instructions-that-never-load) says how to get it when no later release is out.

## Stability

Coach is experimental and stays on 0.x. Any exported API can change between releases, and release notes may not announce every change. Two things are firmer than the rest:

- The `snake_case` JSON field names of `semantics.Result` and the types it contains. A golden-file test locks them.
- The `semantics` error sentinels (`ErrSyntax`, `ErrEmptyContent`, and the others) and `*semantics.SyntaxError`.

`noshow` has its own [compatibility policy](../docs/noshow/compatibility.md).

Pin a release tag from the [releases page](https://github.com/lousy-agents/coach/releases) rather than tracking `main`.

## Reference

API reference is in each package's Go doc: run `go doc ./pkg/<name>` in a clone, or browse the module on [pkg.go.dev](https://pkg.go.dev/github.com/lousy-agents/coach).
