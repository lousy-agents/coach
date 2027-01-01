# Commands

Each folder here builds one Go binary. Only one is released: **`coach`**. To install it, see the [project README](../README.md#install).

## Shipped

| Command | What it is |
| --- | --- |
| [`coach`](./coach/) | The Coach CLI. `coach codesignal` reports structural risk in Go and TypeScript code. See the [CLI contract](../docs/cli-codesignal.md). |

## Library backends

These binaries let programs that are not written in Go use Coach's analysis.

| Command | What it is |
| --- | --- |
| [`semantics-json`](./semantics-json/) | A long-running process that reads one JSON request per line on stdin and writes one response per line on stdout. The [Node.js bindings](../js/semantics/README.md) start it for you. |
| [`codesignal-report`](./codesignal-report/) | A batch adapter. It reads newline-delimited JSON on stdin: one scope line, then one line per file with that file's source as base64. It analyzes the files itself and writes one `codesignal` report as JSON on stdout. |
| [`noshow-scan`](./noshow-scan/) | Reads one request on stdin and writes one [noshow](../docs/noshow/spec.md) report on stdout. |
| [`semantics-wasm-smoke`](./semantics-wasm-smoke/) | A proof that the analyzer runs when it is compiled to WebAssembly. |

## Optional platform lab

An optional Docker stack that adds model judgments to a scan. See the [local quickstart](../docs/pilot-local-quickstart.md). You do not need it to use the CLI.

| Command | What it is |
| --- | --- |
| [`coach-api`](./coach-api/) | The HTTP API that accepts scan jobs and serves reports. |
| [`coach-worker`](./coach-worker/) | The worker that claims jobs from the queue and runs scans. |
| [`model-stub`](./model-stub/) | A fake model endpoint that returns canned answers, so the stack runs without model weights. |
| [`platform-smoke`](./platform-smoke/) | An end-to-end check of the stack: submit a scan, wait, and check the report. |

## Development and CI tools

The repository's own checks run these. They are not useful outside this repository.

| Command | What it checks or runs |
| --- | --- |
| [`acceptance-ci-env`](./acceptance-ci-env/) | Runs the Go tests under CI's conditions: non-root, empty `HOME`, and the pinned `git`. |
| [`acceptance-guard-preflight`](./acceptance-guard-preflight/) | Stops acceptance tests from running when real credentials are in the environment. |
| [`acceptance-style-guard`](./acceptance-style-guard/) | Fails if an acceptance test does not use Ginkgo. |
| [`source-layout-guard`](./source-layout-guard/) | Fails if a Go file or identifier is named by position or hash instead of by what it does. |
| [`fakegithub-server`](./fakegithub-server/) | A fake GitHub API for offline tests. |
| [`thinproof-preflight`](./thinproof-preflight/), [`thinproof-runner`](./thinproof-runner/) | Run an offline Docker proof: fake GitHub, file reads, then a scan, with no network. |
