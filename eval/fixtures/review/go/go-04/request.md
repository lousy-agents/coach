The build server reads our report and breaks on it. It needs `--format json` with `summary`, `problems` and `skipped`, always present, and lists that are `[]` when empty. While you are there: a file name with an escape character reaches the terminal raw in the text report. Print it escaped. The report model and both writers are started.

Details:

- `ledgerline --format json FOLDER` writes one JSON object to standard output and nothing else there. `--format text` is the default and writes the text report. Any other value, also an empty one or `JSON`, is a wrong command line: exit 2, nothing on standard output, a message on standard error, and no file saved.
- The object looks like this:

      {
        "summary": {"invoices": 2, "errors": 1, "warnings": 0, "skipped": 1},
        "problems": [{"severity": "error", "file": "a.inv", "line": 3, "rule": "total", "message": "..."}],
        "skipped": [{"file": "notes.txt", "reason": "..."}]
      }

  `line` is always there and is 0 for a problem with the whole file. White space does not matter. File names in the JSON are the real names, with the escapes of JSON only.
- In both formats, problems are ordered by severity (errors before warnings), then file, then line. Skipped files are ordered by name. The same input gives the same bytes.
- In the text report, control characters are printed as Go escapes: the escape character becomes `\x1b` and a line break in a name becomes `\n`. This goes for every place where a file name can turn up, also inside a message. Other text stays as it is.
- `--save FILE` keeps the report in the format that was chosen, with the same bytes as on standard output.
- The exit status is the same for both formats: 0 if there are no errors (warnings and skipped files are fine), 3 if there are errors, 2 for a wrong command line, 1 if the work could not be done. A report that cannot be written to standard output or saved counts as that, so it exits 1 with a message on standard error, also if the invoices have errors.
