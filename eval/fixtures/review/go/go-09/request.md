# Make `uniq` quick for numbers

`uniq` compares every value with every value it has kept, so `uniq(1..999999)` takes hours. Strings already have an index, and numbers do not.

The working tree has the first part of the change: `builtin/utils.go` has `uniqIndex`, which finds strings and numbers that are equal under `runtime.Equal`, and `containsEqual`, which scans a list. Nothing uses them yet. Finish the change:

1. In the `uniq` builtin, keep scanning while fewer than 16 values have been kept. From then on, use a `uniqIndex` of the kept values.
2. Remove the index that `uniq` has for strings only.
3. The result of `uniq` stays the same for every list: the first of the values that are equal under `runtime.Equal` is kept, in the order of the list.
4. Add tests, with lists that mix integers, floats, strings and other values, and that are long enough to use the index.
