# readingroom

Builds a word index of a folder of documents and searches it.

    readingroom index  --out index.json docs
    readingroom index  --out index.json docs minutes/2026-01.txt letters/smith.txt
    readingroom search --index index.json ferry harbour

`index` reads every file below the folder, or only the named ones. Names are
relative to the folder. `search` prints the documents that hold all the words.

Exit status: 0 on success, 1 when the command failed, 2 for a wrong command line.
