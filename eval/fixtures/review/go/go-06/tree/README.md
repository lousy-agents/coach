# switchyard

A small queue of image conversions. The queue is kept in memory while a command
runs and written to a state file after every change.

    switchyard add      --state jobs.json photo.png photo.webp
    switchyard list     --state jobs.json
    switchyard run-once --state jobs.json --tool magick

The tool is any program that can be called as `tool <source> <target>`.
`run-once` tries every waiting job one time; a job that fails stays waiting.

Exit status: 0 on success, 1 when something failed, 2 for a wrong command line.
