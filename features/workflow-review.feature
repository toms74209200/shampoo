Feature: Review the workflow when tasks ask a human or repair too often
  Among the latest merged tasks, too many that asked a human or entered
  harness repair, or one the project's cost check finds costly, mean the
  workflow itself needs a review: `shampoo next` says to review it instead
  of handing a new task. Reviews that keep failing hand the workflow to a
  human, through an issue that holds what to decide by: the limits exceeded,
  the reviews that failed, and what shampoo recorded of each task.

  A review is recorded with what it was raised for: the tasks that asked,
  that repaired or that were costly, whichever exceeded their limit. Its
  effect compares each measure of the merged tasks before it with the first
  10 merged after it, those that no other review lies between. A review has failed when it did not improve what it
  was raised for. Where there is no effect to tell, since fewer than 10
  tasks were merged before or after it, or since shampoo has no measure of
  what a cost check weighs, it has failed when a review is raised for the
  same again within the window. A review raised for something else does not
  make it fail. Failed reviews count in a row only while one review follows
  another within the window: once none does, the tasks kept within the limits
  that long, and the count starts again.

  What a task may cost for its size and its kind is the project's to judge.
  shampoo records each merged task and judges no cost itself: it runs the
  check that `cost-check` names once per merged task, with `<records>` the
  path of the records up to that task, one JSON object a line. The check
  exits 0 to let the task go and 1 to find it costly.

  Background:
    Given a git repository with a commit
    And a task source "todo.md"

  @sha:0b0578368b64
  Scenario: Tasks asking a human within the limit let a new task be taken
    Given 10 merged tasks that asked a human
    And 10 merged tasks that did not
    When I run "shampoo next"
    Then the next action is "take-task"

  @sha:f647f3791f02
  Scenario: More tasks asking a human than the limit review the workflow
    Given 11 merged tasks that asked a human
    And 9 merged tasks that did not
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "review-workflow"
    And the next action names 11 tasks that asked a human

  @sha:457925501354
  Scenario: More tasks repairing the harness than the limit review the workflow
    Given 11 merged tasks that entered harness repair
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And the next action names 11 tasks that repaired the harness

  @sha:218f7d457a07
  Scenario: Only the latest merged tasks count
    Given 11 merged tasks that asked a human
    And 20 merged tasks that did not
    When I run "shampoo next"
    Then the next action is "take-task"

  @sha:ce661fd400f2
  Scenario: Tasks merged before the latest review do not count
    Given 11 merged tasks that asked a human
    And "shampoo next" has said to review the workflow
    When I run "shampoo next"
    Then the next action is "take-task"

  @sha:5845450c744b
  Scenario: The settings override the window and the limits
    Given settings reviewing the workflow over 2 tasks with at most 0 questions and 0 repairs
    And 1 merged task that asked a human
    When I run "shampoo next"
    Then the next action is "review-workflow"

  @sha:2b9cd8cc2b42
  Scenario: Reviews failing more times than the limit hand the workflow to a human
    Given settings allowing 0 failed workflow reviews
    And "shampoo next" has said to review the workflow
    And 11 merged tasks that asked a human
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And an issue handing the workflow to a human is open
    And the next action names 1 question

  @sha:5a60a919ec4b
  Scenario: The issue handing the workflow to a human says what was recorded of the tasks
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "5 times the usual tokens"
    And "shampoo next" has said to review the workflow for the costly task "task-x"
    And a merged task "task-q" that asked 2 questions
    And a merged task "task-r" with 3 repairs, 4 violations of "lint" and 5 findings of "functions"
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And the issue handing the workflow to a human names the issues of the questions of "task-q"
    And the issue handing the workflow to a human says "task-r"
    And the issue handing the workflow to a human says "repairs: 3"
    And the issue handing the workflow to a human says "`lint` 4"
    And the issue handing the workflow to a human says "`functions` 5"
    And the issue handing the workflow to a human says "task-x"
    And the issue handing the workflow to a human says "700000 cache read"
    And the issue handing the workflow to a human says "Changed lines: 3"
    And the issue handing the workflow to a human says "5 times the usual tokens"
    And the issue handing the workflow to a human says "close this issue"

  @sha:cf704b120abf
  Scenario: The issue handing the workflow to a human says what was not recorded of a costly task
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow for the costly task "task-x"
    And a merged task "task-x" without its tokens
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And the issue handing the workflow to a human says "task-x"
    And the issue handing the workflow to a human says "not recorded"
    And the issue handing the workflow to a human says "todo.md"

  @sha:71844a9e6976
  Scenario: A long output of the cost check still hands the workflow to a human
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with 200000 characters
    And "shampoo next" has said to review the workflow for the costly task "task-x"
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And the issue handing the workflow to a human has at most 65536 characters

  @sha:4a5fb292cd16
  Scenario: More records of tasks than an issue holds leave whole tasks out
    Given settings allowing 0 failed workflow reviews
    And "shampoo next" has said to review the workflow for 11 tasks that repaired the harness
    And 20 merged tasks with 3 repairs and violations of 100 rules each
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And the issue handing the workflow to a human has at most 65536 characters
    And the issue handing the workflow to a human says "Tasks left out here"

  @sha:f48ed4034666
  Scenario: A review is recorded with what it was raised for
    Given 11 merged tasks that asked a human
    And 1 merged task that entered harness repair
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And the latest workflow review is recorded as raised for "asked" by 11 tasks against a limit of 10

  @sha:2d0282cf909f
  Scenario: A review raised for a costly task is recorded with it
    Given a cost check "cost" that finds the task "task-x" costly with "too slow"
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And the latest workflow review is recorded as raised for "costly" by 1 task against a limit of 0

  @sha:414afe23182b
  Scenario: A review that improved what it was raised for has not failed
    Given "shampoo next" has said to review the workflow
    And 10 merged tasks that did not
    When I run "shampoo next"
    Then the next action is "take-task"
    And the effect on "questions" is "improved" from 1 to 0
    And the effect on "repairs" is "unchanged" from 0 to 0
    And 1 workflow review is recorded as judged, not failed

  @sha:e8b9afc0bd63
  Scenario: A review that changed nothing has failed, though no review follows it
    Given "shampoo next" has said to review the workflow
    And 10 merged tasks that asked a human
    When I run "shampoo next"
    Then the next action is "take-task"
    And the effect on "questions" is "unchanged" from 1 to 1
    And 1 workflow review is recorded as judged, failed

  @sha:fa00073cd189
  Scenario: The effect of a review compares where the time of the tasks went
    Given 11 merged tasks that asked a human and took 60 minutes to merge
    And "shampoo next" has run
    And 10 merged tasks that asked nobody and took 20 minutes to merge
    When I run "shampoo next"
    Then the effect on "lead-time" is "improved" from 60 to 20
    And the effect on "failed-ci" is "unchanged" from 0 to 0

  @sha:8e5f72d142f3
  Scenario: What the statistics do not tell of the tasks is not compared
    Given 11 merged tasks that asked a human and took 60 minutes to merge
    And "shampoo next" has run
    And 10 merged tasks that did not
    When I run "shampoo next"
    Then the effect on "questions" is "improved" from 1 to 0
    And there is no effect on "lead-time"
    And there is no effect on "failed-ci"

  @sha:c6fa4ef54ade
  Scenario: Fewer than 10 tasks after a review tell no effect
    Given "shampoo next" has said to review the workflow
    And 9 merged tasks that did not
    When I run "shampoo next"
    Then the next action is "take-task"
    And the next action tells no effect
    And 0 workflow reviews are recorded as judged

  @skip
  @sha:497d85b3d714
  Scenario: The tasks before another review tell no effect of the latest
    Given a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    And "shampoo next" has run
    And 10 merged tasks that did not
    When I run "shampoo next"
    Then the next action is "take-task"
    And the next action tells no effect
    And 0 workflow reviews are recorded as judged

  @skip
  @sha:8582901e166f
  Scenario: A review raised again after another in between has failed
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    And "shampoo next" has run
    And 11 merged tasks that asked a human
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And 1 workflow review is recorded as judged, failed
    And the issue handing the workflow to a human says "asked afterwards: raised again"

  @sha:a45d12499b73
  Scenario: A review is judged once
    Given "shampoo next" has said to review the workflow
    And 10 merged tasks that did not
    And "shampoo next" has run
    When I run "shampoo next"
    Then the effect on "questions" is "improved" from 1 to 0
    And 1 workflow review is recorded as judged, not failed

  @sha:4fb753d6f396
  Scenario: The next review tells the effect of the one before it
    Given "shampoo next" has said to review the workflow
    And 11 merged tasks that asked a human
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And the effect on "questions" is "unchanged" from 1 to 1

  @sha:e772ee454180
  Scenario: A review raised for something else does not make the one before it fail
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And 0 workflow reviews are recorded as judged

  @sha:66273501f576
  Scenario: A review that improved what it was raised for does not count when the next is raised
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow
    And 10 merged tasks that did not
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And 1 workflow review is recorded as judged, not failed

  @sha:485b0482f022
  Scenario: A failed review followed by another at the end of the window counts
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow
    And 10 merged tasks that asked a human
    And 9 merged tasks that did not
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And 1 workflow review is recorded as judged, failed

  @sha:ec18ee9465de
  Scenario: A failed review followed by none within the window no longer counts
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow
    And 10 merged tasks that asked a human
    And 10 merged tasks that did not
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And 1 workflow review is recorded as judged, failed

  @sha:a6a4a0a2f8f1
  Scenario: A review raised again for a costly task has failed
    Given settings allowing 0 failed workflow reviews
    And a cost check "cost" that finds the task "task-x" costly with "too slow"
    And "shampoo next" has said to review the workflow for the costly task "task-x"
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And 1 workflow review is recorded as judged, failed
    And the issue handing the workflow to a human says "costly: 1 task, at most 0"
    And the issue handing the workflow to a human says "raised again"

  @sha:277e39309d7f
  Scenario: The issue handing the workflow to a human says the effect of each failed review
    Given settings allowing 0 failed workflow reviews
    And "shampoo next" has said to review the workflow
    And 11 merged tasks that asked a human
    When I run "shampoo next"
    Then the next action is "wait-for-human"
    And the issue handing the workflow to a human says "asked: 11 tasks, at most 10"
    And the issue handing the workflow to a human says "`questions` 1 to 1, unchanged"

  @sha:5404fba6addb
  Scenario: A review recorded without what it was raised for is not judged
    Given settings allowing 0 failed workflow reviews
    And 11 merged tasks that asked a human
    And a workflow review recorded without what it was raised for
    And 11 merged tasks that asked a human
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And 0 workflow reviews are recorded as judged

  @sha:adece96e9e44
  Scenario: An open issue handing the workflow to a human takes no new task
    Given an issue handing the workflow to a human is open
    When I run "shampoo next"
    Then the next action is "wait-for-human"

  @sha:0a41dd259625
  Scenario: A closed issue handing the workflow to a human lets the work go on
    Given settings allowing 0 failed workflow reviews
    And "shampoo next" has said to review the workflow
    And 11 merged tasks that asked a human
    And "shampoo next" has handed the workflow to a human
    And the issue handing the workflow to a human is closed
    When I run "shampoo next"
    Then the next action is "take-task"

  @sha:966f5c25e7f1
  Scenario: A task already taken goes on
    Given 11 merged tasks that asked a human
    And a branch "task-a"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"

  @sha:e75b759f0ad7
  Scenario: A task the cost check finds costly reviews the workflow
    Given a cost check "cost" that finds the task "task-x" costly with "5 times the usual tokens"
    And 2 merged tasks that did not
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "review-workflow"
    And the next action names the costly task "task-x" by the check "cost" with "5 times the usual tokens"

  @sha:77e45a4a1ead
  Scenario: Tasks the cost check lets go let a new task be taken
    Given a cost check "cost" that finds the task "task-x" costly with "5 times the usual tokens"
    And a merged task "task-y" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "take-task"

  @sha:48ebd0fc3383
  Scenario: Without a cost check no task is costly
    Given 12 merged tasks that did not
    And a merged task "task-x" using 1000000 tokens for 3 changed lines
    When I run "shampoo next"
    Then the next action is "take-task"

  @sha:b27236af539c
  Scenario: The cost of a task is judged once
    Given a cost check "cost" that records that it ran
    And 2 merged tasks that did not
    And "shampoo next" has run
    When I run "shampoo next"
    Then the next action is "take-task"
    And the cost check has run 2 times

  @sha:23e7c546bfe2
  Scenario: A cost check that misbehaves is a workflow failure
    Given a cost check "cost" that prints "no such field" and exits 2
    And 1 merged task that did not
    When I run "shampoo next"
    Then the exit code is 2
    And stderr contains "no such field"

  @sha:0067a406de20
  Scenario: A cost check that does not exist is a workflow failure
    Given settings naming the cost check "missing"
    And 1 merged task that did not
    When I run "shampoo next"
    Then the exit code is 2
    And stderr contains "missing"

  @sha:3f9143bcf610
  Scenario: The branch opened for a workflow review is recorded as one
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And "shampoo next" has said to review the workflow
    And a branch "fix-policies"
    And "shampoo guard task" has run
    And the branch "fix-policies" is committed and merged
    When I run "shampoo guard task"
    Then the record of the task "fix-policies" has the kind "workflow"

  @sha:5bb6c16dc41f
  Scenario: The branch of a workflow review is recorded as one at its first stop
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And "shampoo next" has said to review the workflow
    And a branch "fix-policies"
    And the agent has stopped after using 1000 tokens
    And the branch "fix-policies" is committed and merged
    When I run "shampoo guard task"
    Then the record of the task "fix-policies" has the kind "workflow"

  @sha:105edc924219
  Scenario: The branch of a workflow review that asked before its first guard is recorded as one
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And "shampoo next" has said to review the workflow
    And a branch "fix-policies"
    And the agent has asked a human
    And "shampoo guard task" has run
    And the branch "fix-policies" is committed and merged
    When I run "shampoo guard task"
    Then the record of the task "fix-policies" has the kind "workflow"

  @sha:faf456ad1dec
  Scenario: Only the first branch opened for a workflow review is recorded as one
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And "shampoo next" has said to review the workflow
    And a branch "fix-policies"
    And "shampoo guard task" has run
    And the branch "fix-policies" is committed and merged
    And a branch "task-a"
    And a changed file "main.go"
    And "shampoo guard task" has run
    And the branch "task-a" is committed and merged
    When I run "shampoo guard task"
    Then the record of the task "task-a" has no kind

  @sha:28c5a28604e2
  Scenario: A branch opened before a workflow review has no kind
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a branch "task-a"
    And the default branch is checked out
    And "shampoo next" has said to review the workflow
    And the branch "task-a" is checked out
    And "shampoo guard task" has run
    And the branch "task-a" is committed and merged
    When I run "shampoo guard task"
    Then the record of the task "task-a" has no kind

  @sha:a006d5696add
  Scenario: A task taken after a workflow review was passed over has no kind
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And "shampoo next" has said to review the workflow
    And "shampoo next" has run
    And a branch "task-a"
    And "shampoo guard task" has run
    And the branch "task-a" is committed and merged
    When I run "shampoo guard task"
    Then the record of the task "task-a" has no kind
