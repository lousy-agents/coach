`quartermaster sync` should update the `kit.json` in the folder in place. Today it only prints the tools from `.tool-versions`.

Acceptance criteria:

- When a tool is missing from `kit.json`, the command shall add it after the existing ones.
- Entries that are already there shall keep their order, their version and any extra fields. So shall the other fields of the file.
- Names shall be compared without case, so `Node` and `node` are one tool.
- When nothing is missing, the command shall not write the file.
- If `kit.json` is not valid, then the command shall say so, exit 1 and leave the file alone.
- The command shall look in every file that the README lists, and print one line that says what it did.

Detection, merging, saving and the wording are written (`projectFiles.ts`, `kit.ts`, `kitFile.ts`, `words.ts`). The service and the command still have to use them.
