#!/usr/bin/env sh
# Says whether COMMIT can be tagged as a release without freezing a noshow report schema that main no longer holds, or
# is about to lose (#1495). The cut-release skill runs it right before it makes the tag, because the commit was picked
# before a person approved the release, and again right after the push, because main can still move in between.
#
# Usage: check-noshow-schemas-before-tag.sh REPO COMMIT
# Exit status: 0 the schemas are ready, 1 they are not, 2 the comparison could not be made
#
# check-noshow-released-schemas.sh first holds COMMIT to the releases there are. Then main and its merge queue are
# fetched from origin into REPO's origin/ branches, and each has to hold every schema of COMMIT unchanged. The queue
# counts because a change in it passed its checks before this release, and reaches main without another look.
set -eu

# Git sets these for a hook or a rebase --exec, and they would point the commands below at another repository.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY
# These change what the path below means, so that it could match nothing.
unset GIT_LITERAL_PATHSPECS GIT_GLOB_PATHSPECS GIT_NOGLOB_PATHSPECS GIT_ICASE_PATHSPECS
export GIT_TERMINAL_PROMPT=0

me=check-noshow-schemas-before-tag
repo="$1"
main=refs/remotes/origin/main
queue=gh-readonly-queue/main

fail_unread() {
  echo "$me: $1, so do not tag it" >&2
  exit 2
}

commit="$(git -C "$repo" rev-parse --verify --quiet "$2^{commit}")" ||
  fail_unread "$2 is no commit of this repository"
short="$(git -C "$repo" rev-parse --short "$commit")"

# changed_in REF WHERE prints a line for each schema of the commit that REF lacks or has with other content.
# "top" reads the path from the top of the repository, wherever REPO points; a plain path would match nothing below it.
changed_in() {
  raw="$(git -C "$repo" diff-tree -r --raw --no-renames --diff-filter=MTD "$commit" "$1" -- \
    ':(top,glob)pkg/noshow/schemas/*/**')" || return 2
  printf '%s\n' "$raw" | awk -F '\t' -v where="$2" '
    { split($1, entry, " ") }
    entry[3] != entry[4] { print "  " $2 ": " (entry[5] == "D" ? "missing" : "edited") " " where }
  '
}

"$(dirname "$0")/check-noshow-released-schemas.sh" "$repo" "$commit"

# Git's own messages are dropped because they can hold origin's address, and with it a token.
git -C "$repo" fetch -q --no-tags --prune origin "+refs/heads/main:$main" \
  "+refs/heads/$queue/*:refs/remotes/origin/$queue/*" 2>/dev/null ||
  fail_unread "main could not be fetched from origin to compare with commit $short"
if ! git -C "$repo" merge-base --is-ancestor "$commit" "$main"; then
  [ "$(git -C "$repo" rev-parse --is-shallow-repository)" = false ] ||
    fail_unread "this clone is too shallow to tell whether commit $short is on main (git fetch --unshallow gets the rest)"
  fail_unread "commit $short is not on origin's main"
fi

# The package was pkg/doctor before its first release. A release of a commit from that time would publish the old name for
# good, and the comparison below looks only at pkg/noshow, so it would find nothing wrong.
old="$(git -C "$repo" ls-tree --full-tree --name-only "$commit" pkg/doctor)" || fail_unread "commit $short could not be read"
if [ -n "$old" ]; then
  echo "$me: commit $short still holds pkg/doctor, which is pkg/noshow now, and a release would publish the old name for good."
  echo "If the tag is not on origin yet, do not push it: pick a newer commit of main and check that one."
  echo "If the tag is already on origin, leave it there and tell the maintainer."
  exit 1
fi

changed="$(changed_in "$main" "on main")" || fail_unread "commit $short could not be compared with main"
if [ -n "$changed" ]; then
  echo "$me: a release of commit $short would freeze schemas that main has changed since:"
  echo "$changed"
  echo "If the tag is not on origin yet, do not push it: pick a newer commit of main and check that one."
  echo "If the tag is already on origin, leave it there. Put each file back on main as the tag has it, and give main's edit a new spec_version (docs/noshow/spec.md, Versioning)."
  exit 1
fi

# An entry that is on main already was compared above.
entries="$(git -C "$repo" for-each-ref --no-merged="$main" --format='%(refname)' "refs/remotes/origin/$queue/")" ||
  fail_unread "main's merge queue could not be listed"
for entry in $entries; do
  name="${entry##*/}"
  changed="$(changed_in "$entry" "in the merge queue")" ||
    fail_unread "commit $short could not be compared with $name in main's merge queue"
  if [ -n "$changed" ]; then
    echo "$me: a release of commit $short would freeze schemas that $name is about to change on main:"
    echo "$changed"
    echo "If the tag is not on origin yet, do not push it: wait until it has merged or left the queue, then check again."
    echo "If the tag is already on origin, leave it there, and take that pull request out of the queue before it merges. It has to keep the released files, and add a folder for a new spec_version beside them."
    exit 1
  fi
done
echo "$me: main holds every schema of commit $short, and nothing in its merge queue changes one"
