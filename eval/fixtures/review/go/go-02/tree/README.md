# tidebook

tidebook answers questions about the tide from a folder of tide tables: when is
high water, how high is the water at some moment, what were the extremes.

    tidebook [-tables DIR] COMMAND [ARGUMENTS]

| Command | What it prints |
| --- | --- |
| `harbours` | the harbours that have a table, with the days it covers |
| `day HARBOUR DATE` | high and low waters of one day |
| `height HARBOUR DATE TIME` | the height of the water and whether it rises or falls |
| `extremes HARBOUR FROM TO` | the highest and the lowest water between two days |

Dates are written as `2026-03-01`, times as `14:05`. `-tables` is `tables` in the
current folder unless given.

Each harbour has a file that ends in `.tide`, also in subfolders. The file name
without the ending is the name for the commands. All tables use the same clock.

    # from the yearbook of the harbour office
    name: Port Haliguen
    2026-03-01 04:12 H 5.10
    2026-03-01 10:20 L 1.02

Heights are metres above chart datum. Between the listed moments the height
follows a cosine curve.

The exit code is 0 on success, 1 on failure and 2 if the call is wrong.
