Feature: Record where the time and the work of a task went
  While a task is driven by `shampoo next` and `shampoo review`, shampoo
  records what it observes in the ledger, and folds it into the statistics
  of the task once merged: its times in whole minutes, the runs of CI that
  failed, the judgments that failed as a workflow, and what its reviews
  found and how that was settled. shampoo records and the project judges:
  no limit, signal or failure comes of them, and the project's cost check
  reads them through `<records>`. What was not observed is absent, not 0.

  Background:
    Given a git repository with a commit
    And a task source "todo.md"
    And a branch "task-a" created 90 minutes ago
    And a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a changed file "main.go"

  @sha:aa244cca7f8d
  Scenario: A task merged by shampoo has the times of its branch, its pull request and its CI
    Given a workflow "go" on pull requests
    And a workflow "docs" on pull requests
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has succeeded from 30 to 25 minutes ago
    And the workflow "docs" has succeeded from 28 to 18 minutes ago
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "lead-time" of 90
    And the statistics of task "task-a" have a "pr-time" of 40
    And the statistics of task "task-a" have a "ci-time" of 12

  @skip
  @sha:daab1ae73111
  Scenario: An earlier run of a workflow does not count in the time of CI
    Given a workflow "go" on pull requests
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has succeeded from 35 to 5 minutes ago
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has succeeded from 20 to 17 minutes ago
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "ci-time" of 3

  @skip
  @sha:10b031d7aa54
  Scenario: The runs of a commit CI pushed that did not execute do not count in the time of CI
    Given a workflow "go" on pull requests
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has succeeded from 30 to 27 minutes ago
    And CI has pushed a commit to the pull request
    And the workflow "go" has been left action_required from 28 to 28 minutes ago
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "ci-time" of 3

  @skip
  @sha:f4fd92199561
  Scenario: The runs of a workflow the pull request does not wait for do not count in the time of CI
    Given a workflow "go" on pull requests
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has succeeded from 30 to 27 minutes ago
    And the workflow "nightly" has succeeded from 35 to 5 minutes ago
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "ci-time" of 3

  @sha:077870425861
  Scenario: A task merged without a run of CI has no time of it
    Given "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "lead-time" of 90
    And the statistics of task "task-a" have no "ci-time"

  @sha:6ecf5a19e59e
  Scenario: A task merged outside shampoo has the times until that merge and none of its CI
    Given a workflow "go" on pull requests
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has succeeded from 30 to 25 minutes ago
    And the pull request was merged 15 minutes ago
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "lead-time" of 75
    And the statistics of task "task-a" have a "pr-time" of 25
    And the statistics of task "task-a" have no "ci-time"

  @sha:c01011291fd7
  Scenario: A task whose branch has lost the record of its creation has no lead time
    Given the reflog of the branch "task-a" is lost
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have no "lead-time"
    And the statistics of task "task-a" have a "pr-time" of 40

  @sha:c037a6a8aeea
  Scenario: A task merged without shampoo next has none of the times
    Given "shampoo guard task" has passed
    And the changes are committed
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have no "lead-time"
    And the statistics of task "task-a" have no "pr-time"
    And the statistics of task "task-a" have no "ci-time"
    And the statistics of task "task-a" have no "review-time"

  @sha:219e00e65209
  Scenario: A task reviewed when shampoo next said so has the time of its reviews
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    And "shampoo next" has said "review"
    And the review found nothing
    And the changes are committed
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have a "review-time" of 0

  @sha:bad179768192
  Scenario: A task with a review shampoo next did not ask for has no time of its reviews
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    And "shampoo next" has said "review"
    And the review found nothing
    And the review found nothing
    And the changes are committed
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have no "review-time"

  @sha:5815365fb729
  Scenario: A failed run of CI counts once, however often shampoo next tells it
    Given a workflow "go" on pull requests
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And the workflow "go" has failed from 30 to 25 minutes ago
    And "shampoo next" has said "fix-pr"
    And "shampoo next" has said "fix-pr"
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have the "failed-ci" {"go": 1}

  @sha:45834e923f27
  Scenario: The findings of the reviews are counted by severity, with how they were settled
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding on policy "functions" and a nit finding
    And the finding 1 is disputed
    And the finding 2 is resolved as "accepted"
    And the finding 2 is resolved as "declined"
    And the review found a must finding on policy "functions" repeating the finding 1
    And the changes are committed
    And the branch "task-a" is merged
    When I run "shampoo guard edit"
    Then the statistics of task "task-a" have the "severities" {"must": 2, "nit": 1}
    And the statistics of task "task-a" have the "resolutions" {"nit": {"declined": 1}}
    And the statistics of task "task-a" have the "disputes" {"functions": 1}
    And the statistics of task "task-a" have the "kept" {"functions": 1}

  @sha:caca44a7d91f
  Scenario: The judgments that failed as a workflow are counted by rule
    Given a check "build" that exits 2
    And a rule "builds" guarding edit with check "build" judging exit 2 as a workflow failure
    And "shampoo guard edit" has run
    And the changes are committed
    And the branch "task-a" is merged
    When I run "shampoo guard task"
    Then the statistics of task "task-a" have the "workflow-failures" {"builds": 1}

  @sha:588da32724c4
  Scenario: An answer that observes nothing makes no ledger
    When I run "shampoo next"
    Then the exit code is 0
    And there is no ledger

  @sha:30e860761497
  Scenario: An answer that observes nothing new does not write the ledger again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    And "shampoo next" has said "review"
    And the ledger is as it was left
    When I run "shampoo next"
    Then the next action is "review"
    And the ledger has not been written

  @sha:f014e1cd4865
  Scenario: The cost check reads the times of a task
    Given a cost check "cost" that finds a task with a "lead-time" of 90 costly
    And "shampoo guard task" has passed
    And a pull request opened 40 minutes ago with the changes
    And "shampoo next" has said "merged"
    And the branch "task-a" is merged
    And "shampoo guard edit" has passed
    When I run "shampoo next"
    Then the next action is "review-workflow"
    And the next action names the costly task "task-a"
