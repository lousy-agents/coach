# Finish loading the kiln

Sam fills the kiln every Friday and wants kilnbook to say which pieces go on
which shelf, and afterwards to mark them as fired all at once. Started: reading `kiln.txt`, finding the pieces that wait, placing them on
the shelves, recording a firing, and the text of the plan. No command uses it.

Add `kilnbook -as MEMBER fire STAGE [start]`, where STAGE is `bisqued` or
`finished`.

- Without `start` it only prints the plan and changes nothing. It has a line for
  each shelf, and a last one if something is left over:

      shelf 1, 40x50x20: 3 bowl (ada), 5 cup (ben)
      shelf 2, 40x50x30: empty
      no room: 4 tall vase (ada)

- With `start`, the pieces on the shelves also move to STAGE, those without room
  stay as they are, and a line such as `pieces now bisqued: 2` ends the output.
- If no piece waits for STAGE, it prints `nothing to fire`, with or without
  `start`, and the exit code is 0. That works without a `kiln.txt`.
- If pieces wait but none fits, `start` prints nothing on standard output and
  fails with exit code 1.
- Only the staff may use `fire`, also just to look: exit code 3 for the others.
  Another stage, or another word than `start`, is exit code 2.
- Describe the command and `kiln.txt` in the README.
