# Let `expr.AsKind` convert numbers to every numeric kind

`expr.AsKind(reflect.Int)`, `Int64` and `Float64` accept any number and convert it. The other numeric kinds refuse every number of another type, so `expr.Compile("1", expr.AsKind(reflect.Int32))` fails.

The working tree has the first part of the change: `ToKind` in `vm/runtime/runtime.go` converts a number to a numeric kind. Nothing uses it yet. Finish the change, for `Int8`, `Int16`, `Int32`, `Uint`, `Uint8`, `Uint16`, `Uint32`, `Uint64`, `Uintptr` and `Float32`:

1. The checker accepts any number for these kinds, and a value that has the kind already. Anything else whose type is known stays an error: `expected int32, but got string`.
2. The compiled program converts its result with `ToKind`. Use `OpCast`, whose arguments 0 to 3 are taken: an argument of `vm.CastKind` plus the kind stands for a conversion to that kind, and `CastKind` is 4.
3. A result that does not fit in the kind, or that turns out not to be a number, is an error when the program runs. A `nil` result stays `nil`.
4. Add tests.
