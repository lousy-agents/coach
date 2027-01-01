# noshow-scan

Runs [noshow](../../docs/noshow/spec.md) over one repository for a program that is not written in Go. It takes no
argument. It reads one JSON request on stdin and prints one JSON answer on stdout.

```sh
# macOS: use date -u -v+30S in place of date -u -d '+30 seconds'.
printf '{"schema_version":"1","root":"%s","ignored":[],"deadline":"%s"}' "$PWD" "$(date -u -d '+30 seconds' +%FT%TZ)" |
  go run ./cmd/noshow-scan
```

The request is [`schemas/1/request.schema.json`](./schemas/1/request.schema.json) and the answer
[`schemas/1/response.schema.json`](./schemas/1/response.schema.json). `report` is noshow's report as the library
encodes it, with every admitted file in `facts.files`.

Close stdin after the request: the command reads to its end, and the deadline starts to count only then.

## Ignored files

The command runs no git. Ask git yourself, from `root`, and send each entry of the output as one string of `ignored`:

```sh
git ls-files -z --others --ignored --exclude-standard --directory
```

Run from a folder that git ignores, or one that holds only ignored files, git prints `./`. The command refuses that
entry: there is nothing git keeps to scan. git also does not list what a submodule ignores; ask each submodule too and
put its path before its entries.

Only the listed paths are left out. The command reads no `.gitignore`, exclude file or global excludes file, even when
the list is empty. Two things follow:

- A tracked file that `.gitignore` matches is checked, because git does not list it.
- A file that is not there is not in the list, so noshow cannot excuse a reference to it as ignored. An `@import` of a
  missing file that only a `.gitignore` pattern matches is a blocking finding here, and a warning from the library's
  own `.gitignore` matching.

git prints names as bytes, and JSON holds text. noshow never checks a file whose name is not UTF-8, so a caller may
drop such an entry.

## What it touches

It runs no other program, opens no connection and writes nothing. It takes no configuration or rules from the scanned
repository: noshow reads the repository's files only as the data it checks. It opens no file or folder through a
symbolic link and waits on no named pipe; noshow follows the links that stay inside `root` from their text. On Windows
the check for a link and the open are two steps, so a link put in place between them is followed.

## When it cannot scan

It prints nothing on stdout, and on stderr a cause and a next step, with every control character escaped.

| Exit code | Meaning |
| --- | --- |
| 0 | The answer is on stdout. `report.complete` and `report.notices` say what noshow left unchecked. |
| 1 | No scan: the root cannot be listed, the deadline passed, or the answer could not be written. |
| 2 | The request is refused: not one UTF-8 JSON object of at most 64 MiB, an unknown `schema_version` or field, a field given twice, or a field with a value the schema does not allow, `null` included. |
