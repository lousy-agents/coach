# Finish the shopping list

The cook orders once for the whole week and wants a list that respects what is in
the pantry, how long it keeps and how the shop packs it. Written so far: reading
`pantry.txt` and `packs.txt`, using up the stock day by day, counting packs, and
the lines of the list. No command joins them.

Add `canteen shop DIR FROM TO` for the menu between two dates, both included.

- It prints a line for each thing to buy, with the day on which it is first
  needed. What is sold in packs looks like the first line, the rest like the
  second:

      2 x 5 kg carrots (7.5 kg by Mon 2026-05-04)
      1.5 l milk (by Tue 2026-05-05)

- If nothing has to be bought, there is `nothing to buy` instead.
- Then it prints a line for everything in the pantry that is left after these
  meals and expires before the day TO: `not used: 500 ml milk until 2026-05-04`.
- Both files may be missing: then the pantry is empty, or nothing is in packs. A
  mistake in one of them is exit code 1, and the message has the name of the file
  and the number of the line. Nothing is printed on standard output then.
- Dates that can't be read or are in the wrong order are exit code 2, as for
  `menu`, and so is a wrong number of arguments.
- It changes no file. Describe the command and the two files in the README.
