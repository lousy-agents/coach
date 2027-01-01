# racebook

racebook makes the results of a road race from the reads of the timing chips.

    racebook results [-category M40] DIR   who finished, in order of time
    racebook winners DIR                   the first three of each category
    racebook runner DIR BIB                times and pace of one runner at each gate
    racebook missing DIR                   runners without a finish or with gaps

DIR is the folder of the race:

- `runners.csv` has the columns bib, name, club and category. A category is `W`
  or `M`, mostly with an age, as in `W45`.
- `course.txt` has a line for each gate in order, with its distance in km, the
  file with its reads and a name. The first is the start, the last the finish:

      0       start.txt  Start
      21.0975 half.txt   Halfway
      42.195  finish.txt Finish

- The files of the gates have a line for each read, with bib and time of day:
  `117 09:30:02.4`. Lines need not be in order, and there are many reads of a chip
  that rests near a gate.

The time of a runner begins with the last read at the start. At the other gates
the first read counts. Runners with the same time share a place. Times are
printed in full seconds, and a begun second counts.

The exit code is 0 on success, 1 on failure and 2 if the command line is wrong.
