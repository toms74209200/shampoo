---
name: shampoo-init
description: >-
  Set up shampoo in a repository: inspect existing lint, test, coverage, commit, and CI
  conventions (plus any reference repository), generate `.shampoo/` via `shampoo init`,
  wire agent hooks, verify `shampoo guard task`, and open a setup PR. Use when asked to
  initialize, install, or adopt shampoo in a project.
---

# Setting up shampoo

Configure shampoo in the target repository: infer what the repository (and any reference repository) already establishes, ask the user only about genuinely open choices, write `.shampoo/` and agent hooks, verify `shampoo guard task` passes, and open a setup PR.

## 1. Inspect the repository

Inspect the target repository first, then any reference repository the user provided:

- Linter, its configuration, and how it is run
- Test runner and which tests are small (no network, no filesystem writes outside temp directories, no external processes)
- Small-test coverage command and threshold
- `.github/workflows/` and how pull requests are checked and merged
- Commit message conventions (`git log`, commit hooks, or CI checks)

If a reference repository already uses shampoo, copy and adapt its `.shampoo/` rules, checks, and policies into the target repository first — `shampoo init` preserves all existing files.

## 2. Ask only what remains open

Do not ask about conventions the repositories already establish. Ask the human only when:

- Multiple valid choices remain open, or
- Setup would change `.github/workflows/` or how pull requests merge.

Batch all questions into a single message, each paired with a concrete recommendation. If asked for hands-off setup, ask nothing, choose sensible defaults, and document your decisions in the pull request description.

## 3. Prepare check commands

Build a check command for each recommended rule the project supports (omit unsupported rules; `shampoo init` skips rules without a check):

| Rule | Command behavior |
|---|---|
| `lint` | Runs the linter; exits `1` on violation. If inline lint suppressions are allowed, have the command write one line per suppression to a file and set `exceptions` to that file path |
| `small-tests` | Runs small tests; exits `1` on test failure |
| `coverage` | Checks small-test coverage; exits `1` below threshold (`80%` is a good starting point) |
| `commit-message` | Validates commit `<commit>` (`shampoo` substitutes the SHA); exits `1` on format violation |

Check command requirements:

- **Exit codes**: `0` on pass, `1` on a task violation, and any other non-zero exit code when the check itself malfunctions.
- **Avoid `make`**: Invoke tools or `scripts/` directly rather than `make` targets (`make` exits `2` on recipe failure, which shampoo classifies as a workflow failure).
- **Scoping**: Add `paths` (for example, `["**.go", "go.mod"]`) or `size` (`"small"` default, `"medium"`, `"large"`) as needed; `exceptions` is supported on `lint` only.

### Cost check (optional)

shampoo records the tokens, changed lines and kind of each merged task but judges no cost itself. If the project wants costly tasks to trigger a workflow review, write a check in `.shampoo/checks/<id>.toml` (with `command` and `size`, and no rule pointing to it) and name it in `.shampoo/settings.toml` after Step 5:

```toml
[state-machine.workflow-review]
cost-check = "<id>"
```

- shampoo replaces `<records>` in `command` with the path of a file with one JSON object per merged task, the task to judge last: `task`, `kind` (`"workflow"` for a workflow review, absent otherwise), `tokens` (`input`, `cache-creation`, `cache-read`, `output`), `changed` (lines), `lead-time`, `pr-time`, `ci-time` and `review-time` (whole minutes, absent when not known), and more.
- Exit `0` to let the task go and `1` to report it as costly; what the check prints reaches the agent that reviews the workflow.
- Compare a task only with others of its kind, and let it go when there are too few to compare.

## 4. Create initial tasks (if needed)

Unless a task source with completion criteria already exists, create `tasks/` with a few small, single-PR tasks ordered smallest first:

```markdown
# <Task title>

## Done when
- <Verifiable completion criterion>
```

## 5. Run `shampoo init`

Pass the task source and check definitions as JSON on `stdin`:

```sh
echo '{"tasks": "tasks/", "checks": {"lint": {"command": "...", "exceptions": "..."}, "small-tests": {"command": "..."}, "coverage": {"command": "..."}, "commit-message": {"command": "... <commit>"}}}' | shampoo init
```

- Writes `.shampoo/settings.toml`, `.shampoo/checks/<rule>.toml`, `.shampoo/rules/<rule>.toml`, and default `.shampoo/policies/*.toml` without overwriting existing files.
- Does **not** modify agent configuration files; wire hooks in Step 6.
- If `stderr` warns that no policy is marked for review (`review = true`), leave it that way only if the project intentionally wants no policy-review phase.

## 6. Wire agent hooks

Merge three hooks into the agent's project settings (preserving existing settings):

1. **After every tool call**: `shampoo hook edit`
2. **On agent stop**: `shampoo hook task`
3. **On session start**: `shampoo policies --json`

Each command prints one JSON object containing the fields expected by all supported agents and exits `0`, so the hook passes `stdout` through unchanged.

| Agent | Settings file | After tool use | On stop | Session start |
|---|---|---|---|---|
| Claude Code | `.claude/settings.json` | `PostToolUse`, matcher `*` | `Stop` | `SessionStart`, matcher `startup\|clear\|compact` |
| Codex CLI | `.codex/hooks.json` | `PostToolUse`, no matcher | `Stop` | `SessionStart`, matcher `startup\|resume\|clear\|compact` |
| Gemini CLI | `.gemini/settings.json` | `AfterTool`, matcher `*` | `AfterAgent` | `SessionStart`, matcher `startup\|resume\|clear` |
| Cursor | `.cursor/hooks.json` (`"version": 1`) | `postToolUse` | `stop` (`"loop_limit": null`) | `sessionStart` |

Configuration notes:

- **Hook structure**: Claude Code, Codex CLI, and Gemini CLI wrap each entry as `{"matcher": "...", "hooks": [{"type": "command", "command": "..."}]}` under the event key (omit `"matcher"` where none applies). Cursor lists `{"command": "..."}` directly under the event key, with `"loop_limit": null` on `stop` so shampoo's budgets — rather than Cursor's default limit of 5 — govern retries.
- **Trust requirements**: Codex CLI and Gemini CLI run project hooks only after a human trusts them (`/hooks`), and Cursor requires a trusted workspace; mention this in the setup PR description.
- **Compaction**: Cursor and Gemini CLI do not re-run `SessionStart` after context compaction; `shampoo-start` instructs the agent to re-read policies and the current task itself.

## 7. Verify and open a setup PR

1. Run every configured check command and `shampoo guard task`; fix any check that fails on the clean repository.
2. Create a branch (`git switch -c`), commit the setup, and open a pull request summarizing your configuration choices and any hook-trust steps required.
