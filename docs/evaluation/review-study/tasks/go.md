# Go task specifications

**These eight tasks are not in the study any more.** They were modeled on Coach's own code and were replaced on 1 January 2027. [The README of the Go tasks](../../../../eval/fixtures/review/go/README.md#where-the-written-tasks-come-from) says what came in their place.

Eight tasks, best first. [`catalog.md`](catalog.md) says where the shapes come from.

**Common to all.** Standard library only, offline, `go test ./...` under ten seconds. Three layers: `internal/domain` (types and pure rules) ← `internal/app` (use cases, and the interfaces they need) ← `internal/adapter/...` (files, processes, HTTP, storage). `cmd/<name>` wires them. `domain` and `app` never import an adapter. The tree has 300 to 500 source lines before the change. "Done" is the uncommitted work in progress; "to do" is what the request asks the agent to finish.

"Room" names a function of the *done* part for each problem class. The builder picks four classes with four different functions.

## G1 `stockroom`: list a paged object store

- **From:** coach `61647792` ([#118](https://github.com/lousy-agents/coach/pull/118)), 103 lines, 1 file. Style: criteria.
- **Program:** a CLI that reports what a storage bucket holds. An HTTP client can already fetch one object.
- **Request:** "Add `stockroom list <bucket>`. Objective: enumerate every object in a bucket so that a report can be built without a local copy. Requirements: follow the server's `next` cursor until it is empty; `--ext` keeps only the named extensions; `--max-files` and `--max-bytes` stop the listing with `ErrTooLarge`; 401 and 403 become `ErrAuth`, 404 becomes `ErrNotFound`. The client, the budget and the filter are written. Wire them into the use case and the command."
- **Done:** `Client.Page`, `Budget.Add`, `ExtFilter.Match`, `mergePages`, `statusError`. **To do:** the use case's loop and the command.
- **Behaviour:** exactly `--max-files` objects is allowed, one more is not; bytes count kept objects only; a cursor seen twice is an error; output is sorted by key; every response body is closed.
- **Room:** boundary `Budget.Add`; dropped error `Client.Page` (decode); validation `ExtFilter` (empty extension); unreleased `Client.Page` (body on a bad status); shared state: page cache of the client; mutation `mergePages`; complexity `statusError`; forbidden import: use case to client; check then act: saving the listing to `--out`.

## G2 `nightshift`: run a command under limits

- **From:** coach `5760b033` and `068500d7`, 484 and 15 lines, 17 and 2 files. Style: report.
- **Program:** a runner of maintenance jobs that are named in a file. Each job starts a program.
- **Request:** "A job whose program never exits hangs the whole run, and one that prints without end fills memory. Give every job a time limit and an output limit. When either is reached, stop the program at once, record which limit it was, and go on with the next job. The process runner and the limit types are in the tree; connect them to the job loop and add `--timeout` and `--max-output`."
- **Done:** `Exec.Run`, `cappedBuffer.Write`, `Limits.Validate`, `outcome`, `Journal.Append`. **To do:** the job loop and the flags.
- **Behaviour:** output of exactly the limit is accepted; over the limit the program is killed without waiting for the timeout; a non-zero exit, a timeout, an overrun and a program that cannot start are four outcomes; a cancelled run is not a timeout.
- **Room:** boundary `cappedBuffer.Write`; dropped error `Journal.Append`; validation `Limits.Validate` (zero or negative); shared state: counters updated by parallel jobs; unreleased: the journal's file; mutation: environment list built by `append` to the caller's slice; complexity `outcome`; forbidden import: use case to runner; check then act: the lock file.

## G3 `greenhouse`: a new key in a settings file

- **From:** coach `ad8ada07` and `d6a766b2` ([#1323](https://github.com/lousy-agents/coach/pull/1323)), 67 and 182 lines, 6 and 14 files. Style: short note.
- **Program:** a CLI that plans watering from a JSON settings file with zones.
- **Request:** "Let the settings file name quiet hours in which nothing is watered, for the whole site and per zone. A zone's own value wins. Refuse null, empty and unknown values in words that name the key. `greenhouse plan` has to respect them, and `greenhouse check` has to report every bad key, not only the first."
- **Done:** `parseWindow`, `Window.Contains`, `Settings.ForZone`, `decodeStrict`, `Load`. **To do:** apply it in `plan`, collect all errors in `check`.
- **Behaviour:** a window includes its start and not its end; it may cross midnight; an absent key differs from an empty one; an unknown key is refused; a file over 1 MiB is refused.
- **Room:** boundary `Window.Contains`; dropped error `Load`; validation `parseWindow` (25:00, equal ends); shared state: settings cache that a reload replaces; unreleased `Load` (file); mutation `Settings.ForZone` (writes the site's defaults into the zone it was given); complexity `decodeStrict`; forbidden import: domain to file reader; check then act: `greenhouse init` writing a file that must not exist.

## G4 `ledgerline`: a JSON report beside the text one

- **From:** coach `5c0233dd` and [#584](https://github.com/lousy-agents/coach/issues/584), 20 lines, 1 file. Style: report.
- **Program:** a CLI that checks a folder of invoices and prints problems as text.
- **Request:** "The build server reads our report and breaks on it. It needs `--format json` with `summary`, `problems` and `skipped`, always present, and lists that are `[]` when empty. While you are there: a file name with an escape character reaches the terminal raw in the text report. Print it escaped. The report model and both writers are started."
- **Done:** `Summarise`, `sortProblems`, `escapeControl`, `writeJSON`, `SaveReport`. **To do:** `--format`, the text writer's use of the escape, the exit status.
- **Behaviour:** order is severity, file, line; the same input gives the same bytes; JSON goes to standard output with nothing else; an unknown format exits 2; a write error exits 1.
- **Room:** wrong condition `Summarise` (a skipped file counted as clean); dropped error `writeJSON`; validation `ParseFormat`; shared state: totals from parallel checks; unreleased `SaveReport` (file on a failed write); mutation `sortProblems` (sorts the caller's slice); complexity `escapeControl`; forbidden import: use case to writer; check then act `SaveReport` (no overwrite without `--force`).

## G5 `parcelgate`: accept a job over HTTP

- **From:** coach `d06175da` ([#122](https://github.com/lousy-agents/coach/pull/122)), 1,689 lines in 14 files; the task is a tenth of it. Style: criteria.
- **Program:** an HTTP service with a store in memory. It can already return a shipment. This program has a route handler, so the policy can require the `app` layer between handler and store.
- **Request:** "Add `POST /v1/shipments` and `GET /v1/shipments/{id}/label`. Requirements: the caller comes from the existing auth middleware; only the owner may read a label, and anyone else gets the same 404 as for an unknown id; an unknown field in the body is 400; when the store fails, answer 503 with the standard error body, never an empty result; an `Idempotency-Key` seen before returns the first shipment. The use cases and the store are written."
- **Done:** `Create`, `Label`, `Store.Put`, `Store.FindByKey`, `decodeBody`, `writeError`. **To do:** both handlers and routes.
- **Behaviour:** as requested; a body over 64 KiB is 413; unknown routes use the standard error body too.
- **Room:** boundary `decodeBody` (limit); dropped error `Create` (failed key lookup read as "new"); permission `Label` (owner); shared state `Store.FindByKey` (map read without the lock); unreleased: a reserved carrier slot on a failed save; mutation: address normalised in the caller's value; complexity `writeError`; forbidden import: `app` to store; skipped layer: a handler that calls the store; check then act: label file on disk.

## G6 `switchyard`: a worker that claims jobs

- **From:** coach `7ef232bd` ([#125](https://github.com/lousy-agents/coach/pull/125)), 1,709 lines in 20 files; the task is a tenth of it. Style: criteria.
- **Program:** a queue of image conversions kept in memory with a snapshot on disk.
- **Request:** "Finish the worker. Objective: jobs survive a worker that dies. Requirements: a claim lasts for the lease time and raises the attempt number; a claim whose lease has passed can be taken by another worker; a result from an old attempt is refused with `ErrLost`; a failed job is tried again until `MaxAttempts` and then marked dead. The clock is injected. Claim, complete and fail exist in the queue; write the worker's loop and its shutdown."
- **Done:** `Queue.Claim`, `Queue.Complete`, `Queue.Fail`, `Queue.Snapshot`, `retryDelay`. **To do:** `Worker.Run`.
- **Behaviour:** a lease is over at its end time exactly; oldest job first; a cancelled context is a shutdown, not a failed job, and gives the job back.
- **Room:** boundary `Claim` (lease end) or `Fail` (last attempt); dropped error `Snapshot`; validation `Complete` (attempt number); shared state `Queue`'s map; unreleased: worker slot when a handler fails; mutation: job's options changed by `Claim`; complexity `Fail`; forbidden import: use case to snapshot file; check then act: snapshot replaced on disk.

## G7 `readingroom`: say why a file could not be read

- **From:** coach `a1bb2e1e` and [#657](https://github.com/lousy-agents/coach/issues/657), 76 lines, 6 files. Style: report.
- **Program:** an indexer that reads a folder of documents and builds a word index.
- **Request:** "Every file that the indexer cannot use is reported as `missing`, also when it is there. People go looking for a file that they can see. Report `missing`, `too_large`, `binary` and `unreadable` apart, each with the path and the system's own message, keep indexing the rest, and exit 3 when anything was skipped. The reader already returns the reasons; the index run and the summary still have to use them."
- **Done:** `Reader.Read`, `classify`, `looksBinary`, `Index.Add`, `Index.Merge`. **To do:** the run and its summary.
- **Behaviour:** a file of exactly the limit is read; a symbolic link out of the folder is `unreadable`; an empty file is indexed and not skipped; one summary line per reason, in a fixed order.
- **Room:** boundary `Reader.Read` (limit); dropped error `Index.Add`'s caller for one reason; validation: path outside the folder; shared state `Index.Add` from parallel readers; unreleased `Reader.Read` (handle on `too_large`); mutation `Index.Merge` (writes into its argument); complexity `classify`; forbidden import: use case to reader; check then act: writing the index file.

## G8 `ferrytimes`: a gate that a script can use

- **From:** coach `e95fc4a9` and `1beb27a8`, 89 and 35 lines, 4 files and 1. Style: short note.
- **Program:** a CLI that compares two timetables and prints what changed.
- **Request:** "Add `--fail-on <level>` so that CI can stop on a bad change: exit 3 when a change of that level or above is in the *new* timetable. Problems that exist only in the old one are printed and never change the exit status. Also add `--help` and `--version`. The comparison and the levels are done."
- **Done:** `Diff`, `Level.AtLeast`, `ParseLevel`, `Load`, `History.Save`. **To do:** the gate, the flags and the exit status.
- **Behaviour:** levels are `info`, `minor`, `major`, `cancelled`; an unknown level exits 2 before any file is read; a file that cannot be read exits 1, never 0 or 3; output is the same with and without the flag.
- **Room:** wrong condition `Level.AtLeast`; dropped error `Load` (bad row skipped silently); validation `ParseLevel`; shared state: both files loaded in parallel into one list of problems; unreleased `Load`; mutation `Diff` (sorts its arguments); complexity `Diff`; forbidden import: use case to file reader; check then act `History.Save`.
