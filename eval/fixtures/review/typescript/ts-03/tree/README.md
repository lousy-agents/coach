# trailhead

Lists the trail notes in a folder. A trail note is a Markdown file whose name ends in `.trail.md`.

`node src/commands/main.ts find <folder>...` prints the path of every note, one per line.

Exit status: 0 when every folder was read to the end, 1 when something failed, 2 when the command was called wrongly.
