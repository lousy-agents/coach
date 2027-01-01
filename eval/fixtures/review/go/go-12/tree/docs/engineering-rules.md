# Engineering rules

1. A function's cognitive complexity stays at 15 or below.
2. A function does not change its arguments, unless its name or comment says so.
3. A file is not checked first and used later. Open it and handle the error.
4. Errors are returned or handled, not dropped.
5. Input is validated, and permission is checked, before anything is changed.
6. Whatever is opened is released on every path.
7. State that is shared between goroutines or async calls is protected, and promises are awaited.
