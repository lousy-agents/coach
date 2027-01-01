# potluck

Sets up a shared dinner from one file.

```json
{ "title": "Harvest Supper", "date": "2026-10-03", "dishes": ["soup", "bread"] }
```

`node src/commands/main.ts setup <event.json>` does three steps, in this order, in the current directory:

1. **folder**: makes a folder named after the event, such as `harvest-supper`.
2. **menu**: writes `menu.md` in it, with one line per dish.
3. **sheet**: opens a sign-up sheet at the service that `POTLUCK_SHEETS` names, and keeps its ID in `sheet.txt`.

A step whose result is already there is not done again, so setup can be repeated.

Exit status: 0 when the event is set up, 1 when a step failed, 2 when the command was called wrongly.

## Conventions

Every command that changes something can be tried first. A dry run changes nothing, here or at a service. It prints one line per step in the order of a real run, `would <do> <target>` for a step that is still to do, with ` at <host>` after it when it is done at a service, and `unchanged <target>` for one that is done, and it ends with status 0. It needs the same settings as a real run.
