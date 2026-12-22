Feature: Ask a human
  An agent that cannot settle a decision, or that the policies tell to,
  decides, goes on, and asks a human with `shampoo ask`. The human decides
  from the issue alone, so a question has a short title, the background that
  forced the decision, the decision, the alternatives, the trade-offs and
  references, none empty. shampoo adds where the work was: its branch, its
  commit and the paths it changed. shampoo opens a GitHub issue and records
  it as a question of the task, without waiting for the answer. It needs no
  label: it tells its issues by its record.

  Background:
    Given a git repository with a commit
    And a branch "task-a"

  @sha:1149570ef331
  Scenario: A question opens an issue and records it
    When I run "shampoo ask" with the question
      | title        | How should pull requests be merged?                  |
      | background   | The task adds merging, and the docs name no method.  |
      | decision     | Merge by squash.                                     |
      | alternatives | A merge commit.                                      |
      | tradeoffs    | A linear history, but the commits of a task are lost. |
      | references   | internal/merge.go:12, https://github.example/pull/7  |
    Then the exit code is 0
    And stdout contains "https://github.example/issues/1"
    And an issue without a label is open titled "How should pull requests be merged?"
    And the issue is recorded as a question of the task "task-a"
    And the issue says "The task adds merging, and the docs name no method."
    And the issue says "Merge by squash."
    And the issue says "A merge commit."
    And the issue says "A linear history, but the commits of a task are lost."
    And the issue says "internal/merge.go:12"
    And the issue says "https://github.example/pull/7"
    And the issue says "reply here and close this issue"

  @sha:6a5c2c430d34
  Scenario: The issue of a question says where the work was
    Given a changed file "lib.go"
    And the changes are committed
    And a changed file "main.go"
    When I run "shampoo ask" with a question
    Then the issue says "task-a"
    And the issue names the latest commit
    And the issue names the changed files "lib.go, main.go"

  @sha:48da813237bc
  Scenario: The issue of a question lists at most 20 changed files
    Given 23 changed files
    When I run "shampoo ask" with a question
    Then the issue names 20 changed files
    And the issue says "3 more"

  @sha:8b42da326d53
  Scenario: A question asked on the default branch has no changed file
    Given the default branch is checked out
    When I run "shampoo ask" with a question
    Then the exit code is 0
    And the issue names the latest commit
    And the issue names 0 changed files

  @sha:249ce5bc838f
  Scenario: A question missing fields is a workflow failure naming each
    When I run "shampoo ask" with a question without its "background, tradeoffs, references"
    Then the exit code is 2
    And stderr contains "background"
    And stderr contains "tradeoffs"
    And stderr contains "references"
    And no issue is open

  @sha:4b4ba676090c
  Scenario: A question with a title too long is a workflow failure
    When I run "shampoo ask" with a question whose title has 73 characters
    Then the exit code is 2
    And stderr contains "title"
    And stderr contains "72"
    And no issue is open

  @skip
  @sha:d91db346d643
  Scenario: A question too long for an issue is a workflow failure
    When I run "shampoo ask" with a question of 20000 references
    Then the exit code is 2
    And stderr contains "bytes of an issue"
    And no issue is open

  @skip
  @sha:04e0081b051c
  Scenario: Long paths of the changed files still open the issue
    Given 20 changed files with paths of 3500 characters
    When I run "shampoo ask" with a question
    Then the exit code is 0
    And the issue has at most 65536 characters
    And the issue says "more"

  @sha:8da7e451ef1e
  Scenario: A question is counted for its task
    Given a check "lint" that exits 0
    And a rule guarding edit with check "lint"
    And "shampoo ask" has asked a question
    And the branch "task-a" is committed and merged
    When I run "shampoo guard edit"
    Then the statistics have 1 question for task "task-a"
