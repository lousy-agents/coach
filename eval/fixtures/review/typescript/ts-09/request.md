Please add `cargolist merge <folder>`. The port office gets a list from each ship and wants one overview: a line for each kind of goods, with the weight of all ships together and the ships that carry it, sorted by code. Like this:

```text
0805.10 oranges 3.000 t (Aurora)
0901.21 coffee, roasted 14.500 t (Aurora, Borealis)
```

The lists that went into the overview then move to `merged/` in the same folder, so the next run starts fresh. If one of the lists is wrong, nothing should be printed or moved, and the same goes for a list whose name is already in `merged/`.

I already have the adding up (`totals.ts`) and the reading and moving (`inbox.ts`). What's missing is the service, the command and a word in the README.
