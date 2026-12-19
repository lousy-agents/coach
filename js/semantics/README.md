# @lousy-agents/coach-semantics

Typed Node.js bindings for [`pkg/semantics`](../../pkg/semantics/), the analyzer under the [`coach`](../../README.md) CLI. Give it the content of one Go, TypeScript, or TSX file. It tells you whether the file parses, what it imports, how much it branches, and which risky patterns it contains, such as a function that changes its caller's object or a file existence check that leaves a race.

- **Local.** It runs a bundled Go binary on your machine. It sends nothing over the network and calls no model.
- **Deterministic.** The same bytes give the same result.
- **Same output as Go.** A parity test checks that this package and the Go API give byte-identical results for shared fixtures.

> **Not on npm.** You install this package from a clone of this repository, and building it needs a Go toolchain.

## Requirements

- Node.js 24 or 26.
- Go 1.26.7 or later. `npm install` compiles the Go backend binary.

## Install

Build the package in a clone:

```sh
git clone https://github.com/lousy-agents/coach.git
cd coach/js/semantics
npm install
```

Then add it to your own project by path:

```sh
cd /path/to/your-project
npm install /path/to/coach/js/semantics
```

npm links the package to the clone, so rebuild there (`npm install` in `coach/js/semantics`) after you pull new changes. The package is ESM only.

## Try it

Save this as `try.mjs`. It analyzes the file you name on the command line:

```js
import { readFile } from "node:fs/promises";
import { extname } from "node:path";
import { createAnalyzer, languageForExtension, SemanticsSyntaxError } from "@lousy-agents/coach-semantics";

const path = process.argv[2];
const language = languageForExtension(extname(path));
if (!language) throw new Error(`unsupported file type: ${path}`);

const analyzer = await createAnalyzer();
try {
  const result = await analyzer.analyzeBytes({ path, language, content: await readFile(path) });
  console.log(`${result.path}: ${result.metrics.functions} functions, max nesting ${result.metrics.max_nesting_depth}`);
  for (const f of result.findings ?? []) {
    console.log(`  line ${f.location.start_row + 1}  ${f.kind}  ${f.name}`);
  }
} catch (err) {
  if (err instanceof SemanticsSyntaxError) {
    console.log(`${path} has ${err.partialResult.syntax_errors.length} syntax issue(s)`);
  } else {
    throw err;
  }
} finally {
  analyzer.dispose();
}
```

Give it `settings.ts`:

```ts
import { existsSync, readFileSync } from "node:fs";

export function applyDefaults(opts: { retries?: number }) {
  opts.retries = opts.retries ?? 3;
  return opts;
}

export function loadSettings(path: string) {
  if (existsSync(path)) {
    return readFileSync(path, "utf8");
  }
  return "{}";
}
```

```console
$ node try.mjs settings.ts
settings.ts: 2 functions, max nesting 2
  line 4  mutates_input  applyDefaults:opts
  line 10  toctou_check_then_act  path
```

`applyDefaults` changes the object its caller passed in. `loadSettings` checks that the file exists and then reads it, and another process can remove the file between the two calls. Both of these findings also have `evidence`, `recommendation`, and `confidence` fields. Some other kinds leave those fields out. The [finding table](../../pkg/semantics/README.md#findings) says which.

## What you get back

`analyzeBytes` returns a `Result`. Its fields use the same `snake_case` names as the Go package's JSON: `parse_status`, `syntax_errors`, `imports`, `metrics`, `cognitive_complexity`, `findings`, and, for TypeScript and TSX, `react_components`. Locations are 0-based byte, row, and column spans.

The [`pkg/semantics` README](../../pkg/semantics/README.md#what-a-result-holds) explains each field and each finding kind. The TypeScript types are exported from the package: `Result`, `Finding`, `StructuralMetrics`, `ImportFeature`, and others.

## API

| Export | What it does |
| --- | --- |
| `createAnalyzer(options?)` | Starts an analyzer. `options.languages` limits it to `"go"`, `"typescript"`, or `"tsx"`. `options.maxFileBytes` caps input size, which is 2 MiB by default. Invalid options reject at once. |
| `analyzer.analyzeBytes({ path, language, content, timeoutMs })` | Analyzes one file. `content` is a `string` or `Uint8Array`. `path` is optional. It is copied into the result and never opened. `timeoutMs` is optional and limits how long the analysis can run. When the time runs out, the call fails with `kind: "canceled"`. |
| `createAnalyzerWithBackend(backend, options?)` | Starts an analyzer on a `Backend` that you supply, such as a fake in a test. Most callers use `createAnalyzer`. |
| `analyzer.dispose()` | Releases the analyzer. Call it when you are done, or the backend process keeps Node running. |
| `languageForExtension(ext)` | Maps `.go`, `.ts`, `.mts`, `.cts`, or `.tsx` to a language. Returns `undefined` for other extensions. |
| `SemanticsError` | The error that `analyzeBytes` and `createAnalyzer` throw. Read its `kind`. |
| `SemanticsSyntaxError` | A `SemanticsError` with `kind: "syntax"` and a `partialResult` that holds the syntax issues. |

`SemanticsError.kind` is one of `syntax`, `empty_content`, `unsupported_language`, `file_too_large`, `binary_content`, `parse_failure`, `invalid_options`, `canceled`, `internal`, or `backend_unavailable`. The first six match the Go package's error sentinels.

## How it works

The package starts the `coach-semantics-json` Go binary from its `bin/` directory and exchanges newline-delimited JSON with it over stdin and stdout. All analyzers in one Node process share one backend process. It stops when the last analyzer is disposed. If the binary is missing because the build did not run, calls fail with `kind: "backend_unavailable"`.

## Stability

Coach is experimental and stays on 0.x. The result field names follow the Go package's frozen JSON names. The rest of this API can change between releases, and the `version` in this package's `package.json` does not follow Coach releases. To know what you built, record the Coach tag or commit of your clone.

## Learn more

- [`pkg/semantics`](../../pkg/semantics/README.md): the Go analyzer, its findings, and their limits.
- [The `coach` CLI](../../README.md): ranked findings for a whole repository or a diff.
