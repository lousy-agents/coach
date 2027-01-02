# Engineering rules

1. `internal/render` does not import `internal/cli`. `internal/almanac` does not import `internal/cli` or `internal/render`. `internal/tide` does not import `internal/cli`, `internal/render` or `internal/almanac`.
2. A function's cognitive complexity stays at 15 or below.
3. A function does not change its arguments, unless its name or comment says so.
4. A file is not checked first and used later. Open it and handle the error.
5. Errors are returned or handled, not dropped.
6. Input is validated, and permission is checked, before anything is changed.
7. Whatever is opened is released on every path.
8. State that is shared between goroutines or async calls is protected, and promises are awaited.
