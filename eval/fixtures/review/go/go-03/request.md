# Finish the comparison of two winters

The bird group wants to know each spring which species do better or worse than in
an earlier winter. Written so far: winters such as `2025/26`, the comparison of
two sums with a verdict for each species, and the table and the summary for the
output. Nothing calls them yet.

Add `birdcount compare [-least N] [-csv FILE] DIR WINTER WINTER`, the earlier
winter first. Lists from other times of the year don't count.

- Standard output has the table with the columns `Species`, both winters as they
  were given, `Change` and `Trend`. Changes look like `-75%`, `+5%`, `new` or
  `gone`, trends are `decline`, `increase`, `stable` or `too few`.
- After the table come `4 species: 1 decline, 1 increase, 1 stable, 1 too few`,
  `sites visited in both winters: 2` and, if only one winter has some sites,
  `left out: New pond, Old pond`.
- `-least` is the number of birds, normally 10, that a species needs for a verdict
  in one of the winters.
- `-csv FILE` also saves the same table as CSV. If FILE exists, it stays as it
  is, nothing is printed on standard output and the exit code is 1.
- If no site was visited in both winters, the exit code is 1 and the message
  contains `no site was visited in both`.
- Something that isn't a winter, or winters not in order: exit code 2.
- A list that can't be read stops the command as it does for the others.
- Describe the command in the README.
