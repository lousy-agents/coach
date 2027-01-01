Add `boxwise summary <plan.json>`.

It should print the plan's title, then one line per action as `<action>: <boxes>` in the order the README lists the actions, then one line per room as `  <room>: <items> items in <boxes>`, with the fullest room first. `<boxes>` and `<items>` are plain numbers. With `--history <file>` it also adds a line about the summary to that file.

The counting, the title and the history file are written. Wire them into the command, and add a line about it to the README.
