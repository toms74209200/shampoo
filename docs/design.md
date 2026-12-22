# shampoo: A Software Factory — Design Doc

> Lather, rinse, repeat.

- Status: Draft
- Created: 2026-11-17
- Name: `shampoo`

shampoo is a software factory: it keeps agents building a project with humans out of the loop (HOOTL). It is not tied to a particular project; a project plugs in its own checks and task sources. jeer is its first project.

| Part | Question |
|---|---|
| I. Why | Why build this? |
| II. What | What does the factory do, and what must it satisfy? |
| III. Usage | How does a project use it? |
| IV. Solution Design | How is it built? |

---

# Part I. Why

## 1. Motivation
When implementation becomes cheap, verification becomes most of the work (one practitioner reports about 70% of daily tokens going to verification [1]). Agents can write code fast; what limits them is whether their output can be trusted, and that depends on deterministic checks running at the right moments.

Today a human sits in that loop: assigning tasks, judging whether work is done, merging, and repairing the harness when it breaks. shampoo takes the human out of the loop. Humans set direction and review asynchronously; the loop keeps running without waiting for them.

Stronger or more numerous agents do not make an unattended loop trustworthy; without gates on every step, they only produce unverified changes faster. And strict gates alone are not enough: with no human there to tell bad work from a faulty check or an unclear policy, an agent retries against a broken workflow forever.

---

# Part II. What

## 2. The SDLC as a state machine
The whole development lifecycle is a state machine. Work moves between states through transitions, and checks are the guards on those transitions. A check runs when, and only when, the transition it guards is attempted. There are no calendar-based runs.

```mermaid
stateDiagram-v2
    [*] --> Editing: task created
    Editing --> Editing: edit done / edit checks
    Editing --> TaskDone: task done / task checks
    TaskDone --> Review: policies for review exist
    Review --> Editing: must findings
    Review --> PR: no must findings, others resolved
    Review --> HarnessRepair: must findings do not converge
    TaskDone --> PR: PR opened or updated / PR checks
    PR --> Editing: PR checks fail
    PR --> Merged: auto-merge
    Merged --> Milestone: milestone done / milestone checks
    Milestone --> [*]
    Editing --> HarnessRepair: budget exceeded
    HarnessRepair --> Editing: repaired
    HarnessRepair --> Human: repair budget exceeded
```

Review is a phase, not a check: it exists only when a policy is marked for review (§5.2). An agent reviews the task's change against those policies. `must` findings, where the change breaks a policy, send the work back through Editing; other findings are settled without another review. The task reaches the PR once a review has no `must` findings and every other finding is resolved. The `must` findings of one review after another should converge: a review whose `must` findings do not drop charges the task's review-convergence budget (§5.2).

Triggers do not add a schedule: an observed trigger creates a task, which enters the machine at Editing like any other.

## 3. Budgets
Transitions are governed by budgets, in the manner of SRE error budgets. When to escape, stop product work, or fix a check is decided by which budget is exceeded, not by ad hoc rules.

| Budget | Charged by | When exceeded |
|---|---|---|
| Workflow failure | Failures caused by the harness rather than the work: tool crashes, oracle nondeterminism, flaky tests | Repair the harness |
| Time | A check's run time, against its test size's time limit [2] | Reorganize the check |
| False positive | Exceptions to a check | Fix the check |
| Human review | Questions to a human that are still open | Take no new task until they are answered |
| Repair | Each entry into harness repair within a task | Hand the task to a human |
| Review convergence | A review within a task whose `must` findings are not fewer than the previous review's, or a review with `must` findings beyond `max-reviews` reviews of the task | Repair the policies of the `must` findings |
| Workflow review | Recent merged tasks that asked a human, entered harness repair or were found costly by the project's check | Review the workflow; when reviews keep failing, hand it to a human |

Charging the right budget requires telling a task failure (the check found a problem in the work) from a workflow failure (the harness misbehaved). Every check reports which one it is.

The share of pure code, the small-test coverage of the whole code base, is reported on every PR. Adding side effects lowers it, by an amount that depends on the code base's size: the same addition moves a small code base's share much more than a large one's. A drop of more than one standard deviation, √(p(1−p)/N) with p the base's share smoothed as (covered + 1) / (total + 2) and N the head's statements, charges the budget of the rule that judges it.

Initial values are guesses and are adjusted from observation.

### 3.1 Units, windows and urgency
Budgets work as SRE error budgets do: urgency comes from how fast a budget is consumed, not from each failure on its own.
- **A rule's budget is part of the rule.** Its unit is a violation of the rule, and its window is counted in runs of the rule's check, not in time: there are no calendar-based runs. A check run on every edit, such as small tests, moves through its window fast, so a failure that persists over a few runs burns quickly. The rule gives its limit as counts — how many violations it allows in how many of the latest runs, such as 2 in 20: the share is the limit and the runs are the window
- **A limit of zero violations tolerates nothing**: any charge triggers a stop at once, whatever the rate, for checks where one failure stops everything, such as a deploy
- **Actions follow the burn rate**, the share of the limit consumed over the share of the window elapsed, so that budgets of different rules compare on one scale. A fast burn escapes or stops work; a slow burn, through the window, leads to review or a task. A rule writes both in counts: its budget, whose use in full is the slow burn and is reported, and its stop, the fast burn that sends the work to harness repair. shampoo computes burn rates from the counts to compare rules
- **A rule's budget is counted by transition.** `edit` and `task` both start from Editing: a violation at `edit` is feedback in the middle of the work, since a change spread over files fails until it is complete, while a violation at `task` means work was claimed done when it is not. So each transition a rule guards has its own budget and stop, counting the violations at that transition only. A rule writes `budget` and `stop` either as one count for every transition it guards, `budget = { violations = 2, runs = 20 }`, or as a table from transitions to counts, `[budget]` with `edit = { violations = 10, runs = 20 }`; a transition left out takes the default:

  | Transition | Budget | Stop |
  |---|---|---|
  | `edit` | 10 in 20 runs | 8 in the latest 10 runs |
  | The others | 2 in 20 runs | 2 in the latest 5 runs |
- **The budgets shampoo charges itself** (workflow failure, time, human review, repair, review convergence, workflow review) are not written on a rule; a project sets their limits in `.shampoo/settings.toml`. For the states of the state machine (§2) that retry before escalating (`[state-machine.harness-repair]`, `[state-machine.review]`, `[state-machine.workflow-review]`), `max-failed-attempts` is how many failed attempts the state allows before moving on, such as `[state-machine.harness-repair]` before handing the task to a human
- **The time budget is counted by check**, over the check's latest runs at any transition, since its run time does not depend on the transition. A run longer than its test size's limit is a charge; the limits are 60 seconds for small, 300 for medium and 900 for large [2], and a project overrides them as `max-seconds` in `[test-sizes.<size>]`. Its budget is 2 charges in 20 runs and its stop 2 in the latest 5 runs by default, so that one run slowed by the machine does not stop the work; a project overrides them as `budget` and `stop` in `[time-budget]`, written as a rule's counts, such as `stop = { violations = 1, runs = 1 }`. Reaching the stop sends the work to harness repair, to reorganize the check
- **Workflow failures are counted by rule**, over the rule's latest runs at any transition, apart from its violations: a violation calls for fixing the work, a workflow failure for repairing the check or its judge, so a stop states which budget was exceeded. Its budget is 2 workflow failures in 20 runs and its stop 2 in the latest 5 runs by default; a project overrides them as `budget` and `stop` in `[workflow-failure]`, written as a rule's counts. Reaching the stop sends the work to harness repair
- **The exceptions of a check are the violations it lets pass**, through the tool's own exception with a written reason, such as `//nolint:<linter> // <reason>`. The tool does not report them, so only the check that runs it can count them: a rule that allows exceptions declares the file its check writes them to, one line per exception, and its limit, `exceptions = { file = "out/exceptions/lint.txt", limit = 3 }`, 3 by default. The count is a stock: the lines in the file after the check's latest run. More exceptions than the limit send the work to harness repair, to fix the check rather than add exceptions; a declared file the check did not write is a workflow failure

Budgets come in four kinds. Each is attached where it is counted, by default where it always applies, with a default limit that a project overrides:

| Kind | Counts | Attached to | By default | Default limit |
|---|---|---|---|---|
| Rate | Violations in the latest runs of the check at one transition | Rule and transition | Every rule, at every transition it guards | 10 in 20 runs at `edit`, 2 in 20 at the others |
| Stock | Open items at a time, such as exceptions to a check or questions to a human | Rule (exceptions), repository (questions) | Rules that declare exceptions; human questions always | 3 |
| Count | Charges within a unit, such as entries into harness repair or non-converging reviews in one task | Task (repair, review) | Always, by shampoo | 3 (repair), 2 (review) |
| Time | One run's duration, against the limit of its test size [2] | Check | Every check | Its size's limit |

Budgets are kept apart from rules only when one turns out to be shared.

### 3.2 Drift
What no rule catches can still pile up: each run within every limit, the process slowly worsening. The ledger records process metrics per task and PR: rework (failed guard attempts until merge), each check's run time, open exceptions (§3.1), the share of pure code, escapes and workflow failures, and where the time went: until the merge, in CI and in reviews (§12).
- **Each metric is watched against its own history**, on control charts (EWMA, CUSUM) that catch a small shift that persists, which a threshold per run misses
- **The whole is watched too**: an outcome metric, rework until merge, and the metrics' joint shift (a multivariate chart such as Hotelling's T²). Metrics can each stay within bounds while worsening together, and improving one can worsen the whole
- **A drift creates a task** to review its cause; the metric that shifted points to where to look

## 4. Requirements for HOOTL
The loop must keep running with no human present. That requires:

| Requirement | Why |
|---|---|
| Task supply | The next piece of work must appear without a human assigning it |
| Agent launch | Each task gets an agent session that no human starts. Agent mechanisms provide it (sessions, subagents, worktrees, scheduled runs); shampoo says what to do next, not how agents are set up |
| Auto-merge | Work that passes the PR checks merges without waiting for a human |
| Failure classification and the workflow-failure budget | A broken harness must not be retried forever as if it were a task failure |
| Self-healing | Escapes become harness-repair tasks for an agent. A human is reached only when the repair budget is exhausted |
| Asynchronous human review | Whether a human should look is the agent's call, by the policies, not a fixed kind of change. The agent asks without waiting; only too many open questions stop new tasks |

## 5. Principles for checks
- **A check failure always sends the work back.** No warnings
- **False positives pass only through an explicit exception with a written reason**, counted against that check's budget
- **Exceeding the budget means fixing the check**, not adding exceptions
- **Checks follow test sizes [2].** A check's size decides the earliest transition it can guard: small from edit done, medium from task done, large from PR
- **Checks are added when a trigger is observed**, cheapest first, and reorganized on cost (run time, failure cost). A check is not removed for catching nothing: catching nothing does not show it is ineffective
- **An agent that changes the checks judging its own work asks a human**, as the policies say, and goes on (§5.3)

### 5.1 Acceptance tests
Tests come in two kinds, and only one of them belongs to the implementation:

| Kind | Role | In the same task as the implementation |
|---|---|---|
| White-box (small) tests | The implementer's own design artifacts; they depend on internal structure | Yes |
| Feature specs and black-box (acceptance) tests | The spec, made executable: checks that judge the implementation | No |

- **An implementation task never changes acceptance tests.** This follows from the rule above: an implementation that may rewrite its acceptance tests can pass anything
- **A behavior change starts with a spec-change task.** It updates the feature specs and acceptance tests, and asks a human where the policies say so (§5.3). Implementation tasks follow it
- **A scenario's content is its name and steps.** Its tags are not content
- **A scenario carries `@sha:<hash>`** of its content, which identifies the scenario as defined. A scenario without `@sha`, or whose `@sha` does not match its content, is new or changed, and carries `@skip`, written by whoever changes the spec: it is not run, so a spec change can land before its implementation. The implementation removes `@skip`, changing tags only. `@sha` is recorded by CI, never by hand: when feature files change, CI writes it on every scenario whose `@sha` is missing or does not match, after the check below, and commits
- **A change to feature files is checked on its own, statically**: every scenario whose `@sha` is missing or does not match carries `@skip`. No test runs for it
- **A commit that changes scenario content changes no production code**
- **A scenario with a matching `@sha` and no `@skip` that fails is a regression**: a task failure, sent back
- **Acceptance coverage shows what skipped scenarios leave untested.** Acceptance tests run against a binary built with `-cover`
- **When a spec change missed something** (e.g. a format change also breaks another command's tests), the implementation cannot satisfy both, so its violations exceed the rule's budget and send it to harness repair. The repair is another spec-change task. An implementation agent that finds the spec wrong does not edit it; it escapes and proposes the spec change

### 5.2 Rules and policies
| Term | Definition |
|---|---|
| Rule | A categorical constraint on the work: it must hold. Its violation fails the transition and sends the work back |
| Check | The implementation of rules: a deterministic executable run at a transition, leaving results for judges (§7) |
| Judge | A rule's decision on its check's results: pass, task failure, workflow failure or a charge to the rule's budget (§3, §7) |
| Policy | Guidance that the harness puts into the agent's context. No check detects its violations; it takes effect only as far as the agent follows it, and, when marked for review, as far as a review finds them |

- **The harness puts policies into the context at fixed times**: all policies when a session starts or is cleared, and all of them again after the context is compacted. The agent does not choose whether to load them. The agent mechanism does it, a hook of the agent at the start of a session and after compaction whose output enters the context, such as Claude Code's `SessionStart` on `startup`, `clear` and `compact` [3], calling `shampoo policies`
- **A policy may carry a code example**: written inline, a reference `path#L<start>-L<end>` at a fixed commit, or none
- **Every rule passes on every code example.** A rule that fails on one contradicts the policy, and the rule is fixed
- **A policy may be marked for review** (`review = true`). If any is, the state machine has the review phase (§2): before the PR, an agent reviews the task's change against the marked policies, without a human. Which agent runs the review is up to the agent setup; any requirements on it, such as the model or that it not be the agent that did the work, are set by the project in `[state-machine.review.requirements]`, and shampoo passes them through unchanged
- **A finding has a severity.** Only `must` starts another review; a review round on a case outside the task or on wording costs as much as one on a broken policy, so the agent that did the work settles the rest itself. The severities and their fields are shampoo's, not the project's, since what each does is part of the state machine:

  | Severity | Meaning | Fields | Starts another review |
  |---|---|---|---|
  | `must` | The change breaks a policy | `policy`, `at`, `evidence`, `fix` | Yes |
  | `task` | A case outside what makes the task done | `title`, `cases` | No |
  | `imo` | Another design | `alternative`, `tradeoff` | No |
  | `nit` | Wording or layout | `fix` | No |

  All fields for the severity are required, and no others are allowed, except two on a `must` finding (below): `repeats`, the id of a `must` finding of the previous review of the task (naming anything else is rejected), and `caused_by`, a list of one or more locations like those of `at`. `policy` names a policy marked for review, and `cases` is a list of strings. Text fields, including each case, are at most `[state-machine.review.findings] max-comment-length` characters (default 500), so that evidence, fixes, alternatives and cases stay apart rather than mixed in prose. `[state-machine.review] severities` lists the severities in use (default all four); `must` cannot be left out
- **A `must` finding says where in the change it is.** `at` is a list of locations in the change, since a finding may span several: file lines (new side by default, or old side for a removed line) or commits, such as a commit that mixes two changes. What lies outside the change was not broken by it, so it is a `task` finding, not a `must`, unless the change causes it: a violation at a line the change leaves as it is, such as a caller of a function whose result the change alters, names in `caused_by` the locations in the change that cause it. `at` may then lie outside the change, and every location in `caused_by` lies in it. Without `caused_by` on a location in the change, such a finding would be recorded only as a `task` finding, which hides a violation the change causes, or only after the agent touches those lines first, which costs a round
- **Late `must` findings are rejected.** From the second review of a task on, a `must` finding located only at lines the changes since the previous review did not touch is rejected as late. It was there to find before, and finding it now costs a round. Commits are not compared, since agents remake commits and SHAs change. `[state-machine.review.findings] no-late-must = false` turns this off; the review-convergence budget still bounds the rounds. A `must` finding that repeats one of the previous review's, named by `repeats`, is not late: a finding left unfixed, or kept after a dispute, was found in time. A `must` finding with `caused_by` is judged by its cause instead of `at`: it is late when the changes since the previous review touched none of the locations in `caused_by`
- **The agent that did the work may dispute a `must` finding** when it reads the named policy otherwise. It records the dispute and its reason with `shampoo review --dispute`, instead of fixing the finding. A dispute does not drop the finding: the next review is told the dispute and its reason, and settles it. It keeps the finding by recording it again with `repeats` naming it, or withdraws it by leaving it out. A finding kept after a dispute cannot be disputed again. A dispute costs a review, not a harness repair: it counts for convergence and `max-reviews` like any other review, so disputes that keep a review going still end in harness repair
- **The reviewing agent records its own findings.** `shampoo review` rejects findings that break the rules above, naming every violation, and the reviewing agent fixes and resubmits them. Findings do not pass through the agent that did the work, so what is recorded is the reviewing agent's own
- **shampoo writes what the reviewing agent is given.** The agent that did the work launches the reviewing agent under the requirements and gives it the `prompt` that `shampoo next` returns, unchanged. The prompt names the policies, the severities in use and their fields, the change to review as two trees for `git diff`, and how to record the findings. From the second review on, the change is the one since the previous review, from the tree that review saw, and the prompt also carries the previous review's findings with their resolutions and disputes: the review looks at whether its `must` findings are fixed, settles each dispute, and looks at what the fixes changed. It records a `must` finding left unfixed or kept after a dispute again with `repeats`. Trees, not commits, since agents remake commits. An agent that writes the reviewer's prompt itself drops or rewords what the review is held to, and leaves the reviewing agent to guess what changed since the previous review
- **Findings other than `must` are resolved by the agent that did the work.** It accepts or declines each `task`, `imo` or `nit` finding with `shampoo review --resolve`: accepting a `task` finding adds a task to the task source, and accepting an `imo` or `nit` finding changes the work. The task opens its PR once a review has no `must` findings and every other finding is resolved. A change after that, such as for an accepted `imo` or `nit` or a fix for CI, is not reviewed again. While a review with `must` findings has unresolved other findings, another review is not asked for until they are resolved. Once they are, another review is asked for when the tree or commits changed or a `must` finding was disputed
- **Only `must` findings send the work back and count for convergence.** A review with `must` findings returns the task to Editing: the agent gets them from `shampoo next`, changes what they call for, passes the task guard again, and, once any other findings are resolved, is reviewed again. What is watched is the curve of `must` findings over the reviews of a task, not their number. A review whose `must` findings are not fewer than the previous review's charges the task's review-convergence budget; more charges than `[state-machine.review] max-failed-attempts` (default 2) send the work to harness repair, as an entry counted by the repair budget. `must` findings that do not converge show a policy that does not settle what to do, so `repair-harness` names the policies of the latest review's `must` findings, and the agent clarifies them so the work and the review settle on the same reading. `must` findings that keep dropping charge nothing, bounded by `[state-machine.review] max-reviews` reviews of the task (default 5): a review with `must` findings beyond that does not converge either and sends the work to harness repair the same way
- **Findings are also statistics.** Each finding is recorded in the ledger with its severity, and each `must` finding with its policy, as are how the others were resolved and which `must` findings were disputed and found again (§12), so a policy often found violated shows in the statistics as a candidate for a rule or for repairing the harness (§3.2). Whether a review met its requirements is not checked; how well reviews work is read from the statistics
- **Policies and rules are defined independently**, in the project's configuration (§7). shampoo applies no defaults at run time: their content is the project's own. `shampoo init` writes recommended rules once, as a starting point (§7.1); from then on they are the project's to change

### 5.3 Asking a human
- **An agent asks a human when it cannot settle a decision, or when the policies say so.** Because the agent makes that call, it is probabilistic rather than fixed by the kind of change: a human who must look at every change of a given kind is back in the loop. The agent decides, goes on, and asks
- **How to ask is shampoo's, when to ask the project's.** `shampoo policies` ends with shampoo's own section on asking, so every agent knows it from the start of its session; a project adds its own occasions as policies
- **A question is a GitHub issue opened by `shampoo ask`**, so that its form does not depend on the agent, and so that shampoo records it, with the task that asked (§12). shampoo tells its issues by that record, not by a label, since a project may not be able to create labels. The agent does not wait for the answer; the human answers in the issue, and the answer is feedback for later tasks
- **A question is decided from the issue alone.** Its reader has not followed the work, and the branch is deleted after the merge, so the agent gives, all required: a title, one line of at most 72 characters; the background, what the task is, what was found and why it forces a decision; the decision; how else it could be built; the trade-offs, such as ease of use; and references, such as files with lines, issues, PRs and docs. `shampoo ask` refuses a question that lacks any, naming every missing or invalid field at once, and a question that takes more than 40000 bytes of the issue, since GitHub holds at most 65536 characters in one. shampoo adds what it can tell itself: the branch, the commit, and the paths changed from the merge-base, at most 20 and at most 15000 bytes, with the number of the others, so that what shampoo adds never makes a question too long. It adds paths, never the contents of files
- **Open questions are a stock** (§3.1): the recorded questions whose issues are still open. When more than `[human-review] max-open` (default 3) are open, `shampoo next` hands no new task and says to wait for a human, with the questions. Work on a task already taken goes on

### 5.4 Reviewing the workflow
Asking a human and repairing the harness are each right once, and wrong as a habit: a policy that asks too often keeps a human in the loop, and a harness repaired again and again is unstable. Neither shows in one task, so they are counted over the latest merged tasks, from the statistics (§12), and the workflow itself is reviewed, as harness repair is for one task.
- **When to review:** among the latest `[state-machine.workflow-review] tasks` merged tasks (default 20), more than `max-questions` asked a human (default 10), or more than `max-repairs` entered harness repair (default 10). Only tasks merged after the latest workflow review count, so that a review is judged by the tasks after it, not by those that led to it
- **A task that cost too much** reviews the workflow too: a task cut too large or across what the work needs shows in its tokens before it shows in anything else. shampoo gives the telemetry and the project the rule. shampoo records what each merged task used, its tokens, its changed lines and its kind, and where its time and work went (§12), and judges none of it, neither by a limit nor by a signal, since how tokens weigh against lines, and which kinds of task compare, differ by project. The project names a check of `.shampoo/checks/` as `[state-machine.workflow-review] cost-check`; no rule points to it, so no guard runs it. `shampoo next` runs it once for each task merged after the latest workflow review and not judged yet, the latest `tasks` at most, before it hands a new task, with `<records>` in its command replaced by the path of a file of the records of the merged tasks, one JSON object a line as in the statistics, the task to judge last. Exit 0 lets the task go, and 1 finds it costly; anything else is the check misbehaving, so `shampoo next` exits 2 with its output and judges the task again next time. Without `cost-check`, no task is costly
- **What to do:** `shampoo next` says to review the workflow instead of handing a new task: `review-workflow`, with the tasks that asked, those that repaired and those that were costly, each of these with the check that found it and what it printed; for a costly task, the agent also looks at how the task source cuts the tasks. It records the review in the statistics when it says so, with what it was raised for: `asked`, `repaired` or `costly`, whichever exceeded its limit, with the tasks, their count and the limit at that time. The agent looks at the policies, the settings and the checks for what made them ask or repair, and changes what needs changing, as a task like any other. Work on a task already taken goes on
- **The effect of a review** compares the first 10 tasks merged after it with those merged before it, the latest `tasks` (at least 10), and only tasks that no other review lies between, so that the effects of two reviews are not mixed: before it, those since the previous review, and after it, those until the next. A review handed to a human bounds them as well, and so does one recorded by an earlier version, since each may have changed the workflow. It compares each measure the statistics hold per task: questions, repairs, attempts, violations, findings, the run time of checks, tokens by kind and changed lines, and, of the telemetry (§12), `lead-time`, `pr-time`, `ci-time`, `review-time` and the totals of `failed-ci`, `workflow-failures` and `disputes`. Of these only questions and repairs judge a review (below); the others are shown. `exceptions`, `severities`, `resolutions` and `kept` are not compared, since fewer of them is not plainly better: an exception stands with its reason, a review that finds more may be the better one, and a resolution or a finding kept says how a finding was settled. What a line does not tell is not known, and not 0. The three totals are left out of a line when they are 0, so they count as 0 in a line that carries any telemetry, and as not known in one that carries none, which an earlier version may have written. Each value counts as log(1+x), since these counts are skewed. A difference of the means beyond three standard errors (Welch) is `improved` when it fell and `worse` when it rose, and anything else is `unchanged`. With fewer than 10 values on either side there is no effect, so two reviews less than 10 tasks apart have none between them. The tasks of workflow reviews are left out, since they do not compare with the others (§12). `shampoo next` gives the effect of the latest review, a human's included, as `effect`, with `take-task` and `review-workflow`.
- **A failed review** is one that did not improve what it was raised for: the questions when raised for `asked`, the repairs when raised for `repaired`, and both when raised for both. Where no effect tells, it failed when a review is raised for the same again within `tasks` merged tasks (at least 10), and did not when none is. That is so for `costly`, which the project judges and shampoo has no measure of, and for a review with another before 10 tasks. Without it, one costly task after another would review the workflow forever and never reach a human. A review raised for something else does not make the one before it fail. Each review is judged once, and the judgment is recorded in the statistics (§12). A review not judged yet neither counts as failed nor ends the row, and one recorded by an earlier version, without what it was raised for, is not judged
- **When reviews keep failing:** a failed review alone stops nothing. When the workflow is due for review again and more reviews in a row than `max-failed-attempts` (default 3) failed, `shampoo next` hands the workflow to a human instead. The row ends at a review that did not fail, at a human review, and where no review follows within `tasks` merged tasks (at least 10): the tasks then kept within the limits for a whole window, and a moderate improvement, which so few tasks record as `unchanged`, must not add up over months. To hand it over, it opens an issue, records it beside the questions (§12) and in the statistics as a review, and says to wait for a human. While such an issue is open, it hands no new task; closing it lets the work go on, counted afresh
- **The issue holds what the human decides by**, since shampoo already has it: how many reviews in a row failed, what each was raised for and its effect, how many tasks each limit counted, and, for each task, what the statistics and the issues shampoo opened (§12) recorded: the questions with their issues, the repairs with the violations per rule and the `must` findings per policy, and for a costly task its tokens by kind, its changed lines and what the cost check printed, cut to its first 2000 bytes. It says where to look for the cause. GitHub holds at most 65536 characters in an issue, so the tasks that do not fit are left out whole, and each list says how many

## 6. Non-goals
- Project-specific checks: these come from the project (§7)
- Replacing CI or the code host: shampoo drives GitHub and GitHub Actions rather than reimplementing them. Where one of their mechanisms falls short for agentic coding, shampoo has its own instead of depending on it: auto-merge (§10)
- What agent mechanisms or the development platform already do: shampoo takes on only what neither covers, for agentic coding, and most of it is managing the SDLC as a state machine (§2, §10)
- Running on several machines: what shampoo keeps beside git (§12) lives in one clone, shared by its worktrees, so budgets, statistics and questions are counted per clone. Agents run on one host, each in a worktree of its own; to work from several machines, that host is one they all reach, such as a machine in the cloud

---

# Part III. Usage

## 7. What a project provides
A project provides these in `.shampoo/`, one file per item, named by its id:
- **Rules** (`.shampoo/rules/`), each with the transitions it guards, the paths whose changes start it, the id of its check, its judge, its budget and, if it allows exceptions, where its check writes them (§3.1); a rule without a check states why, as `unchecked`, and may name the paths it is about
- **Checks** (`.shampoo/checks/`), each with its command, its test size and the checks it needs
- **Settings** (`.shampoo/settings.toml`), optional: shampoo's own settings by bounded context, such as the limits of the state machine (§3.1)
- **Policies** (`.shampoo/policies/`), each with its code example, and whether it is used in review (§5.2)
- **Task source** (`[orchestrator] tasks` in the settings): the URI of where the tasks are, a URL or a path, such as an issue list, a `todo.md`, or `tasks/` with one file per task and what makes it done, the default of the skill `shampoo-init` (§7.1). shampoo checks that it exists and hands it to the agent, which reads it, takes a task and marks it done there; shampoo does not parse it. Instructions in natural language go in a file it points to

aoni, which adds human gates to the same loop, reads the same `.shampoo/`, so that a project can move between the two. shampoo ignores what only aoni acts on, rather than refusing the file it is in: a rule's `human_review`, and `[state-machine.human-review]` in the settings. In a judge, `applies` and `not-applies` say whether a rule's human review applies to the change, which is a pass to shampoo; a rule whose judge gives nothing else but a workflow failure guards nothing here, so its check is not run. Any other key shampoo does not know is still refused, so that a mistyped one does not pass unseen.

A check runs; a judge decides. A check only leaves results (its exit code, its output, the files it writes). A judge maps them to pass, task failure, workflow failure or a charge to its rule's budget: either the check's exit code through a mapping, or a command run on the check's results, through a mapping of that command's exit code.

A guard:
1. Selects the rules that guard the transition and whose paths cover what changed
2. Runs their checks once each, in the order of `needs`. Rules pointing to the same check share its run
3. After each check, judges every selected rule pointing to it, and skips the checks that need it if it failed
4. Stops when a judgment reaches a stop and sends the work to harness repair: the remaining checks are not run

A check that needs a failed check is skipped, since its result would only repeat that failure; the checks that do not need it still run.
- **A check failed** when a selected rule judges its exit code as a task failure or a workflow failure, or when no selected rule judges its exit code and it is not zero. A charge to a budget is not a failure, and a violation found by a judge command is in its results, not a failure of the check: neither skips anything
- **Skipping is transitive**: a check that needs a skipped check is skipped too. The report names each skipped check and the check whose failure skipped it
- **A skipped check does not run**, nor do the judge commands of its rules; its exceptions are not counted and its time budget is not charged
- **The rules of a skipped check are not judged when a rule of the failed check already fails the transition**: the failure is charged once, to that rule
- **They fail when no rule of the failed check does**, since the transition would otherwise pass with checks that never ran. Every rule skipped by that failure is judged and charged to its own budget: a task failure when the failed check exited 1, a workflow failure otherwise, so that repeated failures still reach a stop. The report has the failed check's output

The state machine (§2) is shampoo's own. Its transitions are bound to the agent's hooks, CI and GitHub, so a project names them (`edit`, `task`, `pr`, `milestone`) and does not define them.

### 7.1 Adopting shampoo
What a project provides depends on the project: its linter and its configuration, how it runs tests and measures coverage, its CI and how it merges, the form of its commit messages. So adopting shampoo is split between an agent, which finds out and decides, and `shampoo init`, which writes what was decided:
- **The skill `shampoo-init`** guides an agent through it, up to the point where shampoo runs: it looks at what the project already does and at what a reference repository does, assembles the checks from them, calls `shampoo init` with them, wires the agent's hooks to shampoo (§10), and runs the guard to see it pass. **The skill `shampoo-start`** is for every session after: it says how to work through `shampoo next` (§11), which action to take for each answer, and when to stop. Both are written for any agent that reads skills, live under `skills/` in this repository, and are installed by `install.sh` with the binary, from the same release, so that a skill never names a command the binary does not have
- **What the project and its references already do comes first.** A rule needs a concrete check, and a repository shows one in what it does, whether it uses shampoo or not: its linter and that linter's configuration, how it runs its tests and measures coverage, its CI workflows, its commit conventions. The agent assembles the checks of the recommended rules from those of the project itself, then from those of the reference repository, adapted to the project; the recommended rules only give what to check, not how. A reference repository set up for shampoo is better still: its rules, checks and policies are carried over, adapted, including those that are not recommended. `shampoo init` keeps every file that exists, so what was carried over stays
- **The agent decides what the repositories settle, and asks only what they do not**: where they leave a choice open, or where setup would change the project's CI (including `.github/workflows/`) or the way PRs merge; all such questions at once, each with the agent's proposal, so that setting up is not a dialogue. When told to set everything up hands-off, the agent asks nothing and decides it all; what it decided goes in the description of the PR that adds the setup
- **`shampoo init` writes what was decided**, without judging it: the checks it is given and their recommended rules, the recommended policies, and the task source in `.shampoo/settings.toml`. It writes only `.shampoo/`, nothing of any agent's: how an agent calls shampoo is the agent's own mechanism, which the skill wires (§10). A recommended rule whose check is not given is not written. It never overwrites a file that exists, so it can run again on a project already set up. When no policy is marked for review, it warns on stderr that there is no review phase (§2)
- **The recommended rules are those every project has a use for**, each guarding its transitions with the default budgets (§3.1). How long a check may run needs no rule: the time budget (§3.1) applies to every check

  | Rule | Statement | Transitions | Its check |
  |---|---|---|---|
  | `lint` | The code passes the project's linter | `edit`, `task`, `pr` | `lint`; its exceptions, if it writes them (§3.1) |
  | `small-tests` | Every small test passes | `edit`, `task`, `pr` | `small-tests` |
  | `coverage` | Small-test coverage is at least the project's threshold | `task`, `pr` | `coverage`, which fails below the threshold (80% is a start) |
  | `commit-message` | Every commit message follows the project's format | `pr` | `commit-message`, given the commit as `<commit>` |

  Acceptance tests are not recommended: whether a project has them, and how, is its own
- **The recommended policies are mistakes agents often make**, each marked for review, so that a project set up by `shampoo init` has the review phase:

  | Policy | Guidance |
  |---|---|
  | `tests` | As many small tests as possible; code with side effects is tested by medium or larger tests, written knowing their cost; DAMP over DRY; Arrange-Act-Assert |
  | `functions` | No function that adds nothing: a wrapper used in one place, or one that only calls one level down |
  | `comments` | No comment that restates the code |
  | `errors` | No error ignored or only logged |
  | `scope` | No change outside the task, such as refactoring or reformatting on the way |
  | `reuse` | No new code for what the project or its dependencies already do |
  | `assertions` | No test that asserts nothing or restates the implementation |
  | `overfitting` | No code written only to make a test pass, such as a hard-coded value or a branch for the test's case |
  | `dead-code` | No code, argument or setting left unused |
  | `pull-requests` | A pull request is one task, kept small: what can merge on its own is a pull request of its own |

  Guarding against states the code cannot be in is not a policy: whether a state can occur is for the types to settle, such as a type that only a parse function makes, not for guidance to judge case by case

## 8. Commands
- `shampoo next`: the orchestrator. Says what to do next from the current state (§11), as a JSON object naming the action and its details, such as `{"action": "open-pr", "branch": "task/add-readme"}`, readable by agents and by scripts that run them, and open to new fields without breaking either; merges what its own auto-merge allows. Whoever runs the agents calls it
- `shampoo next --wait [--timeout <duration>]`: asks as `shampoo next` does, again and again while the action is `wait`, so that nobody watches the PR's checks: it merges the PR itself once they pass and prints `merged`, or prints whatever other action comes, as one JSON object. Any other action is printed at once, `wait-for-human` and `hand-to-human` included, since they need a person
  - **Between two checks** it sleeps for 30s, doubled each round up to 10m, drawn at random between half of that and the whole. Before each sleep it writes one line to stderr: the workflows it waits for and when it checks again
  - **A round that fails ends the wait** with its error and exit code, a call to GitHub included; run again, it goes on waiting. Waiting longer than `[orchestrator] max-wait-minutes` (§10) is such a failure, and it does not sleep past it
  - **`--timeout`**, a duration such as `30m` or `1h30m`, bounds the wait: it checks once more when the time is up, and if the action is still `wait`, prints it and exits 0. Without it the wait has no limit of its own. A duration that is malformed or not positive, or `--timeout` without `--wait`, is a usage error on stderr and exits 2
  - **`SHAMPOO_WAIT_SCALE`** in the environment, a positive number (default 1), multiplies the intervals, but neither limit, so that tests do not take minutes. Any other value is a workflow failure. Only `--wait` reads it
- `shampoo guard <transition>`: runs the guard for a transition (`edit`, `task`). Exits 0 on pass, 1 on a task failure, 2 on a workflow failure, 3 when a stop sends the work to harness repair, and 4 when failed repairs exceed their limit. For a human or an agent running it by hand; it does not read stdin
- `shampoo hook <transition>`: runs the guard for a transition as an agent's hook calls it: reads the hook's input as JSON from stdin, which the hook writes and closes, and prints its answer for the hook as one JSON object (§10). Called by hooks
- `shampoo policies`: prints every policy, its text and its code example, then shampoo's own section on asking a human (§5.3), for the hook that puts them into the agent's context (§5.2). With `--json`, it prints them as one JSON object for that hook (§10)
- `shampoo ask`: asks a human (§5.3), read as JSON from stdin: `{"title": "...", "background": "...", "decision": "...", "alternatives": "...", "tradeoffs": "...", "references": ["..."]}`, none empty. A question with missing, invalid or unknown fields exits 2 with all of them named. Opens the issue, with the state of the work added, records the question in the ledger for the current branch and among the issues shampoo opened (§12), and prints the issue's URL
- `shampoo init`: sets up shampoo in a project (§7.1), read as JSON from stdin: `{"tasks": "...", "checks": {"<rule>": {"command": "...", "size": "small", "paths": ["..."], "exceptions": "..."}}}`, each key a recommended rule, each `command` not empty; `size` (default `small`), `paths` (default all) and `exceptions` (for `lint` only) are optional. Writes `.shampoo/settings.toml` with the task source, `.shampoo/checks/<rule>.toml` and `.shampoo/rules/<rule>.toml` for each check given, and the recommended policies in `.shampoo/policies/`, keeping every file that exists; prints `{"written": [...], "kept": [...]}` to stdout, and warns on stderr when no policy is marked for review. Called by the skill `shampoo-init`
- `shampoo review`: records a review of the task's change, read as JSON from stdin: `{"findings": [{"severity": "must", "policy": "<id>", "at": [{"file": "<path>", "line": <n>}], "evidence": "...", "fix": "..."}]}`, each finding with the fields of its severity (§5.2); an `at` entry is `{"file": "<path>", "line": <n>}` (optional `"side": "old"`) or `{"commit": "<sha>"}` (optional `"body-line": <n>`); a `must` finding may carry `"repeats": <id>` and `"caused_by": [...]`, locations like those of `at`. Called by the reviewing agent. Findings that break the rules of §5.2 are not recorded: it names every violation on stderr and exits 2. When `must` findings do not converge (§5.2), it stops the work at the review itself rather than waiting for `shampoo next`: it prints `repair-harness` with the `must` findings' policies and exits 3, or, beyond the repair budget, `hand-to-human` and exits 4 (matching `shampoo guard` for 3 and 4). Otherwise it prints nothing and exits 0
- `shampoo review --resolve <id> accepted|declined`: records whether a `task`, `imo` or `nit` finding of the latest review was accepted or declined, by the id from `shampoo next`. Called by the agent that did the work. Prints nothing and exits 0; an id that does not name such a finding is a usage error on stderr and exits 2
- `shampoo review --dispute <id>`: records a dispute of a `must` finding of the latest review, by the id from `shampoo next`, with its reason read as JSON from stdin: `{"reason": "..."}`. Called by the agent that did the work. Prints nothing and exits 0; an id that does not name a `must` finding, a finding already disputed or kept after a dispute, or a reason that is empty or over `max-comment-length` is a usage error on stderr and exits 2
- `shampoo help` (also `-h`, `--help`): prints what each command does to stdout and exits 0. A command it does not know is a usage error instead: the usage line goes to stderr and it exits 2
- `shampoo version` (also `-v`, `--version`): prints the version of the build to stdout and exits 0. A release build carries its tag; any other build prints `dev`

---

# Part IV. Solution Design

Implementation language: Go. A single static binary starts fast enough for hooks to call `shampoo guard` on every tool use, coordinates safely across worktrees, and distributes with no runtime dependencies.

## 9. Components

```
          task sources (project)
                 │
                 ▼
 ┌──────────────────────────────┐
 │ orchestrator (shampoo next)  │── what to do next, for the agents
 └──────────────────────────────┘
                 │ hooks / CI
                 ▼
 ┌──────────────────────────────┐      ┌────────────┐
 │ guard (shampoo guard)        │─────▶│ ledger     │
 │ checks → classify → decide   │      │ (JSONL)    │
 └──────────────────────────────┘      └────────────┘
                 │                            │
                 ▼                            ▼
   pass / send back / escape         budgets → self-healing tasks
```

## 10. Transitions

How an agent's hooks call shampoo is the agent's: shampoo's side is the guard's exit codes (§8) and the output of `shampoo policies`. Agents read a hook's answer differently, some by its exit code, some only by fields of a JSON object, each under its own names, so `shampoo hook` and `policies --json` give one object that carries the fields of every agent at once, and a hook passes it on unchanged. A hook writes its input to stdin and closes it, which a command run by hand need not, so the guard by hand (`shampoo guard`) and the guard of a hook (`shampoo hook`) are two commands, and only the latter reads stdin:
- **`shampoo hook <transition>`** exits 0, since an agent reads the JSON of a hook only when it exits 0, and always gives `code` (the exit code it would have), `outcome` and `report`. On a task failure or a stop sending the work to harness repair, it sends the agent back: `decision: "block"` with `reason` (Claude Code, Codex CLI, Gemini CLI, where `block` is an alias of `deny`), `followup_message` (Cursor, on stop) and `additional_context` (Cursor, after a tool use). On a workflow failure or repairs beyond their limit, it does not send the agent back and shows the report to the human: `systemMessage`. On pass, it gives none of these
- **`shampoo policies --json`** gives the policies as `hookSpecificOutput.additionalContext`, with `hookEventName: "SessionStart"` (Claude Code, Codex CLI, Gemini CLI), and as `additional_context` (Cursor)
- **What a hook cannot do is not made up for.** Where an agent cannot send it back after a tool use (Cursor), the report is only added to its context, and the guard at its stop sends it back. Where an agent puts nothing into its context after compaction (Cursor, Gemini CLI), the agent reads the policies and its task again itself, as the skill `shampoo-start` says

Each transition is split by what agent mechanisms (hooks, skills) do, what the development platform (GitHub, GitHub Actions) does, and what neither covers, which shampoo takes on:

| Transition | Agent mechanisms | Platform | shampoo |
|---|---|---|---|
| Task created → Editing | Launch the agent, in a worktree of its own. A hook at the start of the session, wired by the skill `shampoo-init` (§7.1), puts the policies into its context, again after compaction | | `shampoo next` hands over the task source, unless too many questions to a human are open (§5.3) or the workflow is due for review (§5.4); `shampoo policies` prints the policies for the hook |
| Edit done (Editing → Editing) | A hook after every tool use, such as Claude Code's `PostToolUse` [3], calls `shampoo hook edit` | | Which rules judge, and how budgets count. The guard ignores which tool ran (agents also edit through Bash, Python, sed) and looks at files: what changed since the last passed guard, recorded as a git tree at each pass. If nothing changed, it does nothing |
| Task done (Editing → TaskDone) | A hook when the agent stops, such as Claude Code's `Stop` [3], calls `shampoo hook task`. Every stop is an attempt at task done: the agent either thinks it is done or is stuck, and in both cases the guard decides | | Same as edit done, over everything changed since the branch's merge-base with the default branch; called by the hook, it also records the tokens used since the previous stop, from the transcript the hook's input names (§12) |
| Review (TaskDone → Review → PR), when a policy is marked for review | An agent reviews under the project's requirements and records its own findings; the agent that did the work resolves findings other than `must` | | Once the task guard passes, `shampoo next` says to review, with the marked policies, the severities in use and their fields, the requirements, the change to review (`change`, from and to tree), from the second review on the previous review's findings with their resolutions and disputes, and the `prompt` for the reviewing agent that carries them (§5.2). `shampoo review` checks the findings (§5.2) and records them for the task's branch, reviewed tree and reviewed commit (a review of another task does not count); `shampoo review --resolve` records resolutions and `shampoo review --dispute` disputes of `must` findings. After a review with `must` findings, `shampoo next` returns `continue` with the findings while any other finding is unresolved, or while the tree and commits are unchanged and no `must` finding is disputed. Once other findings are resolved and the task guard passes on a changed tree or changed commits, or with a disputed `must` finding, it says to review again, with the disputes and their reasons (commits count too, since a commit mixing two changes is fixed without changing the tree). `must` findings that do not converge send the work to harness repair with their policies. After a review without `must` findings, `shampoo next` returns `continue` with the findings while any finding is unresolved, and then says to open the PR. One shared rule derives the phase from the recorded reviews, their resolutions, their disputes and the current tree and commits, so `shampoo next`, `shampoo review`, `shampoo review --resolve` and `shampoo review --dispute` cannot disagree |
| Asking a human, at any time | The agent opens the issue, as the policies say | Issues | `shampoo next` counts the open ones |
| Workflow review, instead of a new task | An agent reviews the workflow | Issues, when handed to a human | `shampoo next` counts the recent merged tasks that asked or repaired, judges the reviews before by their effect, and says to review (§5.4) |
| PR opened (TaskDone → PR) | The agent opens it | Opens the PR | `shampoo next` says to, once the task guard passes |
| PR checks | | The repository's own CI | |
| PR checks fail (PR → Editing) | An agent fixes them | | `shampoo next` says to, with the failure |
| Merge (PR → Merged) | | Merges, when asked | shampoo's own auto-merge: `shampoo next` merges a PR once the checks its change calls for have passed (below). GitHub's auto-merge and required checks are not used |
| Milestone | | A GitHub milestone, plus a manually dispatched workflow for large checks | |
| Budget exceeded → HarnessRepair, repaired, repair budget exceeded → Human | | | All of it: the guard stops blocking and records the escape; `shampoo next` says to repair the harness |

Which checks a PR needs depends on what it changes, since each workflow starts from the paths it checks. GitHub's required checks are a fixed list, and a required check whose workflow did not start waits forever; its auto-merge waits only on that list. So shampoo merges by its own auto-merge, when `shampoo next` is asked:
- **Expected checks** are workflows, derived from the PR's changed paths by the workflows' own `pull_request` filters (`branches`, `branches-ignore`, `paths`, `paths-ignore`) in `.github/workflows/`. A workflow's result is its run's conclusion, which covers its jobs. A workflow with no path filter, such as the commit-message check, is expected on every PR
- **The results that count** are those of runs on any of the PR's commits (the commits between its base and its head); for each workflow, its latest run. A run that did not execute (no jobs ran, such as one left `action_required`) is not a result. A run may change the code before checking it and push what it produced; verifying what it pushed belongs in that run, after its push, and whether more runs are needed is the workflow's design
- **The PR of a branch** is its open one, or its latest when none is open, among those from the repository itself, not from forks. Only a branch without any is told to open one: a PR that cannot be looked up, as when the network or GitHub fails, is a workflow failure
- **A missing expected check means wait**, whatever the cause: a run not yet registered, or a commit that started none. Waiting longer than `[orchestrator] max-wait-minutes` (default 60) since the PR's latest commit is a workflow failure
- **A failed expected check means fix**: `shampoo next` names each failed workflow and its run's URL; the agent reads the reason from the run
- **When every expected check passed**, `shampoo next` merges the PR by `[orchestrator] merge` (`merge`, the default, `squash` or `rebase`)
- **Automation delivers changes as PRs** opened with a token that starts workflows, never by pushing to another PR's branch, and no commit may skip CI

## 11. Who drives transitions
Transitions are driven by three actors.

| Actor | Transitions | How |
|---|---|---|
| Hooks (inside a session) | Edit done, task done | Synchronous calls to the guard. They must be synchronous, since the result decides whether the agent is sent back |
| Orchestrator (`shampoo next`) | Task done → PR, PR failed → Editing, PR passed → Merged, escape → harness repair | It observes the actual state (git, GitHub, ledger) and says what closes the gap to the desired state; the agents act on it |
| GitHub | PR checks | CI |

The orchestrator is level-triggered rather than event-driven. It does not react to events that could be lost; it looks at the state each time and decides the next action from it (e.g. a passed task guard and no PR → open a PR; a PR with failing checks → fix them). A restart only needs to look at the state again. Observing state periodically is not a scheduled check: checks still run only when a transition is attempted. How often it is asked, and by how many agents, is the agents' setup, not shampoo's; `shampoo next --wait` (§8) asks again by itself, but only while a PR's checks run, and looks at the whole state anew each time.

The flow of one task:
1. An agent, launched however the project sets agents up, asks `shampoo next`, which hands over the task source; the agent takes a task from it
2. On every tool use, the agent's hook calls `shampoo hook edit`; on failure the agent gets the reason and fixes it
3. When the agent tries to stop, its hook calls `shampoo hook task`. On a violation, the agent is sent back with the reason; the rules' budgets and the repair budget decide when it stops being sent back. On pass, the stop is allowed. Every judgment is recorded in the ledger
4. Asked again, `shampoo next` sees the recorded outcome. On pass, it asks for a review when a policy is marked for review and either the task has not yet been reviewed or, after a review with `must` findings, every other finding is resolved and the tree or commits have changed. It returns `continue` with the findings after a review with `must` findings while the tree and commits are unchanged, or while any finding other than `must` is unresolved, and otherwise says to push the branch and open a PR. On escape, or when `must` findings do not converge, it says to repair the harness
5. The PR's CI runs. Asked again, `shampoo next` merges the PR once the checks the change calls for have passed, or says to fix the failure, with its reason. `shampoo next --wait` does the asking until then, so the wait ends in the merge itself

## 12. State and ledger
- **State** is derived from git and GitHub (a branch per task in its own worktree, the PR, whether it is merged). There is no separate state file to drift
- **Ledger**: JSON Lines in the git common directory, shared by all worktrees and not tracked. Each judgment at a transition is appended as one line: task (its branch), transition, rule, check, outcome and the check's duration. A rule that allows exceptions adds their count. A rule failed because its check was skipped (§7) adds `skipped`, so that the line is not counted as a run in the check's time budget. Rate, repair, workflow-failure, review-convergence and time budgets are counted from it. A line is written in one append, so worktrees writing at once do not interleave lines, and a broken last line is skipped
- **Statistics**: a separate JSON Lines file beside the ledger, one line per merged task: attempts per transition, violations per rule, findings per policy, questions to a human, entries into harness repair, run time per check. It is the evidence for tuning budgets and for drift (§3.2), and for the workflow review (§5.4), whose reviews are lines of their own, `{"review": "workflow", "raised": [{"for": "asked", "tasks": ["<branch>"], "count": 11, "limit": 10}]}`, or `{"review": "human", "raised": [...], "issue": "<url>"}` when handed to a human, as are the judgments of the reviews, `{"review": "judged", "of": 1, "failed": true, "outcomes": [{"for": "asked", "verdict": "unchanged"}], "effect": [{"measure": "questions", "before": 1, "after": 1, "verdict": "unchanged"}]}`, where `of` counts the `workflow` lines from 1 and `failed` is left out when false, and the verdicts of the cost check, `{"review": "cost", "task": "<branch>", "check": "<id>", "costly": true, "output": "..."}`. A task that is the first branch opened after `shampoo next` said to review the workflow, one that did not exist then, carries `"kind": "workflow"`: its cost is mostly investigation, so it does not compare with the others. That a review was announced is per-worktree state, so a branch opened in another worktree, with `git worktree add`, carries no kind
- **Telemetry**: what `shampoo next` and `shampoo review` observe of a task is appended to the ledger when it is observed, as `{"task": "<branch>", "transition": "observed", "facts": [...]}`, or in `facts` on the line of the review, since the branch may be gone when the task is summarized. It is no attempt and enters no window. An answer of `shampoo next` that observes nothing new leaves the ledger as it is. Nothing is limited or signalled by it: shampoo records, shows how some of it changed over a workflow review, and the project judges (§5.4). The statistics of a merged task carry, each only when it was observed, so that a time not known is absent and never 0:
  - `lead-time`: the minutes from the creation of the branch, the oldest entry of its reflog, to the merge
  - `pr-time`: the minutes from the creation of the pull request to the merge
  - `ci-time`: the minutes from the earliest creation to the latest update of the runs the pull request was judged by, for each expected workflow its latest run that counts (§10), and absent when no workflow is expected. A run that did not execute, such as one on a commit CI pushed, is none of them. GitHub keeps the creation of a run that is run again, so the time between its attempts is in it
  - `review-time`: the minutes from `shampoo next` first answering `review` for a tree to `shampoo review` recording it, summed over the task's reviews, and absent when any of them was recorded without being asked for
  - `failed-ci`: per workflow, the failed runs `shampoo next` sent back with `fix-pr`, each run once
  - `workflow-failures`: per rule, the judgments that ended in a workflow failure, those of a skipped check included
  - `exceptions`: per rule that allows them, the exceptions at its latest judgment
  - `severities`: per severity, the findings of all the task's reviews, one found again counting again
  - `resolutions`: per severity, the findings resolved as `accepted` and as `declined`, by the last answer to each
  - `disputes`: per policy, the times a `must` finding was disputed
  - `kept`: per policy, the `must` findings that repeat one disputed after the previous review

  Times are whole minutes, rounded down, so 0 is a known time under a minute. The merge is when `shampoo next` merged, or the time GitHub gives for a pull request merged outside it, which has no `ci-time`, since shampoo did not wait for its CI. A task whose merge `shampoo next` never saw has none of the first three. The review is the agent's: no human reviews a pull request, so none is waited for or timed
- **Token usage**: at a stop, the hook's input names the agent's transcript, and the task guard adds the tokens used since the previous stop to the task, by kind (input, cache creation, cache read, output) and kept apart, so that a cost can be derived from them; with them it records the lines changed since the merge-base. Only Claude Code's transcripts are read: the session's, and those of its subagents, kept beside it in `<session>/subagents/`; their messages carry their usage, and a message written more than once counts once. Each transcript is read on from where it was last read, so a subagent still running at a stop is counted at the next. Other agents and a hook without a transcript record nothing; a stop on the default branch reads the transcript but records nothing, since no task is there. How far a transcript has been read is per-worktree state, so a session that goes on to the next task does not count the earlier task's tokens again. The statistics of a merged task carry its tokens by kind and its latest changed lines
- **Issues shampoo opened**: a JSON Lines file beside the ledger, one line per issue, `{"issue": "<url>", "kind": "question" | "workflow", "task": "<branch>"}`, written when `shampoo ask` (§5.3) or the workflow review (§5.4) opens one. Unlike the ledger, it is not compacted: a question outlives the task that asked it. Whether an issue is open comes from GitHub
- **Compaction is automatic**: when a guard starts, the tasks whose branch is merged are summarized into statistics, and their lines leave the ledger, except the latest judgments of each rule and the latest runs of each check, each within the window (§3.1): judgments of a skipped check do not push its runs out. The ledger stays the size of the windows and the open tasks
- **JSON Lines rather than SQLite**: SQLite in Go needs cgo, which complicates cross-building and distributing one static binary, or a pure-Go port with many dependencies. The ledger only appends and reads the latest lines
- **The tree a guard or a review sees** is the working tree with its untracked files, except the ignored ones. It is built from a copy of the worktree's own index, taken anew each time, so that it follows what the user tracks and ignores now and leaves the user's index as it was. The copy lives in the worktree's own git directory for as long as the tree is being built. What is on disk is read as it is, even where the user told git to pass over it (`assume-unchanged`, `skip-worktree`) or where it lies outside a sparse checkout. A `skip-worktree` file absent from disk stays in the tree, since a sparse checkout leaves files out in the same way; so the deletion of a file the user marked `skip-worktree` by hand is not seen
- **Not in the ledger**: per-worktree state (the latest guard verdict, the last passed tree, and the latest review record) lives in the worktree's own git directory; PR check runs and whether recorded issues are still open come live from GitHub

## 13. Bootstrapping
shampoo cannot be built by shampoo before it exists. It is built with a human in the loop up to the point where it can run HOOTL, and from then on its own changes go through shampoo.

The risk: whatever the guards miss at that point is carried into everything shampoo builds afterwards, including itself.

---

## 14. References
- [1] Lauren Tan, "All Code Is Slop (Except Mine)", AI Engineer CODE 2026. https://ai.engineer/code/2026/talks/lauren-tan
- [2] Google Testing Blog, "Test Sizes", 2010. https://testing.googleblog.com/2010/12/test-sizes.html
- [3] Claude Code hooks reference. https://code.claude.com/docs/en/hooks
