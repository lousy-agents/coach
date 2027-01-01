Add `cellar import <file.csv>`. A delivery note has the columns `sku,name,vintage,count`. Add its counts to the stock and add wines that are new. A row that is wrong is reported with its line number and nothing at all is imported. `--dry-run` prints what would change and writes nothing. The reader, the merge and the stock file are done.

Some details:

- The call is `cellar [--file cellar.json] import [--dry-run] <file.csv>`.
- On success it prints one line for each wine that changes, ordered by SKU: `RED-0001: 4 -> 10`. A new wine starts from 0. `--dry-run` prints the same lines.
- An empty vintage is stored as `NV`. The same SKU twice in one note adds up, and is one line in the output.
- A shelf holds at most its limit. Filling it up to exactly the limit is fine; a row that goes over it is a wrong row, and so is one for a shelf we do not have, whose count is not a whole number from 1 to 9999, or whose name or vintage differs from the wine we already have under that SKU.
- A wrong row is reported on stderr with `line N`, where N is the line in the file and the header is line 1. The exit code is then 1, and the stock file stays byte for byte as it was.
- A note that cannot be read, because the file is missing or its columns are not the four above, exits 2 and changes nothing either.
- Before a real import replaces the stock file, keep the day's backup of it. If the day already has one, leave that one and carry on.
