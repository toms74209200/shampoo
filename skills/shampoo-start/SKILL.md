---
name: shampoo-start
description: >-
  Runbook for driving work through `shampoo next` in a repository with `.shampoo/`.
  Covers every `shampoo next` action (`take-task`, `continue`, `review`, `repair-harness`,
  `open-pr`, `wait`, `fix-pr`, `merged`, `review-workflow`), `shampoo guard task`, and
  settling review findings (`--resolve`, `--dispute`). Load at session start, when asked
  to start or continue work, after context compaction, or whenever these instructions are
  not in context before acting on `shampoo next` or `shampoo` hook output.
---

# Working with shampoo

Drive all work through `shampoo next`:

1. Run `shampoo next` and read the JSON object it prints.
2. Perform the exact procedure below for its `action`.
3. Run `shampoo next` again, repeating until an action tells you to stop (`take-task` with no tasks left, `wait-for-human`, or `hand-to-human`).

## Rules of the loop

- **Do not track state or skip ahead.** Never open a PR, merge, or launch a review unless `shampoo next` returned that action.
- **Run `shampoo guard task` after making changes.** Agent hooks run `shampoo hook edit` after tool calls, but only run `shampoo hook task` when you stop your turn. Whenever you edit files or rewrite commits during an active loop, commit your changes and pass `shampoo guard task` before calling `shampoo next`; otherwise `shampoo next` sees an unverified tree and keeps returning `continue`.
- **Do not guess on errors.** If `shampoo next` exits non-zero, treat `stderr` as a workflow failure to fix or report.
- **Recover after compaction.** If the conversation was compacted — or if project policies, the current task, or this runbook are no longer in context — re-read this skill, run `shampoo policies`, and re-read the current branch's task before continuing.

## Actions from `shampoo next`

### `take-task`
- Inspect `source`. If no tasks remain, **stop**.
- Pick one task and create a branch from the default branch (`git switch -c <branch>`) named after the task (for example, the filename stem in `tasks/`).
- Implement the task in minimal commits until its "Done when" criteria hold. If the task came from `tasks/`, delete that task file in the same PR.
- Pass `shampoo guard task`, then run `shampoo next`.

### `continue`
- Continue working on `branch` until the task is complete (`PostToolUse` hooks run `shampoo hook edit` and return edit violations).
- If `findings` is present, handle every finding from the latest review:
  - **`must` findings**: Either fix the code/commit so the policy holds, or — if you disagree that the change violates `policy` — dispute it instead:
    ```sh
    echo '{"reason": "..."}' | shampoo review --dispute <id>
    ```
    The next review settles the dispute. A finding kept after a dispute cannot be disputed again and must be fixed.
  - **`task`, `imo`, and `nit` findings**: Settle every one by `id`:
    - Accept a `task` finding: add the follow-up task to the task source first, then run `shampoo review --resolve <id> accepted`.
    - Accept an `imo` or `nit` finding: make and commit the change first, then run `shampoo review --resolve <id> accepted`.
    - Decline: run `shampoo review --resolve <id> declined`.
- Whenever files or commits changed, commit and pass `shampoo guard task`. Once all non-`must` findings are resolved and any `must` findings are fixed or disputed, run `shampoo next`.

### `review`
- Launch a separate reviewing agent that satisfies `requirements` (such as model choice or using an agent other than yourself).
- Give the reviewer `prompt` **verbatim as its entire prompt** — add nothing, reword nothing, and summarize nothing. (`prompt` already includes the diff trees, policies, prior findings/disputes, and `shampoo review` instructions.)
- Let the reviewer run `shampoo review` itself; do not ask it to return findings to you or run `shampoo review` on its behalf.
- Once the reviewer finishes, run `shampoo next`.

### `repair-harness`
- **Without `policies`**: Repeated check failures or check errors exceeded a budget. Determine whether the task's changes or the check/harness caused the failures, fix the root cause, commit, pass `shampoo guard task`, and run `shampoo next`.
- **With `policies`**: Review `must` findings failed to converge on the listed policy IDs. Clarify those `.shampoo/policies/<id>.toml` files so implementation and review agree on a single interpretation, commit, pass `shampoo guard task`, and run `shampoo next`.

### `open-pr`
- Push `branch` to the remote and open a pull request (`gh pr create`), then run `shampoo next`.

### `wait`
- Run `shampoo next --wait`. It checks again until the action is no longer `wait`, merges the PR itself once its checks pass, and prints the next action (`merged`, `fix-pr`, ...). Do not watch CI (`gh run watch`), poll, or merge by hand.
  - **If you are notified when a background command exits**: run it in the background, and leave its worktree and branch as they are until it exits.
  - **Otherwise**: run it in the foreground with `--timeout <duration>` below your command time limit (for example, `--timeout 9m` for a limit of 10 minutes), and run it again while it prints `wait`.
- Follow the action it prints; do not run `shampoo next` in between. If it exits non-zero because a `gh` call failed, as on a network error, run it again; if because the checks took longer than `max-wait-minutes`, or if `gh` keeps failing, report it.

### `fix-pr`
- Inspect each failed run in `failures` (`workflow`, `url`, e.g. with `gh run view --log-failed`), fix the cause on `branch`, commit, pass `shampoo guard task`, push, and run `shampoo next`.

### `merged`
- `shampoo next` merged the PR. Switch back to the default branch, `git pull`, and run `shampoo next`.

### `review-workflow`
- Recent merged tasks asked humans too often (`asked`), entered harness repair too often (`repaired`), or were found costly by the project's cost check (`costly`, each with its `task`, the `check` and its `output`).
- `effect`, when present, compares the tasks before and after the latest review that was made, per `measure` (`before`, `after`, `verdict`). When `questions` (for `asked`) or `repairs` (for `repaired`) was not `improved` there, that change did not work: look for another cause instead of repeating it. `costly` has no measure there: a task found costly again soon after a review for `costly` says the same.
- Create a branch from the default branch (`git switch -c <branch>`).
- Inspect `.shampoo/policies/`, `.shampoo/settings.toml`, and `.shampoo/checks/` for what drove `asked` and `repaired`, and inspect how tasks are sliced in the task source for `costly`.
- Commit the improvements, pass `shampoo guard task`, and run `shampoo next` to take the fix through review and PR.

### `wait-for-human` and `hand-to-human`
- **`wait-for-human`**: **Stop** and report the open GitHub issues in `questions` awaiting human answers.
- **`hand-to-human`**: **Stop** and report that `branch` exhausted its repair budget and requires human intervention.

## Asking a human

When a trade-off cannot be settled from the codebase or policies (or when a policy tells you to ask), choose an approach, keep working without waiting, and open a question issue:

```sh
shampoo ask <<'EOF'
{
  "title": "How should pull requests be merged?",
  "background": "...",
  "decision": "...",
  "alternatives": "...",
  "tradeoffs": "...",
  "references": ["internal/merge.go:12", "https://github.com/<owner>/<repo>/pull/<n>"]
}
EOF
```

Write for a reader who has not followed the work and must decide from the issue alone: name things in full and explain terms the project does not define. Every field is required:

- **`title`**: The question or its topic, not the whole decision; one line of at most 72 characters.
- **`background`**: What the task is, what you found, and why it forces a decision.
- **`decision`**: What you decided, and why.
- **`alternatives`**: How else it could be built.
- **`tradeoffs`**: What each choice costs and gains.
- **`references`**: Where to look, one per entry: files with lines, issues, pull requests, docs.

shampoo adds the branch, the commit, and the paths of the changed files. If it refuses the question, fix every field it names and run it again.
