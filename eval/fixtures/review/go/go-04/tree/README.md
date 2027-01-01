# kilnbook

kilnbook follows the pieces of a pottery studio that many people share: whose
bowl is it, is it ready for the kiln, did its owner take it home.

    kilnbook [-studio DIR] -as MEMBER COMMAND [ARGUMENTS]

| Command | What it does |
| --- | --- |
| `add NAME SIZE` | adds a raw piece, with its size in cm as `WIDTHxDEPTHxHEIGHT`, and prints its number |
| `list [all]` | lists your pieces; the staff can list `all` |
| `move NUMBER STAGE` | moves a piece to its next stage |
| `remove NUMBER` | removes a piece, for example a broken one |

A piece goes through the stages raw, bisqued, glazed, finished and collected,
one after the other. Owners move their own pieces to glazed and collected. Only
the staff fires, so only they move pieces to bisqued and finished. They can also
move the pieces of others. Owners can remove a piece as long as it is raw.

The folder DIR is the current one unless given. It needs a file `members.txt`
with a name in each line, and the word `staff` after the name of those who work
there. kilnbook writes everything that happens to `journal.jsonl` beside it and
never changes what is there.

The exit code is 0 on success, 1 on failure, 2 if the command line is wrong and
3 if the member isn't allowed to do it.
