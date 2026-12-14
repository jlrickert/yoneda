#!/usr/bin/env bash
# Tests scripts/pre-push-gate.sh against throwaway repositories. It needs jq.
set -uo pipefail

here=$(dirname "$0")
gate=$(realpath "$here")/pre-push-gate.sh
tmp=$(mktemp -d)
tmp=$(realpath "$tmp")
trap 'rm -rf "$tmp"' EXIT
fails=0
verb=push

commit() {
  git -C "$tmp/$1" -c user.name=t -c user.email=t@example.com commit -q --allow-empty -m "$2"
}

# repo makes a repository with one commit; "gated" gives it a /pre-push skill.
repo() {
  local dir=$tmp/$1
  mkdir -p "$dir"
  git -C "$dir" init -q
  if [[ ${2:-} == gated ]]; then
    mkdir -p "$dir/.claude/skills/pre-push"
    : >"$dir/.claude/skills/pre-push/SKILL.md"
    git -C "$dir" add .
  fi
  commit "$1" init
}

# pass records a review pass for HEAD of a repository.
pass() {
  local dir=$tmp/$1
  mkdir -p "$dir/.git/pre-push-review"
  : >"$dir/.git/pre-push-review/$(git -C "$dir" rev-parse HEAD)"
}

# check runs the gate on a command, as the hook would with the working
# directory $2 in a session whose project is $tmp/project. PUSH in the
# command stands for the verb, so this file never trips the gate itself.
check() {
  local want=$1 cwd=$tmp/$2 cmd=${3//PUSH/$verb} got
  jq -nc --arg c "$cmd" --arg d "$cwd" '{tool_input:{command:$c},cwd:$d}' |
    CLAUDE_PROJECT_DIR=$tmp/project "$gate" 2>/dev/null
  got=$?
  if [[ $got != "$want" ]]; then
    echo "FAIL: want $want, got $got: (in $2) $cmd"
    fails=$((fails + 1))
  fi
}

repo project gated
repo other gated
repo plain

# Rule: without a pass for HEAD, every form of push and pull request is blocked.
check 2 project 'git PUSH origin feat'
check 2 project 'git PUSH'
check 2 project 'git --no-pager PUSH -u origin x'
check 2 project 'git -c a=b PUSH'
check 2 project 'echo hi && git PUSH --force-with-lease'
check 2 project '(git PUSH)'
check 2 project 'gh pr create --title x'
check 2 project 'gh pr merge 3'

# Rule: commands that only look like a push are let through.
check 0 project 'git log --grep PUSH'
check 0 project 'git status'
check 0 project 'echo PUSHing to git'
check 0 project 'gh pr view 3'
check 0 project 'git stash PUSH -m x'
check 0 project 'cd $somewhere && ls'
check 0 project 'cd "$(dirname "$0")" && pwd'

# Rule: a pass for HEAD lets the push through, and a new commit needs a new one.
pass project
check 0 project 'git PUSH origin feat'
check 0 project 'git PUSH && gh pr create --title x'
commit project next
check 2 project 'git PUSH origin feat'
pass project

# Rule: a push is judged by the repository it acts on, not by the project.
check 2 other 'git PUSH'
check 2 project "git -C $tmp/other PUSH"
check 2 project "git -C \"$tmp/other\" PUSH"
check 2 project "cd $tmp/other && git PUSH"
check 2 project "cd $tmp/other && gh pr create"
check 2 project 'cd ../other && git PUSH'
check 2 project "cd \"$tmp/other\" && git PUSH"
check 2 project "cd '$tmp/other' && git PUSH"
check 2 project "git -C '$tmp/other' PUSH"
HOME=$tmp check 2 project 'cd ~/other && git PUSH'
HOME=$tmp check 2 project 'git -C ~/other PUSH'
check 2 project "git PUSH && cd $tmp/other && git PUSH"
pass other
check 0 other 'git PUSH'
check 0 project "git -C $tmp/other PUSH"
check 0 project "cd $tmp/other && git PUSH && gh pr create"
commit project unreviewed
check 0 project "cd $tmp/other && git PUSH"
check 2 other "cd $tmp/project && git PUSH"
check 2 project 'git PUSH'

# Rule: a repository with no /pre-push skill has no review, and is not gated.
check 0 plain 'git PUSH'
check 0 project "git -C $tmp/plain PUSH"

# Rule: a push whose repository cannot be read from the command is blocked.
check 2 other 'cd $somewhere && git PUSH'
check 2 other 'git -C $somewhere PUSH'
check 2 other 'cd /no/such/dir && git PUSH'
check 2 other 'cd $somewhere && git -C sub PUSH'

# Rule: without jq the command cannot be read, so the project is judged.
nojq=$tmp/bin
mkdir -p "$nojq"
for tool in bash cat git; do
  ln -s "$(command -v "$tool")" "$nojq/$tool"
done
raw() {
  local want=$1 cmd=${2//PUSH/$verb} got
  printf '{"tool_input":{"command":"%s"},"cwd":"%s"}' "$cmd" "$tmp/other" |
    CLAUDE_PROJECT_DIR=$tmp/project PATH=$nojq "$gate" 2>/dev/null
  got=$?
  if [[ $got != "$want" ]]; then
    echo "FAIL: want $want, got $got: (no jq) $cmd"
    fails=$((fails + 1))
  fi
}
raw 2 'git PUSH origin x'
raw 2 'gh pr create --title x'
raw 2 "cd $tmp/other && git PUSH"
raw 0 'git status'
pass project
raw 0 'git PUSH origin x'
raw 0 'gh pr create --title x'

if ((fails > 0)); then
  echo "pre-push-gate: $fails failed"
  exit 1
fi
echo "pre-push-gate: ok"
