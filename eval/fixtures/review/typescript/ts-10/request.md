## Problem

The level of every rule is fixed. For the marina, dense fog is only worth a notice and low tide does not matter, but `foghorn report` exits 1 for the fog every morning, so the people on duty stopped looking. They made the folder quiet instead, and nobody remembers to delete `.quiet`.

## Ask

1. Let an optional `foghorn.json` in the folder set the level of a rule to `alarm`, `notice` or `off`:

   ```json
   { "levels": { "fog/dense": "notice", "tide/low": "off" } }
   ```

   A rule that is off gives no alert. The exit status follows the new levels. A wrong file, or one that names a rule that does not exist, stops the report with a message.

2. Add `foghorn resume <folder>`, which ends the quiet and says whether the folder was quiet at all. Both are fine, so it exits 0.

3. Add a line to `alarms.log` in the folder for each alarm that is reported, with its rule and place.

`levels.ts` and the functions in `harbour.ts` are ready for this. They are not used yet. Describe all three in the README.
