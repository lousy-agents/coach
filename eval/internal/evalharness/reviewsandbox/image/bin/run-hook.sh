#!/bin/sh
# run-hook.sh: keeps the tree as the hook first sees it, and then runs coach's documented hook script unchanged.
payload=$(cat)
if [ ! -e /work/out/hook-tree.txt ]; then
  tree-state "$(git -C /work/repo rev-list --max-parents=0 HEAD | tail -n 1)" >/work/out/hook-tree.txt 2>/dev/null
fi
printf '%s' "$payload" | COACH_RUN_BY_HOOK=1 sh /opt/coach-hook/coach-self-review.sh exit2
