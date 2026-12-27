#!/usr/bin/env sh
# Fails when REPO's HEAD edits, moves or removes a doctor report schema that a release holds: docs/doctor/compatibility.md
# promises that such a file is never edited (#1464).
#
# Usage: check-doctor-released-schemas.sh REPO
# Exit status: 0 nothing released has changed, 1 a released schema has, 2 the comparison could not be made
#
# A release is a tag on origin shaped like vX.Y.Z, or like pkg/doctor/vX.Y.Z once doctor is a module of its own, with an
# optional pre-release. The tags come from origin, because CI's checkout has none, and go to a throwaway repository, so
# REPO's history, tags and FETCH_HEAD are left as they were. That repository has none of REPO's credentials, so origin
# has to be readable without signing in.
set -eu

# Git sets these for a hook or a rebase --exec, and they would point the throwaway repository's commands at REPO.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY
export GIT_TERMINAL_PROMPT=0

me=check-doctor-released-schemas
repo="$1"
schemas=pkg/doctor/schemas

fail_unread() {
  echo "$me: $1, so nothing was checked" >&2
  exit 2
}

work="$(mktemp -d)" || fail_unread "no temporary folder could be made"
trap 'rm -rf "$work"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP
tags="$work/tags"
released="$work/released"
current="$work/current"
releases="$work/releases.git"

remote="$(git -C "$repo" remote get-url origin)" || fail_unread "the repository has no remote named origin"
git init -q --bare --object-format=sha1 "$releases" || fail_unread "no throwaway repository could be made"
# Git's own messages are dropped because they can hold origin's address, and with it a token.
git -C "$releases" ls-remote --refs --tags "$remote" > "$work/remote-tags" 2>/dev/null ||
  fail_unread "the release tags could not be read from origin"
sed -n -E 's#^[0-9a-f]+[[:space:]](refs/tags/(pkg/doctor/)?v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?)$#+\1:\1#p' \
  "$work/remote-tags" > "$work/refspecs"
[ -s "$work/refspecs" ] || fail_unread "origin has no release tag"
git -C "$releases" fetch -q --no-tags --depth=1 --filter=blob:none --stdin "$remote" < "$work/refspecs" 2>/dev/null ||
  fail_unread "the release tags could not be fetched from origin"

# Lowest version first. The suffix setting puts v0.17.0-rc.1 before v0.17.0, where git's default puts it after.
for namespace in 'refs/tags/v*' 'refs/tags/pkg/doctor/v*'; do
  git -C "$releases" -c versionsort.suffix=- for-each-ref --sort=version:refname --format='%(refname:strip=2)' \
    "$namespace"
done > "$tags"
[ -s "$tags" ] || fail_unread "the fetched release tags could not be listed"

# Each line is blob, path and tag. Everything in a version's folder counts, not only report.schema.json. Git puts an
# unusual path in quotes, the same way on both sides.
: > "$released"
while read -r tag; do
  git -C "$releases" ls-tree -r --full-tree "refs/tags/$tag" -- "$schemas/" > "$work/tree" 2>/dev/null ||
    fail_unread "release tag $tag holds no folder that can be listed"
  awk -F '\t' -v tag="$tag" -v folder="^\"?$schemas/[^/]+/" \
    '$2 ~ folder { split($1, entry, " "); print entry[3] "\t" $2 "\t" tag }' "$work/tree" >> "$released"
done < "$tags"

head="$(git -C "$repo" rev-parse --short HEAD)" || fail_unread "the repository has no commit"
git -C "$repo" ls-tree -r --full-tree HEAD -- "$schemas/" > "$work/tree" || fail_unread "commit $head could not be listed"
awk -F '\t' '{ split($1, entry, " "); print entry[3] "\t" $2 }' "$work/tree" > "$current"

if [ -n "$(git -C "$repo" status --porcelain -- ":/$schemas")" ]; then
  echo "$me: this checks commit $head; uncommitted changes under $schemas were not checked" >&2
fi

if [ ! -s "$released" ]; then
  echo "$me: nothing to compare: none of the $(wc -l < "$tags" | tr -d ' ') release tags on origin (newest $(tail -n 1 "$tags")) holds a file in a version's folder of $schemas, so every schema may still change"
  exit 0
fi

# The lowest version that holds a path decides, so a later release that differs does not make its edit acceptable.
awk -F '\t' -v me="$me" -v head="$head" '
  FILENAME == ARGV[1] { now[$2] = $1; next }
  $2 in seen { next }
  {
    seen[$2] = 1
    count++
    kept = kept "\n  " $2 " (" $3 ")"
    if (!($2 in now)) { missing = 1; broken = broken "\n  " $2 ": missing, but " $3 " released it" }
    else if (now[$2] != $1) broken = broken "\n  " $2 ": edited, but " $3 " released it"
  }
  END {
    if (broken != "") {
      print me ": commit " head " changes a released schema, which people validate reports with:" broken
      print "Put each file back as that release has it, and add a schema for a new spec_version instead (docs/doctor/spec.md, Versioning)."
      if (missing) print "If this commit is older than that release, merge main instead."
      exit 1
    }
    print me ": " count " released " (count == 1 ? "schema is" : "schemas are") " unchanged in commit " head ":" kept
  }
' "$current" "$released"
