# almanac

Keeps a school's book list up to date.

`node src/commands/main.ts list <books.json>` prints the books and the edition that the school uses:

```json
[{ "title": "Tides of the North Sea", "edition": "4.2" }]
```

An index of books on the network knows which editions there are. Its address is in the variable `BOOK_INDEX`. `GET /editions?title=<title>&title=<title>` takes up to 20 titles and answers with an object of lists:

```json
{ "Tides of the North Sea": ["4.2", "10.1", "11.0-draft"] }
```

An edition has a number, a dot and a number. One with a word after it is not published yet.

Exit status: 0 when it worked, 1 when it did not, 2 when the command was called wrongly.
