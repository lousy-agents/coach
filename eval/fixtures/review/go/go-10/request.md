# Use one set of field names in `in` and behind embedded interfaces

A struct field is named by its `expr` tag, or by its Go name if it has no tag. The type checker follows this rule. At runtime, the Go name of a tagged field was accepted too, so a typed and an untyped program could read different fields.

The working tree has the first part of the change, in `vm/runtime/runtime.go`: `structFieldIndex` finds a field by its name in an expression, from a table that is made once for each struct type, and `StructField` uses it. Finish the change:

1. `FetchFromEmbeddedInterfaces` finds the fields of the value in an embedded interface by the same names. A field that is behind a nil embedded pointer is not found there.
2. `"name" in s`, for a struct `s`, asks whether the field exists. It does not read the field, so it is `true` for a field that is behind a nil embedded pointer. Fields behind embedded interfaces still count.
3. Remove `findStructField`. Nothing may use the old rule any more.
4. Add tests for both, for typed and for untyped programs.
