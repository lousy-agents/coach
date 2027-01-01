# foghorn

Turns the readings of a harbour's sensors into alerts.

`node src/commands/main.ts report <folder>` reads `readings.json` in the folder and prints an alert for each reading that breaks a rule:

```text
alarm wind/gale north pier: 24.1 m/s
```

| Rule | Broken by | Level |
| --- | --- | --- |
| `fog/dense` | A view under 200 m | `alarm` |
| `wind/gale` | Wind of 17.2 m/s or more | `alarm` |
| `tide/low` | Water under 1.5 m | `notice` |

A folder with a file `.quiet` is quiet: `report` prints nothing for it.

Exit status: 0 without alarms, 1 with an alarm or when the report could not be made, 2 when the command was called wrongly.
