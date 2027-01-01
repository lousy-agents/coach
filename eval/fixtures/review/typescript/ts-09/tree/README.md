# cargolist

Works with the cargo lists that ships send to a port. A list is a JSON file:

```json
{ "ship": "Aurora", "items": [{ "code": "0901.21", "goods": "coffee, roasted", "tonnes": 12.5 }] }
```

`tonnes` is exact to the kilogram, so it has three decimals at most. Goods with the same `code` are the same goods.

`node src/commands/main.ts show <list.json>` prints the items of one list:

```text
0901.21 coffee, roasted 12.500 t
```

Exit status: 0 when it worked, 1 when it did not, 2 when the command was called wrongly.
