# Finish the passage planner

Skippers ask us when they can leave for another harbour. Many harbours have a
sill at the entrance, so a boat gets out and in only around high water. What is
written: tables with a line `sill: 1.2`, the times at which a harbour is open for
a draught, comparing such times, and the text of the answer. The command that
puts it together is missing.

Add `tidebook passage FROM TO DATE DURATION DRAUGHT`, for example
`tidebook passage haliguen palais 2026-03-01 3h30m 1.8`.

- It lists when the boat can leave FROM on that day so that it can also get into
  TO when it arrives, DURATION later. Arrival may be on a later day.
- The first line names the passage, as in
  `Port Haliguen to Le Palais, 2026-03-01, 3h30m under way, draught 1.80 m`.
- Each following line is one stretch of time, such as
  `leave 03:00 to 07:00, arrive 05:00 to 09:00`. Times after the day itself get
  the number of days: a stretch to the end of the day is `22:00 to 00:00+1`.
- If there is none, the second line is `no time to leave on this day`, exit code 0.
- A harbour without a sill is always open and needs no table for these days.
- Nothing on standard output and exit code 2 if DURATION isn't a whole number of
  minutes from 1m to 168h or DRAUGHT isn't a number above 0 and up to 20, and
  exit code 1 if a harbour is unknown or a table with a sill doesn't cover the time.
- Describe the command and the line `sill` in the README.
