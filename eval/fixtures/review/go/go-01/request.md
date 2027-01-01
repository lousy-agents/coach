Add `stockroom list <bucket>`.

Objective: enumerate every object in a bucket so that a report can be built without a local copy.

Requirements:

- Follow the server's `next` cursor until it is empty. A cursor that the server sends a second time is an error.
- `--ext` keeps only the named extensions. It takes a comma-separated list, with or without the dot, in any case: `--ext go,.md`. Without it, every object is kept.
- `--max-files N` and `--max-bytes N` stop the listing with `ErrTooLarge`, without asking for more pages. Exactly N is allowed, one more is not. Only objects that `--ext` keeps count, for both limits. 0, the default, means no limit.
- 401 and 403 become `ErrAuth`, 404 becomes `ErrNotFound`, whichever page they come on.
- Close every response body.

Output: one line per object on stdout, `<size in bytes><TAB><key>`, sorted by key (byte order), and nothing else. An empty listing prints nothing and succeeds. If the listing fails, print nothing on stdout and a message on stderr.

Exit codes: 0 success; 2 for a mistake in the command line (no bucket, more than one, a negative limit, an empty extension in the list), before any request is sent; 3 for `ErrNotFound`; 4 for `ErrAuth`; 5 for `ErrTooLarge`; 1 for everything else.

The server comes from `--server` or `STOCKROOM_URL` and the token from `STOCKROOM_TOKEN`, as for `fetch`. Flags may stand before or after the bucket.

The client, the budget and the filter are written. Wire them into the use case and the command.
