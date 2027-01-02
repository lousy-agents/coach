# boxwise

Reads the packing plan of a house move and says what it holds.

A plan is a JSON file:

```json
{ "name": "Elm Street", "boxes": [{ "id": "b1", "room": "kitchen", "action": "move", "items": 12 }] }
```

`action` is `move`, `store`, `donate` or `leave`.

## Commands

- `node src/commands/main.ts rooms <plan.json>` prints the rooms in the plan, one per line.

Exit status: 0 when the command did its work, 1 when it could not, 2 when it was called wrongly.
