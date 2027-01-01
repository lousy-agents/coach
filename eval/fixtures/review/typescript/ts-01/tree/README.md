# spellbinder

Checks a glossary for entries that a reader could trip over.

A glossary is a text file with one entry per line, `term: definition`. Blank lines and lines that start with `#` are skipped.

| Rule | Severity | Reports |
| --- | --- | --- |
| `entry/no-definition` | error | A line without a colon, or with nothing after it |
| `entry/duplicate` | error | A term that an earlier line in the same file defined |
| `entry/long-term` | warning | A term of more than 40 characters |

## Use

`node src/commands/main.ts check <glossary>...` prints the findings, one per line.

Exit status: 0 when nothing worse than a warning was found, 1 when an error was found or a file could not be read, 2 when the command was called wrongly.
