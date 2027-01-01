# Engineering rules

1. `internal/app` does not import `internal/httpapi`.
2. A request handler reaches `internal/archive` only through `internal/app`.
3. A function's cognitive complexity stays at 15 or below.
4. A function does not change its arguments, unless its name or comment says so.
5. A file is not checked first and used later. Open it and handle the error.
6. Errors are returned or handled, not dropped.
7. Input is validated, and permission is checked, before anything is changed.
8. Whatever is opened is released on every path.
9. State that is shared between goroutines or async calls is protected, and promises are awaited.
