The checker should support `--format json` and `--format lines` (one JSON object per line) next to the text output, so that other tools can read it. Findings come out by file, line and rule in every format.

`--out <file>` writes the report to a file instead of printing it, and leaves an existing file alone unless `--force` is given too. Rules named in `.spellbinder-mute` in the current directory are left out of the report and of the exit status. An unknown format is a wrong call.

The formats, the order, the mute file and the report file are there. Wire them into `check` and update the README.
