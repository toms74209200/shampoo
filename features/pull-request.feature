Feature: Follow a pull request to its merge
  Once a task's guard has passed and its pull request is open,
  `shampoo next` follows the pull request's checks. The expected checks
  are the workflows whose `pull_request` filters match the pull request's
  changed paths. For each, the latest run on any of the pull request's
  commits counts. A missing or running check means wait, a failed one
  means fix, and when every expected check has passed, shampoo merges the
  pull request itself. A pull request that cannot be looked up is a workflow
  failure: only a branch that has none is told to open one.

  `shampoo next --wait` asks again while the action is `wait`, so that
  nobody polls: it merges the pull request once the checks pass and prints
  `merged`, or prints whatever other action a check gives, as
  `shampoo next` does. Between two checks it sleeps for 30s, doubled each
  round up to 10m, drawn at random between half of that and the whole, and
  says on stderr, one line a round, what it waits for and when it checks
  again. A check that fails ends the wait with its failure, and
  `max-wait-minutes` still limits the wait. `--timeout <duration>` bounds
  it: when it runs out, the last `wait` is printed with exit 0. Neither
  limit is slept past. `SHAMPOO_WAIT_SCALE`, a positive number, scales the
  intervals, so that a scenario does not take minutes.

  Background:
    Given a git repository with a commit
    And a task source "todo.md"
    And a branch "task-a"
    And a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a changed file "main.go"

  @sha:8e74d666a254
  Scenario: A pull request whose expected workflow is running waits
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running on the latest commit
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "wait"
    And the next action has "branch" "task-a"

  @sha:816f3ed2e0e9
  Scenario: A pull request with no run of an expected workflow waits
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    When I run "shampoo next"
    Then the next action is "wait"

  @sha:a55e4887082a
  Scenario: A workflow without paths is expected for every change
    Given a workflow "go" on pull requests to paths "**.go"
    And a workflow "commit" on pull requests
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    When I run "shampoo next"
    Then the next action is "wait"

  @sha:2a3976750c39
  Scenario: A workflow whose paths the change does not touch is not expected
    Given a workflow "go" on pull requests to paths "**.go"
    And a workflow "docs" on pull requests to paths "docs/**"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    When I run "shampoo next"
    Then the next action is "merged"

  @sha:ab94220fb8b1
  Scenario: A pull request whose expected workflow failed is fixed
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has failed on the latest commit
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "fix-pr"
    And the next action has "branch" "task-a"
    And the next action names the failed workflow "go" with its run's URL
    And the pull request is not merged

  @sha:4fa323b79b39
  Scenario: A pull request whose expected workflows passed is merged
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "merged"
    And the next action has "branch" "task-a"
    And the pull request is merged with "--merge"

  @sha:dddfb8a18d1d
  Scenario: A run on an earlier commit of the pull request counts
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    And the run pushed a commit to the pull request
    When I run "shampoo next"
    Then the next action is "merged"

  @sha:c9d95bcf4dda
  Scenario: A run that did not execute is not a result
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    And the run pushed a commit to the pull request
    And the workflow "go" did not execute on the latest commit
    When I run "shampoo next"
    Then the next action is "merged"

  @sha:36cbd36ea7e4
  Scenario: The latest run of a workflow counts
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has failed on the latest commit
    And the workflow "go" has succeeded on the latest commit
    When I run "shampoo next"
    Then the next action is "merged"

  @sha:9c6d364ff572
  Scenario: The merge method follows the settings
    Given settings merging by "squash"
    And a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    When I run "shampoo next"
    Then the pull request is merged with "--squash"

  @sha:fabf4a40e115
  Scenario: Waiting longer than the limit is a workflow failure
    Given settings waiting at most 0 minutes for checks
    And a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running on the latest commit
    When I run "shampoo next"
    Then the exit code is 2
    And the pull request is not merged

  @sha:af19683f8261
  Scenario: A wait ends in the merge once the expected workflow passes
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running for the first 2 lists of runs, then has concluded "success"
    And the intervals of the wait are scaled by "0.0001"
    When I run "shampoo next --wait"
    Then the exit code is 0
    And the next action is "merged"
    And the next action has "branch" "task-a"
    And the pull request is merged with "--merge"
    And stderr has 2 lines, each naming "go"

  @sha:e4479b4f6df6
  Scenario: A wait ends in the fix once the expected workflow fails
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running for the first 2 lists of runs, then has concluded "failure"
    And the intervals of the wait are scaled by "0.0001"
    When I run "shampoo next --wait"
    Then the exit code is 0
    And the next action is "fix-pr"
    And the next action names the failed workflow "go" with its run's URL
    And the pull request is not merged
    And stderr has 2 lines, each naming "go"

  @sha:0a64ab9fe7f3
  Scenario: The intervals of a wait grow to their cap
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running for the first 7 lists of runs, then has concluded "success"
    And the intervals of the wait are scaled by "0.0001"
    When I run "shampoo next --wait"
    Then the next action is "merged"
    And stderr names, one line a round, an interval within these bounds times the scale:
      | round | at least | at most |
      | 1     | 15s      | 30s     |
      | 2     | 30s      | 1m      |
      | 3     | 1m       | 2m      |
      | 4     | 2m       | 4m      |
      | 5     | 4m       | 8m      |
      | 6     | 5m       | 10m     |
      | 7     | 5m       | 10m     |

  @sha:d364517e0ad0
  Scenario: A wait that outlasts its timeout prints the last wait
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running on the latest commit
    When I run "shampoo next --wait --timeout 1s"
    Then the exit code is 0
    And the next action is "wait"
    And the next action has "branch" "task-a"
    And stdout is what "shampoo next" prints
    And the next action has only "action" and "branch"
    And stderr has 1 lines, each naming "go"
    And the pull request is not merged

  @sha:b6a5e7ccb969
  Scenario: A wait that reaches the longest wait for checks is a workflow failure
    Given settings waiting at most 1 minutes for checks
    And a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the latest commit of the pull request was made 58 seconds ago
    And the workflow "go" is running on the latest commit
    When I run "shampoo next --wait"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "max-wait-minutes"
    And the pull request is not merged

  @sha:a0c2b9f4e5b3
  Scenario: A check that fails ends the wait with its failure
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running on the latest commit
    And listing the runs fails after 2 lists
    And the intervals of the wait are scaled by "0.0001"
    When I run "shampoo next --wait"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "HTTP 502"
    And stderr has 2 lines saying when it checks again

  @sha:a5d169993270
  Scenario Outline: A scale of the intervals that is not a positive number is a workflow failure
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" is running on the latest commit
    And the intervals of the wait are scaled by "<scale>"
    When I run "shampoo next --wait"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "SHAMPOO_WAIT_SCALE"

    Examples:
      | scale |
      | fast  |
      | 0     |
      | -1    |

  @skip
  @sha:b428f6a54c77
  Scenario Outline: A pull request that cannot be looked up is a workflow failure
    Given a workflow "go" on pull requests to paths "**.go"
    And "shampoo guard task" has passed
    And the changes are committed
    And a pull request is open for the branch
    And the workflow "go" has succeeded on the latest commit
    And "gh <call>" fails
    When I run "shampoo <command>"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "HTTP 502"
    And the pull request is not merged

    Examples:
      | call    | command     |
      | pr list | next        |
      | pr view | next        |
      | pr list | next --wait |
      | pr view | next --wait |
