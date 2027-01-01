# tidewater

Prints notices about closed harbours for a harbour office.

`node src/commands/main.ts notice <closures.json>` reads a list of closures and prints one line for each, the earliest first:

```json
[{ "harbour": "NLRTM", "from": "2026-11-02T06:00:00Z", "reason": "storm" }]
```

`from` has a date, a time and an offset, or `Z` for UTC.

## Settings

`tidewater.json` in the current directory is optional. An unknown setting, or one with a value that is not valid, is an error.

| Setting | Meaning | Default |
| --- | --- | --- |
| `office` | The name at the start of each notice | `Harbour office` |

A harbour code is five capital letters or digits, the first two of them letters. Where a harbour is chosen, `*` stands for every harbour.

Exit status: 0 when the notices were printed, 1 when a file is missing or wrong, 2 when the command was called wrongly.
