# airlog

airlog fills the hours of a small radio station with music and remembers what was
on the air.

    airlog DIR songs [WORD...]     songs that contain all words
    airlog DIR plan DATE HOUR      a plan for an hour, such as 2026-05-04 14
    airlog DIR record DATE HOUR    the same plan, which then counts as played
    airlog DIR played FROM TO      how often each song was played on some days

DIR is the folder of the station. Its `songs.csv` has the columns id, title,
artist and length, with lengths such as `3:45`. What was played is in `log/`, with
a folder for each day and a file for each hour.

A plan takes the songs that were not on the air for the longest time. It keeps to
these rules:

- no song again within four hours,
- no artist again within the hour before,
- nothing that is still playing when the next hour begins.

An hour can be recorded only once. To plan it again, delete its file in `log/`.

The exit code is 0 on success, 1 on failure and 2 if the command line is wrong.
