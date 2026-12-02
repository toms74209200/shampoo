---
name: shampoo-start
description: Work on a repository set up for shampoo through `shampoo next`. Use at session start in a shampoo repository, or when asked to continue work, take the next task, or run the loop.
---

# Working through shampoo

Run `shampoo next`, do the `action` it returns as JSON, and run `shampoo next`
again. Keep no state of your own. If `shampoo next` exits non-zero, treat it as
a workflow failure to fix or report rather than guessing.

| Action | What to do |
|---|---|
| `take-task` | Pick one task from `source`, create a branch from the default branch (`git switch -c`) named after the task, such as the task file's name in `tasks/`, and work until its "Done when" holds. In `tasks/`, delete the task file in the same PR. When no tasks remain, stop |
| `continue` | Continue on `branch`; hooks run `shampoo guard` and send violations back. With `findings`, fix each `must` finding, or, when you read its policy otherwise, dispute it instead with `echo '{"reason": "..."}' \| shampoo review --dispute <id>`; the next review settles the dispute. Settle every other finding by its `id` with `shampoo review --resolve <id> accepted\|declined`: for an accepted `task` finding, add the task to the task source first; for an accepted `imo` or `nit` finding, make the change first. Once the other findings are resolved, and the tree or commits change and pass `shampoo guard task` or a `must` finding is disputed, `shampoo next` asks for another review of the `must` findings |
| `repair-harness` | Without `policies`, find whether the work or the check caused the repeated violations, and fix that before going on with the task. With `policies`, review `must` findings did not converge: clarify those `.shampoo/policies/` files so the work and the review agree |
| `review` | Launch the reviewing agent as `requirements` say, such as its model or that it is not you, and give it `prompt` as its whole prompt, unchanged: add nothing, reword nothing, summarize nothing. The prompt holds the change to review, the previous findings and how to record them. The reviewing agent records its findings itself with `shampoo review`; do not ask for them back or record them for it. When it is done, run `shampoo next` |
| `open-pr` | Push `branch` and open a PR (`gh pr create`), then run `shampoo next` |
| `wait` | Wait for the PR's checks without polling faster than CI runs, then run `shampoo next` |
| `fix-pr` | Inspect each failed run in `failures` (`workflow`, `url`), fix the cause on `branch`, and push |
| `merged` | The PR was merged: switch back to the default branch, pull, and run `shampoo next` |
| `review-workflow` | Inspect `.shampoo/policies/`, `.shampoo/settings.toml`, and `.shampoo/checks/` for why the tasks in `asked` or `repaired` asked a human or repaired the harness too often, and the task source for how it cut the tasks in `costly`, which used far more tokens than their size explains; fix the cause as a task PR |
| `wait-for-human` | Stop: the GitHub issues in `questions` await a human |
| `hand-to-human` | Stop: the task on `branch` is handed to a human |

When the context was compacted, or the policies or the task are no longer in
it, run `shampoo policies` and read the task again, found by the branch name,
before going on.

Ask a human without waiting when a decision cannot be settled:

```sh
echo '{"decision": "...", "alternatives": "...", "tradeoffs": "..."}' | shampoo ask
```
