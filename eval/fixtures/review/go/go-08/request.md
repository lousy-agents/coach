# Finish the breaks for sponsors

The station has its first sponsors, who pay for some plays of a spot each day.
airlog should put the spots into its plans and show whether everybody got what
they paid for. Written so far: reading campaigns, choosing the spots of an hour,
weaving breaks into the songs, counting the spots in the log, and the lines of the
overview. Nobody calls them.

- If the folder has a `spots.csv`, `plan` and `record` also show the spots, with
  the id of the campaign after `ad:`, in the same form as songs:

      14:00:00 20:00  S1       Blue Sky, Larks
      14:20:00  0:30  ad:bakery Fresh rolls

- The songs get the time of the hour that the spots leave. Everything together
  still ends before the next hour begins.
- `record` writes the spots to the log, and later plans of the day count them.
  `played` still lists only songs.
- The new command `airlog DIR spots DATE` prints a line for each campaign that
  runs on that day, as `  1 of  2  bakery   Fresh rolls, 1 missing`. The last part
  is left out when nothing is missing. It counts the whole day.
- Without a `spots.csv`, plans are as before and `spots` prints nothing, with exit
  code 0. A mistake in the file is exit code 1 for `plan`, `record` and `spots`,
  and the message has the name of the file and the line. `record` writes nothing.
- A wrong date for `spots` is exit code 2. Describe all this in the README.
