# shampoo

> Lather, rinse, repeat.

A software factory that keeps coding agents building a project with humans out of the loop (HOOTL).

## How It Works

```mermaid
stateDiagram-v2
    [*] --> Editing: task taken
    Editing --> Editing: edit done / edit checks
    Editing --> TaskDone: task done / task checks
    TaskDone --> Review: review policies exist
    TaskDone --> PR: PR opened / PR checks
    Review --> Editing: must findings
    Review --> PR: no must findings, others resolved
    Review --> HarnessRepair: must findings do not converge
    PR --> Editing: PR checks fail
    PR --> Merged: auto-merge
    Merged --> [*]
    Editing --> HarnessRepair: budget exceeded
    HarnessRepair --> Editing: repaired
    HarnessRepair --> Human: repair budget exceeded
```

- **Gates at every step**: The agent's hooks load `.shampoo/policies/` at session start (`shampoo policies --json`) and run `shampoo hook edit` and `shampoo hook task` on every tool use and stop. Policy `must` findings and CI failures send work back to `Editing`; non-`must` findings (`task`, `imo`, `nit`) are settled without another review.
- **Automatic progression and merge**: `shampoo next` inspects git, GitHub, and a local ledger under `.git` to determine the next step — and auto-merges the PR via `gh` once every GitHub Actions workflow matching the changed files passes.
- **Bounded retries**: Check violations, slow runs, non-converging reviews, and open questions are tracked against budgets. Instead of retrying forever, repeated failures move work to `HarnessRepair` and escalate to `Human` only when repair attempts run out.

## What shampoo is not

"Humans out of the loop" brings to mind agents turned loose to finish a whole project at once. shampoo is nothing that grand, and does not aim to be:

- **A coding agent**: a model in a loop with tools that writes code. shampoo writes no code and calls no model; the agent the project already runs calls shampoo from its hooks and its own loop.
- **An autonomous agent**: one given a goal that decides how to reach it and sees it through. shampoo decides nothing about how the agent works; it tracks where the work stands so the workflow runs without a human.
- **An agent runner**: a tool that starts sessions, prepares worktrees or sandboxes, and keeps agents going task after task. shampoo starts and prepares nothing.
- **An orchestrator of agent teams**: a planner, coders, and reviewers as roles working toward a goal together. shampoo plans nothing, assigns no roles, and does not aim to get more done by running more agents.
- **A collection of skills or rules**: prompts, skills, and rule sets meant to make agents code better. shampoo ships only two skills to set itself up and run the loop, and a few recommended rules and policies as a start; what good work means stays the project's.
- **A human-in-the-loop workflow**: approving each step or every pull request. shampoo never gates work on approval; it asks humans through issues without waiting, and holds new tasks only when too many questions are open.

shampoo is a CLI that governs the loop. It keeps the workflow disciplined and improves it through budgets that show when the workflow itself, not the work, needs fixing.

## Prerequisites

- `git` (a GitHub repository with GitHub Actions)
- GitHub CLI (`gh`), authenticated (`gh auth login`) — used to inspect and merge PRs, check workflow runs, and open or query issues
- Linux (`x86_64`, `aarch64`) or macOS (Apple silicon); Go 1.27+ is only needed when building from source

## Installation

```bash
curl -fsSL https://raw.githubusercontent.com/toms74209200/shampoo/master/install.sh | bash
```

This installs the binary to `~/.local/bin/shampoo` (set `INSTALL_DIR` to change the directory). To build from source instead, run `go install github.com/toms74209200/shampoo@latest`.

Make sure `shampoo` is on your `PATH`, then download the skills into your agent's skills directory (for example, `~/.claude/skills/`):

```bash
curl -fsSL --create-dirs -o ~/.claude/skills/shampoo-init/SKILL.md https://raw.githubusercontent.com/toms74209200/shampoo/master/skills/shampoo-init/SKILL.md
```

```bash
curl -fsSL --create-dirs -o ~/.claude/skills/shampoo-start/SKILL.md https://raw.githubusercontent.com/toms74209200/shampoo/master/skills/shampoo-start/SKILL.md
```

## Usage

### 1. Initialize the repository

Run `/shampoo-init` once in the target repository.

The agent inspects your existing lint, test, coverage, commit, and CI setup, asks only about choices that remain open, writes `.shampoo/` and `tasks/` without overwriting existing files, merges shampoo's hooks into your agent settings, and opens a setup PR. Merge that PR before starting the loop.

### 2. Prepare tasks

Add tasks to your task source (by default, one Markdown file per task under `tasks/` with `## Done when` completion criteria).

### 3. Run the loop

Run `/shampoo-start`.

From here, the loop runs hands-off — picking a task on a new branch, checking edits and stops via hooks, running policy reviews, opening a PR, fixing failed CI runs, **auto-merging the PR via `gh`** once expected workflows pass, and moving on to the next task until none remain.

### 4. Step in only when asked

- **Question issue opened**: When an agent cannot settle a trade-off, it picks an option, opens a GitHub issue (`shampoo ask`) with the background, decision, alternatives, and trade-offs, and keeps working without waiting. Reply and close the issue whenever convenient.
- **Loop paused (`wait-for-human` / `hand-to-human`)**: Work pauses when too many question issues are open, workflow reviews fail repeatedly, or a branch exhausts its repair budget. Close the open issues or finish the handed-off branch, then run `/shampoo-start` again.

## Documentation

- [Design Document](docs/design.md)
- [Development Guide](docs/development.md)

## License

[MIT License](LICENSE)

## Author

[toms74209200](https://github.com/toms74209200)
