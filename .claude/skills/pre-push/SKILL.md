---
name: pre-push
description: Run every pre-push review agent on the current branch and record a pass for HEAD. Run it before any `git push`, `gh pr create` or `gh pr merge`; the push gate refuses those until a pass is recorded for the commit being pushed.
---

# Pre-push review

Run the review agents in `.claude/agents/` against the commits this branch adds, then record the
result for HEAD so the push gate (`scripts/pre-push-gate.sh`) lets the push through.

## 1. Preconditions

Run these, and stop with the reason if any fails:

- `git status --porcelain` is empty. The agents read the working tree, so it must be what HEAD is.
  Ask the user to commit or stash.
- `git rev-parse --abbrev-ref HEAD` is not `main`. AGENTS.md says to branch from main.
- `git fetch origin main`, then `base=$(git merge-base origin/main HEAD)` and
  `head=$(git rev-parse HEAD)`. If `base` equals `head`, there is nothing to review: say so and stop.

## 2. The mechanical checks first

Run `mise run check`. If it fails, show the failure and stop: the agents would only repeat it.

## 3. The agents, all at once

In a single message, launch one Agent call for each of these `subagent_type`s, so they run in
parallel: `tidy-history`, `dead-code`, `migration-guard`, `docs-drift`, `pkg-api`, `agents-rules`,
`test-quality`, `api-stability`, `round-trips`.

Give each the same prompt and nothing more. Do not add your own view of the change: the agents are
meant to judge it independently.

```
Review this branch before it is pushed.
base: <base>
head: <head>
Changed files (git diff --stat base..head):
<output>
```

## 4. Report

Show one table, then each agent's findings under its name:

| Agent | Verdict | Blocking | Advisory |
| ----- | ------- | -------- | -------- |

- Treat an answer whose first line is not a `VERDICT:` line as `fail`, with the note "no verdict".
- For `tidy-history`, show its proposed rebase plan and ask the user whether to apply it. If they
  agree, run the rebase with `GIT_SEQUENCE_EDITOR` writing that todo list (no interactive editor),
  then start this skill again from step 1. HEAD has changed, so the review must run again.
- Do not fix other findings unasked. Offer to, and if the user agrees, commit the fixes and start
  this skill again from step 1.

## 5. Record the result

Only when no agent reports `fail`, write the marker for HEAD:

```sh
dir=$(git rev-parse --git-path pre-push-review)
mkdir -p "$dir"
printf 'pass %s\n' "$(date -u +%FT%TZ)" > "$dir/$(git rev-parse HEAD)"
```

If an agent failed, write no marker. Write one anyway only if the user explicitly says to push
despite the named failures. Then write `override <date> <agents that failed>` as its content, and
repeat to the user what is being overridden.

The marker lives inside `.git`, so it is never committed. It is valid for that commit only: any new
commit, amend or rebase needs a new review.
