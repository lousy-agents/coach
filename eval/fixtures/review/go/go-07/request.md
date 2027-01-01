Every file that the indexer cannot use is reported as `missing`, also when it is there. People go looking for a file that they can see.

Report `missing`, `too_large`, `binary` and `unreadable` apart, each with the path and the system's own message, keep indexing the rest, and exit 3 when anything was skipped. The reader already returns the reasons; the index run and the summary still have to use them.

What `readingroom index` prints on standard output:

1. One line for each skipped file, sorted by path: `<reason>: <path>: <message>`. The path is relative to the folder. For a file that the reader refuses itself (too large, binary) the message is the reader's.
2. `indexed <n> files, <n> words`, as today.
3. One summary line per reason, always all four and always in this order, also when the number is 0:

```
skipped missing: 1
skipped too_large: 0
skipped binary: 2
skipped unreadable: 0
```

Details:

- A file of exactly the `--max-bytes` limit is read.
- A symbolic link that leads out of the folder is `unreadable`, and so is a name such as `../b.txt`. A link to a file that does not exist is `missing`.
- An empty file is indexed and not skipped.
- The index is saved also when files were skipped, even if nothing could be indexed.
- `app.ReadLimit` is for the settings file, which comes later. Leave it unused for now.
- Exit status: 0 when nothing was skipped, 3 when the index was saved and something was skipped. 1 stays for a run that failed, such as a folder that cannot be opened or an index that cannot be saved, and 2 for a wrong command line.
