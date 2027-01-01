Finish the worker.

Objective: jobs survive a worker that dies.

Requirements:

- A claim lasts for the lease time and raises the attempt number.
- A claim whose lease has passed can be taken by another worker. A lease is over at its end time exactly.
- The oldest job is taken first.
- A result from an old attempt is refused with `ErrLost`. The worker that gets it carries on with the next job.
- A failed job is tried again, after the delay that the queue works out, until `MaxAttempts` and then marked dead. A failed job does not end the worker.
- A cancelled context is a shutdown, not a failed job. The job in hand goes back to `waiting` with no error recorded, and the next worker can claim it at once. Its attempt number stays as it is.
- The clock is injected.

Claim, complete and fail exist in the queue; write the worker's loop and its shutdown.

The command is `switchyard work --state FILE --tool PROGRAM`, with these flags:

- `--until-empty`: stop with exit 0 when every job is done or dead, also when some are dead. Without it the worker keeps looking for jobs until it is interrupted.
- `--workers N` (default 1): how many workers run side by side in this process, on the same queue.
- `--lease D` (default 30s), `--max-attempts N` (default 3), `--retry-delay D` (default 1s).
- `--poll D` (default 500ms): how long to wait before looking again when no job can be claimed.

A lease, a number or a poll time that is zero or negative is a wrong command line: exit 2, and nothing changes. (`--retry-delay 0s` is fine.)

SIGINT and SIGTERM shut the worker down: the running conversion is stopped, the job is given back, the state file is saved, and the exit status is 0. An idle worker stops at once too.

The state file is saved when a job is claimed and again when it has a result, so `switchyard list` shows a running job as `claimed`, and a job of a worker that was killed is still there for the next one. The output of `list` stays as it is.
