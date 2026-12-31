# quartermaster

Keeps a team's `kit.json` in step with the tools a project uses.

```json
{
  "team": "harbour",
  "tools": [{ "name": "node", "version": "24.1.0", "why": "the web server" }]
}
```

`node src/commands/main.ts sync <folder>` looks for tools in the folder and prints each one with its version. The kit is the file `kit.json` in that folder.

| File | Tools in it |
| --- | --- |
| `.tool-versions` | One on each line: a name, a space, a version. `#` starts a comment |
| `package.json` | Those under `engines` |

Exit status: 0 when it worked, 1 when it did not, 2 when the command was called wrongly.
