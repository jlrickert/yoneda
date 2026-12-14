#!/usr/bin/env bash
# A Claude Code PreToolUse hook (see .claude/settings.json). It refuses a
# Bash command that pushes or opens a pull request (git push, gh pr create,
# gh pr merge) unless the /pre-push review recorded a pass for HEAD.
#
# It reads the hook's JSON on stdin. Exit 0 lets the command run; exit 2
# blocks it and shows stderr to the agent.
#
# It judges the repository the command acts on: the directory `git -C` names,
# else the last `cd` before it in the command, else the directory the command
# runs in, else the project. So a session opened in one repository can push
# another, on that one's own review. A repository with no /pre-push skill has
# no review to pass and is not gated. `gh pr --repo` is not followed.
#
# It checks HEAD, so a push of some other ref is judged by HEAD's review. It
# gates only what an agent runs: a person pushing from a terminal is not
# stopped.
set -uo pipefail

input=$(cat)
start=${CLAUDE_PROJECT_DIR:-.}
raw=
if command -v jq >/dev/null 2>&1; then
  cmd=$(printf '%s' "$input" | jq -r '.tool_input.command // empty' 2>/dev/null) || cmd=$input
  cwd=$(printf '%s' "$input" | jq -r '.cwd // empty' 2>/dev/null) || cwd=
  [[ -n "$cwd" && -d "$cwd" ]] && start=$cwd
else
  # Without jq the command is the raw JSON: quoting cannot be read, so
  # every match is judged by the project.
  cmd=$input
  raw=1
fi

# A command boundary: start, a separator, a subshell, or a quote.
b='(^|[;&|(`"]|\$\()[[:space:]]*'
# One shell word: double-quoted, single-quoted, or bare.
word="(\"[^\"]*\"|'[^']*'|[^[:space:];&|)\"']+)"
end='([[:space:]]|$|[;&|")])'
cd_re="${b}cd[[:space:]]+${word}"
# git with any leading options (-C dir, -c k=v, --no-pager ...), then push.
push_re="${b}git([[:space:]]+(-[Cc][[:space:]]+${word}|-[^[:space:]]+))*[[:space:]]+push${end}"
pr_re="${b}gh[[:space:]]+pr[[:space:]]+(create|merge)${end}"
dashc_re="[[:space:]]-C[[:space:]]+${word}"

block() {
  echo "pre-push gate: $1" >&2
  exit 2
}

# resolve prints the directory a shell word names, seen from $1. It fails
# when the word cannot be read without running the shell.
resolve() {
  local from=$1 w=$2
  case $w in
    \"*\") w=${w:1:${#w}-2} ;;
    \'*\') w=${w:1:${#w}-2} ;;
  esac
  case $w in
    *'$'* | *'`'* | *'*'* | *'?'*) return 1 ;;
    '~') w=$HOME ;;
    '~/'*) w=$HOME/${w:2} ;;
  esac
  [[ $w == /* ]] || w=$from/$w
  [[ -d $w ]] || return 1
  (cd "$w" && pwd)
}

# judge lets a push from directory $1 through, or blocks it.
judge() {
  local dir=$1 top head marker
  top=$(git -C "$dir" rev-parse --show-toplevel 2>/dev/null) || return 0
  [[ -f "$top/.claude/skills/pre-push/SKILL.md" ]] || return 0
  head=$(git -C "$top" rev-parse HEAD 2>/dev/null) || return 0
  marker="$(cd "$top" && git rev-parse --git-path pre-push-review)"
  [[ $marker == /* ]] || marker=$top/$marker
  [[ -f "$marker/$head" ]] && return 0
  block "no passing review is recorded for HEAD (${head:0:12}) of $top. Run /pre-push there first; it reviews the branch and records a pass for this commit."
}

# Walk the command left to right, following each cd and judging each push.
dir=$start
rest=$cmd
while :; do
  kind='' at=${#rest} match=''
  for k in cd push pr; do
    re=${k}_re
    if [[ $rest =~ ${!re} ]]; then
      before=${rest%%"${BASH_REMATCH[0]}"*}
      if ((${#before} < at)); then
        kind=$k at=${#before} match=${BASH_REMATCH[0]}
      fi
    fi
  done
  [[ -z $kind ]] && break
  if [[ -n $raw ]]; then
    [[ $kind == cd ]] || judge "$start"
  elif [[ $kind == cd ]]; then
    # A cd that cannot be read matters only if a push follows it.
    [[ $match =~ cd[[:space:]]+${word}$ ]]
    [[ -n $dir ]] && dir=$(resolve "$dir" "${BASH_REMATCH[1]}") || dir=
  else
    target=$dir
    if [[ $kind == push && $match =~ $dashc_re ]]; then
      target=$(resolve "${dir:-/nonexistent}" "${BASH_REMATCH[1]}") || target=
    fi
    [[ -n $target ]] ||
      block "cannot tell which repository this command acts on. Run it from the repository, or name it with a plain path."
    judge "$target"
  fi
  rest=${rest:at+${#match}}
done
exit 0
