# Finish the stocktake

Twice a year somebody counts the copies on our shelf and writes the result into
a spreadsheet. The librarian wants to compare that with choirlib and to correct
the library. Reading the sheet, comparing, the report, correcting and the backup
of the library file are written. The command is missing.

Add `choirlib stocktake [-apply] FILE`. FILE is a CSV file with the columns
`piece` and `counted`; `-` means standard input.

- The report goes to standard output. Pieces that differ are in a table under
  `No  Title  Expected  Counted  Difference`, with differences like `-2` and `+1`.
  Then follow a line such as `pieces counted: 3, copies missing: 2, extra: 1`
  and, if pieces were left out, `not counted: P002 P004`.
- Without `-apply` nothing is changed. The exit code is 0 if the shelf matches
  and 3 if it doesn't, and then standard error says so and mentions `-apply`.
- With `-apply` every counted piece gets the copies on the shelf plus those that
  are lent. The old version of the file is kept beside it: `lib.json` becomes
  `lib-2026-01-10.json` with the day of `-today`. After the report comes the line
  `library corrected, old version: lib-2026-01-10.json`, and the exit code is 0.
- With `-apply` and no differences there is no backup and no such line.
- An unknown piece or a bad row stops everything with exit code 1, and the
  library stays as it is. A missing FILE argument is exit code 2.
- Describe the command in the README.
