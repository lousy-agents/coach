# choirlib

choirlib keeps the music library of a choir: which pieces it owns, how many
copies of each, and which singer has copies at home.

    choirlib [-data FILE] [-today DATE] COMMAND [ARGUMENTS]

The library is one JSON file, `choir-library.json` in the current folder unless
`-data` names another one. Dates are written as `2026-03-31`. `-today` replaces
today's date, for example to see what will be overdue next week.

| Command | What it does |
| --- | --- |
| `add -title T -composer C -copies N` | adds a piece and prints its number |
| `list [WORDS]` | lists all pieces, or those that contain every word |
| `lend PIECE SINGER N` | lends copies for 60 days |
| `return PIECE SINGER` | takes back all copies that the singer has of the piece |
| `loans [-overdue] [SINGER]` | lists what is lent, to everybody or to one singer, or only what should have come back before today |

Several people can use the same file
from different computers: each change waits up to five seconds for its turn.

The exit code is 0 on success, 1 if something went wrong and 2 if the command
was not understood.
