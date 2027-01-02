**What happens:** `seedbank check` stops with an error when one record cannot be read, for example because it is over 64 KiB, is not JSON or has no read permission. It prints nothing then, so one bad file hides every other result.

**What should happen:** report such a file as a finding with the rule `record/unreadable` and the reason, go on with the others, and exit 1 at the end. The summary counts it as a record:

```text
beet.json record/unreadable it is over 64 KiB
```

Findings stay sorted by file name, whichever file is read first. A failure that is not about one file, such as a folder that does not exist, still ends the check, with one line on stderr that names the folder.

While you are there: read at most eight files at once, and let only one check run in a folder at a time.

**Where it stands:** `parseRecord`, `recordText`, `whyUnreadable`, `mapLimit`, `inTurn` and `stopped` are ready. The check itself still has to be rewritten to use them, and the new rule belongs in the README.
