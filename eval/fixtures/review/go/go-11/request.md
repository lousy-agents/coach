# Check the memory budget before `toJSON`, `string` and `flatten`

A program has a memory budget (`vm.VM.MemoryBudget`). `toJSON`, `string` and `flatten` build their whole result first and are charged for it afterwards. An array can hold the same array twice, and that one too, so a few dozen small arrays stand for 2^40 values, and these three walk them all.

The working tree has the first part of the change: `checkSize` in `builtin/size.go` counts the least number of bytes that an encoder writes for a value, and stops with `budget.ErrExceeded` once the count is over a limit. Nothing uses it yet. Finish the change:

1. `toJSON` and `string` check the value against the remaining budget before they encode it: `sizeJSON` for `toJSON`, `sizePrint` for `string`. `string` is also charged for its result, by `budget.StringGrowth`.
2. `flatten` first counts the arrays and values it would visit, stops with `budget.ErrExceeded` once there are more than the remaining budget, and then builds the result in one slice of the right size. It is charged for the number of values it returns, as today. It still refuses arrays that are nested deeper than `MaxDepth`.
3. A result that fits in the budget stays the same as before.
4. Add tests with arrays that hold another array twice, many levels deep.
