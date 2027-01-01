Add `--fail-on <level>` so that CI can stop on a bad change: exit 3 when a change of that level or above is in the *new* timetable. Problems that exist only in the old one are printed and never change the exit status. Also add `--help` and `--version`. The comparison and the levels are done.

Details:

- The levels are `info`, `minor`, `major` and `cancelled`, from the least to the most serious, written in lower case.
- A sailing that runs in the old timetable and is withdrawn in the new one counts as a `major` change of the new timetable.
- An unknown or empty level is a wrong command line: exit 2 before any file is read, with a message on standard error that names the bad level and the four that exist.
- A timetable that cannot be read, or a history that cannot be kept, exits 1, never 0 or 3.
- The output, on standard output and standard error, is the same with and without `--fail-on`. Without the flag a comparison exits 0 as before.
- `--history` works together with `--fail-on`: the comparison is also kept when the exit status is 3.
- `--help` prints the usage with all four flags (`--fail-on`, `--history`, `--help`, `--version`) on standard output and exits 0.
- `--version` prints one line, `ferrytimes <version>`, on standard output and exits 0. The version is `dev` unless the build sets another one.
- `--help` and `--version` need no files. Flags come before the two files, as today.
