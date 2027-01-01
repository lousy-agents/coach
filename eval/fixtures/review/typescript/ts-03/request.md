`trailhead find` has to be safe on any folder.

Acceptance criteria:

- When `--skip <name,...>` names a folder, the walk shall not enter folders of that name at any depth.
- The command shall examine at most `--max-entries <n>` entries over all the folders it was given (100,000 when the option is absent, which is also the most it accepts). Every file and folder in a listing counts, not only notes. When there are more, it shall print the notes it found and say on standard error that it stopped.
- If a folder inside a given folder cannot be listed, then the command shall say which on standard error and go on with the rest.
- In both of those cases the exit status shall be 1. A value that is not valid is a wrong call.
- The notes shall be printed in the same order on every machine.

The bounded listing, the skip list, the joined result and the notices are written. The walk itself and the options are not.
