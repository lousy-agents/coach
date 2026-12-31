# letterpress

Fills in document templates for mailings.

A template is a JSON document of any shape. `${name}` in a text stands for a value, and `$${name}` is the text `${name}` itself. Values come from a JSON object of texts. These are always there, and a value with the same name in the values file wins over them:

| Name | Value |
| --- | --- |
| `year` | The current year |
| `sender` | `The Print Room` |

## Commands

- `node src/commands/main.ts preview <template.json> <values.json>` prints the document.
- `node src/commands/main.ts build <template.json> <values.json> <folder>` writes the document to the folder and prints the path. The first document in a folder is `document-1.json`, the next `document-2.json`, and none is ever replaced.

Exit status: 0 when it worked, 1 when it did not, 2 when the command was called wrongly.
