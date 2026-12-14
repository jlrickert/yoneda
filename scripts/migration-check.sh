#!/usr/bin/env bash
# Fails when a migration that is in a release was edited, renamed or removed,
# when two migrations share a version, or when a migration no release has is
# numbered at or below the newest released one.
#
# A release is a tag v*. Migrations no release has yet may be edited or
# folded together freely. The working tree is checked, so this runs before a
# commit as well as in CI. CI must fetch tags (fetch-depth: 0).
set -euo pipefail
if ((BASH_VERSINFO[0] < 4)); then
  echo "migration-check: needs bash 4 or later (mise or your package manager can provide it)" >&2
  exit 2
fi
cd "$(git rev-parse --show-toplevel 2>/dev/null || pwd)"

dir=${MIGRATIONS_DIR:-internal/migrations/sql}
status=0
fail() {
  echo "migration-check: $*" >&2
  status=1
}

version_of() { # 00012_name.sql -> 12
  local base=${1##*/}
  local digits=${base%%_*}
  echo $((10#$digits))
}

# Duplicate versions in the working tree.
declare -A seen=()
shopt -s nullglob
for f in "$dir"/*.sql; do
  v=$(version_of "$f")
  if [[ -n "${seen[$v]:-}" ]]; then
    fail "version $v is used by both ${seen[$v]} and $f"
  fi
  seen[$v]=$f
done

# Every migration any release has, as its content in the newest release that
# has it. Tags are taken newest first, so the first one seen wins.
declare -A released=()
declare -A released_in=()
newest_released=0
while IFS= read -r tag; do
  while IFS= read -r path; do
    [[ "$path" == *.sql ]] || continue
    [[ -n "${released[$path]:-}" ]] && continue
    released[$path]=$(git rev-parse "$tag:$path")
    released_in[$path]=$tag
    v=$(version_of "$path")
    ((v > newest_released)) && newest_released=$v
  done < <(git ls-tree -r --name-only "$tag" -- "$dir")
done < <(git tag --list 'v*' --sort=-v:refname)

for path in "${!released[@]}"; do
  if [[ ! -f "$path" ]]; then
    fail "$path is in release ${released_in[$path]} and was removed or renamed: add a new migration instead"
  elif [[ "$(git hash-object "$path")" != "${released[$path]}" ]]; then
    fail "$path is in release ${released_in[$path]} and was edited: add a new migration instead"
  fi
done

for f in "$dir"/*.sql; do
  [[ -n "${released[$f]:-}" ]] && continue
  v=$(version_of "$f")
  if ((v <= newest_released)); then
    fail "$f is not in a release but is numbered at or below $newest_released, the newest released migration: renumber it after that one"
  fi
done

if ((status == 0)); then
  echo "migration-check: ok (${#seen[@]} migrations, newest released is $newest_released)"
fi
exit $status
