# signpost

Writes the signs of a walking trail.

The signs are in a JSON file:

```json
[{ "post": 7, "to": "Old Mill", "km": 2.5, "way": "left" }]
```

`node src/commands/main.ts write <signs.json> <folder>` writes a text file for each post, such as `post-7.txt`, with a line for each sign on it:

```text
< Old Mill 2.5 km
```

`way` is `left`, `right` or `ahead`, written as `<`, `>` and `^`.

Exit status: 0 when the signs were written, 1 when they were not, 2 when the command was called wrongly.
