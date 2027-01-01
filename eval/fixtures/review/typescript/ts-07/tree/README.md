# seedbank

Checks the records of a seed collection.

`node src/commands/main.ts check <folder>` checks every `.json` file in the folder and prints what is wrong, sorted by file name. The last line is a summary:

```text
beet.json record/no-origin the origin is empty
2 records, 1 finding
```

A record looks like this. `viability` is the share of seeds that still grow.

```json
{ "species": "Beta vulgaris", "origin": "Leiden", "viability": 0.85 }
```

| Rule | Meaning |
| --- | --- |
| `record/no-origin` | The origin is empty |
| `record/old` | Less than half of the seeds still grow |

Exit status: 0 when nothing is wrong, 1 when there are findings or the check could not be done, 2 when the command was called wrongly.
