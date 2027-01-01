## Problem

`letterpress build` ignores the values file: the documents it writes still have `${...}` in them. `letterpress preview` with the same files gets most of it right, because it has its own copy of the filling. It misses names of properties and `$${...}`, though, and leaves a placeholder without a value in the output without a word.

`build` also replaces `document-1.json` each time, against what the README says.

## Ask

Make both commands fill in documents the same way, with one implementation: the one in `src/model/fill.ts`, which is finished. When a placeholder has no value, both have to fail and name every one that is missing, and `build` must not write anything then. Use the new numbered files for `build`. Remove what is no longer used in `preview`.
