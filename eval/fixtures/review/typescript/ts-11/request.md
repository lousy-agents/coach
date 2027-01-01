Objective: `almanac outdated <books.json>` tells a school which of its books have a newer edition.

Requirements:

- When the index knows a newer published edition of a book, the command shall print `<title>, <edition> -> <newest>`, in the order of the book list.
- When a book has the newest edition, or the index does not know it, the command shall print nothing for it.
- The command shall ask for at most 20 titles in one request, and for each title once.
- The command shall save the answer beside the book list, as `<books.json>.editions`. While a saved answer is less than 24 hours old and has every title, the command shall not ask the index.
- If the index does not answer or refuses, then the command shall say so, exit 1 and save nothing.

Done so far: `edition.ts`, `batches.ts`, `answers.ts` and `bookIndex.ts`. To do: the service, the command and the README.
