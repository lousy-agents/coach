# semantics

`semantics` reads one Go, TypeScript, or TSX file as raw bytes and returns structural facts about it: whether it parses, what it imports, how much it branches, and which risky patterns it contains. It is the analysis engine under the [`coach`](../../README.md) CLI, and you can use it on its own.

- **Bytes in, facts out.** You pass the content. It opens no files, runs no Git, and calls no network or model.
- **Deterministic.** The same bytes give the same `Result`.
- **Pure Go.** Parsing uses [`gotreesitter`](https://github.com/odvcencio/gotreesitter), a Go port of Tree-sitter. You do not need CGO or a C toolchain, and the package builds for `GOOS=js GOARCH=wasm`.
- **Safe to share.** One `*Analyzer` can serve many goroutines.

## Install

You need Go 1.26.7 or later. In your Go module, run:

```sh
go get github.com/lousy-agents/coach/pkg/semantics@latest
```

To start from an empty folder, create a module first:

```sh
mkdir try-semantics && cd try-semantics
go mod init example.com/try-semantics
go get github.com/lousy-agents/coach/pkg/semantics@latest
```

## Try it

In that module, save this as `main.go`. It analyzes the file you name on the command line:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/pkg/semantics"
)

func main() {
	path := os.Args[1]
	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	lang, ok := semantics.LanguageForExtension(filepath.Ext(path))
	if !ok {
		log.Fatalf("unsupported file type: %s", path)
	}

	analyzer, err := semantics.NewAnalyzer(semantics.AnalyzerOptions{})
	if err != nil {
		log.Fatal(err)
	}
	result, err := analyzer.AnalyzeBytes(context.Background(), semantics.FileInput{
		Path:     path,
		Language: lang,
		Content:  content,
	})
	if errors.Is(err, semantics.ErrSyntax) {
		fmt.Printf("%s has %d syntax issue(s)\n", path, len(result.SyntaxErrors))
		return
	}
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s: %d functions, max nesting %d\n", result.Path, result.Metrics.Functions, result.Metrics.MaxNestingDepth)
	for _, f := range result.Findings {
		fmt.Printf("  line %d  %s  %s\n", f.Location.StartRow+1, f.Kind, f.Name)
	}
}
```

Give it a file with two common problems. Save this as `testdata/cache.go`. The `testdata` folder keeps it out of your `main` package, because Go does not build two packages from one folder:

```go
package cache

import "os"

type Entry struct{ Hits int }

func Touch(e *Entry) {
	e.Hits++
}

func Load(path string) ([]byte, error) {
	if _, err := os.Stat(path); err == nil {
		return os.ReadFile(path)
	}
	return nil, nil
}
```

```console
$ go run . testdata/cache.go
testdata/cache.go: 2 functions, max nesting 2
  line 8  mutates_input  Touch:e
  line 13  toctou_check_then_act  path
```

`Touch` changes its caller's value through a pointer, and nothing in its signature says so. `Load` checks that the file exists and then reads it, and another process can remove the file between those two steps. Both of these findings also carry `Evidence`, a `Recommendation`, and a `Confidence`:

```json
{
  "kind": "toctou_check_then_act",
  "name": "path",
  "confidence": "medium",
  "evidence": "os.Stat(path) ... os.ReadFile(path)",
  "recommendation": "Don't gate a filesystem operation behind an os.Stat/os.Lstat check on the same path -- the file can be created, removed, or replaced between the check and the act (CWE-367/TOCTOU). Call the operation directly and handle its fs.ErrNotExist (or equivalent) error instead ..."
}
```

## What a `Result` holds

`Result` marshals to JSON with stable `snake_case` field names, so you can store it or send it to another process.

| Field | What it holds |
| --- | --- |
| `parse_status` | `ok` or `syntax_errors`. |
| `syntax_errors` | The location of each `ERROR` or `MISSING` node when the file does not parse. |
| `imports` | Each import path, its alias if any, and its location. |
| `metrics` | Counts of `if`, `for`, `switch`, type switches, `select`, functions, and methods, plus maximum nesting depth and the file's maximum and total cognitive complexity. |
| `cognitive_complexity` | A cognitive complexity score for each function, method, closure, and arrow function. |
| `findings` | The patterns in the next table. |
| `react_components` | TypeScript and TSX only: each React component's `useState` bindings, callbacks that update several of them together, branches that render different panels, and imperative DOM calls. |

Every location is a 0-based byte, row, and column span.

### Findings

| `kind` | Languages | What it flags |
| --- | --- | --- |
| `mutates_input` | Go, TS, TSX | A function writes through its own parameter (a pointer, map, or slice in Go; a property, index, or mutating method call in TS), so the caller's value changes as a side effect. |
| `toctou_check_then_act` | Go, TS, TSX | A filesystem existence check guards an operation on the same path, which leaves a race window ([CWE-367](https://cwe.mitre.org/data/definitions/367.html)). |
| `tight_coupling` | Go, TS, TSX | A constructor creates its own dependencies instead of receiving them. In Go, a `NewX` function that reads the environment, opens files, dials the network, or opens a database itself. In TS, a class constructor that assigns `this.x = new Y()`. |
| `constructor_func` | Go | A constructor-like function, such as `NewX`. |
| `pointer_return` | Go | A function that returns a pointer. |

`mutates_input` and `toctou_check_then_act` findings set `Evidence`, `Recommendation`, and `Confidence`. A Go `tight_coupling` finding sets `Evidence` and `Recommendation` but not `Confidence`. The TypeScript `tight_coupling` finding and the Go `constructor_func` and `pointer_return` findings leave all three empty.

`constructor_func` and `pointer_return` are facts, not problems. `coach codesignal` does not report them one by one. When one file has two or more findings of the same kind, it reports one `low` signal for the file, `structure.constructor_density` or `structure.pointer_return_density`. The released CLI has no flag or policy key that changes this threshold.

The detectors read one file's syntax. They do not track a value copied to another variable or passed through another call, so they miss some cases on purpose rather than guess. In Go, `toctou_check_then_act` also misses a renamed `os`, `errors`, or `fs` import. The Go `tight_coupling` detector does follow a renamed import, because it matches calls by import path. The [package doc](./doc.go) lists the forms that `mutates_input` and `toctou_check_then_act` do not catch.

## Errors

`AnalyzeBytes` returns one of these sentinels. Check them with `errors.Is`.

| Error | Meaning | Is `Result` set? |
| --- | --- | --- |
| `ErrSyntax` | The file has syntax errors. Use `errors.As` with `*SyntaxError` to get the issues. | Yes. Partial: `path`, `language`, `parse_status`, and `syntax_errors` only. |
| `ErrEmptyContent` | `Content` is empty. | No |
| `ErrUnsupportedLanguage` | The language is not Go, TypeScript, or TSX, or it is not in `AnalyzerOptions.Languages`. | No |
| `ErrFileTooLarge` | `Content` is larger than `MaxFileBytes` (2 MiB by default). | No |
| `ErrBinaryContent` | `Content` looks binary: it holds a NUL byte. TypeScript and TSX may hold NUL bytes inside strings, templates, regular expressions, comments, and JSX text. They are still refused when a NUL is anywhere else, when the content is not UTF-8, or when it holds more than 1024 NUL bytes. | No |
| `ErrParseFailure` | Tree-sitter produced no tree. | No |

A canceled `context.Context` also returns a nil `Result` and the context's error.

## Options

```go
semantics.NewAnalyzer(semantics.AnalyzerOptions{
	Languages:    []semantics.Language{semantics.LanguageGo}, // empty means all three
	MaxFileBytes: 512 << 10,                                  // 0 means the 2 MiB default
})
```

`FileInput.Path` is a label only. The analyzer copies it into `Result.Path` and never opens it. You choose the language with `FileInput.Language`. The analyzer does not guess it from the path. `LanguageForExtension` is a helper that maps `.go`, `.ts`, `.mts`, `.cts`, and `.tsx` for you.

## Use from Node.js

[`js/semantics`](../../js/semantics/) gives you the same analyzer from TypeScript or JavaScript. A parity test checks that its output matches this package byte for byte.

## Stability

Coach is experimental and stays on 0.x. A golden-file test locks the JSON field names of `Result` and its nested types. The `Err*` sentinels and `*SyntaxError` are also stable. Other exported API, and the set of findings each detector reports, can change between releases. Pin a [release tag](https://github.com/lousy-agents/coach/releases).

## Learn more

- `go doc github.com/lousy-agents/coach/pkg/semantics` for the full API.
- [The `coach` CLI](../../README.md), which ranks these findings for a whole repository or a diff.
- [All Go packages in this repository](../README.md).
