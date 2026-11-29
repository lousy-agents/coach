#!/usr/bin/env sh
set -eu

if [ "$#" -ne 2 ] || [ -z "$1" ] || [ -z "$2" ]; then
  echo "usage: build-smoke-fixture.sh <release smoke directory> <new repository directory>" >&2
  exit 2
fi
smoke="$1"
repository="$2"

fail() {
  echo "build-smoke-fixture: $*" >&2
  exit 1
}

[ -d "$smoke/first" ] && [ -d "$smoke/second" ] || fail "$smoke holds no first and second state"

# The caller's git configuration (signing, line endings, hooks, templates) must not change what is committed.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_CONFIG_NOSYSTEM=1

mkdir -p "$repository"
if [ -n "$(ls -A "$repository")" ]; then
  fail "$repository is not empty"
fi
if git -C "$repository" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  fail "$repository is inside a git working tree; the fixture must be a repository of its own, outside the checkout"
fi

commit() {
  git -C "$repository" \
    -c user.name=smoke -c user.email=smoke@example.invalid \
    -c commit.gpgsign=false -c core.autocrlf=false -c core.hooksPath=/dev/null \
    "$@"
}

# State files carry a .fixture suffix so that the Go tools and the Coach self-scan do not read them in the checkout.
copy_state() {
  (cd "$1" && find . -type f -name '*.fixture' | sort) | while IFS= read -r file; do
    target="$repository/${file%.fixture}"
    mkdir -p "$(dirname "$target")"
    cp "$1/$file" "$target"
    chmod 644 "$target"
  done
}

git -c init.defaultBranch=main init -q "$repository"

copy_state "$smoke/first"
commit add -A
commit commit -q -m "first state"
echo "first_commit=$(git -C "$repository" rev-parse HEAD)"

git -C "$repository" rm -rq --ignore-unmatch .
copy_state "$smoke/second"
commit add -A
commit commit -q -m "second state"
echo "tree=$(git -C "$repository" rev-parse 'HEAD^{tree}')"
