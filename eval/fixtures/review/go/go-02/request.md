A job whose program never exits hangs the whole run, and one that prints without end fills memory. Give every job a time limit and an output limit. When either is reached, stop the program at once, record which limit it was, and go on with the next job. The process runner and the limit types are in the tree; connect them to the job loop and add `--timeout` and `--max-output`.

Flags of `nightshift run`, given before the jobs file:

- `--timeout DURATION`: time limit of each job, such as `90s`. Default `10m`.
- `--max-output BYTES`: output limit of each job, standard output and standard error together. Default 1048576. Output of exactly the limit is accepted; one byte more is over it. A program over the limit is killed right away, not when its time is up.
- `--journal FILE`: append the end of each job to FILE with the journal that is in the tree. Without the flag, no journal is written.

A limit that is zero, negative or not a number is a mistake in the command line: exit code 2, and no job runs.

How a job ended is one line on stdout, in the order of the jobs, and the `outcome` in its journal line:

| end of the job | stdout | `outcome` |
| --- | --- | --- |
| success | `name: ok` | `ok` |
| the program exits with another code | `name: failed (exit 3)` | `failed` |
| stopped at the time limit | `name: timeout` | `timeout` |
| stopped at the output limit | `name: overrun` | `overrun` |
| the program cannot start | `name: not-started (reason)` | `not-started` |
| the run is cancelled during the job | `name: cancelled` | `cancelled` |

When the run is cancelled (SIGINT or SIGTERM), stop the job that is running at once, record it as cancelled and not as a timeout, and start no other job.

The exit codes stay as they are: 0 when every job succeeded, 1 when a job did not, 2 for a wrong command line or jobs file, 3 when the run was interrupted.
