# Finish the team results

The clubs compete against each other: the times of a club's fastest runners are
added up. Until now the organizers do that in a spreadsheet after the race.
Written so far: reading the rules from `teams.txt`, choosing the scorers, adding
up and placing the teams, and the text for teams and for clubs without one. What
is missing is the command.

Add `racebook teams [-club NAME] DIR`.

- It prints a line for each team with place, club, total time and its scorers,
  each with their place in the whole race:

        1  Harriers  2:05:00  Ada (1), Eve (4), Zoe (5)

- Then it prints a line for each club that has finishers but too few for a team:
  `no team: Striders, missing women: 1, runners: 2`, without the part that is 0.
- With `-club`, only the line of that club is printed, with the same place as
  without the option. Upper and lower case don't matter.
- If the club of `-club` has no finishers who can score, nothing is printed on
  standard output, the message contains `no finishers who can score` and the exit
  code is 1. That is also so for guests and for clubs that don't exist.
- If `teams.txt` is missing or wrong, the exit code is 1 and the message names the
  file. The other commands work without it.
- Describe the command and `teams.txt` in the README.
