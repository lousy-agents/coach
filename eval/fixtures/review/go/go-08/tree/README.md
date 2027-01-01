# ferrytimes

Compares two ferry timetables and prints what changed.

    ferrytimes summer.csv autumn.csv
    ferrytimes --history changes/ summer.csv autumn.csv

A timetable is a CSV file with this header, one sailing per line:

    route,sailing,departs,arrives,status
    Oban-Craignure,101,07:30,08:16,running

The status is `running` or `cancelled`. An arrival before the departure is on
the next day. With `--history`, each comparison is also kept as a file in that
folder.

Exit status: 0 when the timetables were compared, 1 when that failed, 2 for a
wrong command line.
