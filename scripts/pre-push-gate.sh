#!/usr/bin/env bash
# A Claude Code PreToolUse hook (see .claude/settings.json). It refuses a
# Bash command that pushes or opens a pull request (git push, gh pr create,
# gh pr merge) unless the /pre-push review recorded a pass for HEAD.
#
# It reads the hook's JSON on stdin. Exit 0 lets the command run; exit 2
# blocks it and shows stderr to the agent.
#
# It checks HEAD, so a push of some other ref is judged by HEAD's review. It
# gates only what an agent runs: a person pushing from a terminal is not
# stopped.
set -uo pipefail

input=$(cat)
if command -v jq >/dev/null 2>&1; then
  cmd=$(printf '%s' "$input" | jq -r '.tool_input.command // empty' 2>/dev/null) || cmd=$input
else
  cmd=$input
fi

# A command boundary: start, a separator, a subshell, or a quote in raw JSON.
b='(^|[;&|(`"]|&&|\|\||\$\()[[:space:]]*'
# git with any leading options (-C dir, -c k=v, --no-pager ...), then push.
push="${b}git([[:space:]]+(-[Cc][[:space:]]+[^[:space:]]+|-[^[:space:]]+))*[[:space:]]+push([[:space:]]|$|[;&|\"])"
pr="${b}gh[[:space:]]+pr[[:space:]]+(create|merge)([[:space:]]|$|[;&|\"])"
if ! printf '%s' "$cmd" | grep -Eq -e "$push" -e "$pr"; then
  exit 0
fi

cd "${CLAUDE_PROJECT_DIR:-.}" 2>/dev/null || true
head=$(git rev-parse HEAD 2>/dev/null) || exit 0
marker="$(git rev-parse --git-path pre-push-review)/$head"
if [[ -f "$marker" ]]; then
  exit 0
fi

echo "pre-push gate: no passing review is recorded for HEAD (${head:0:12}). Run /pre-push first; it reviews this branch and records a pass for this commit." >&2
exit 2
