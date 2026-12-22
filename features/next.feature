Feature: Say what to do next
  `shampoo next` looks at the current state and prints the next action as
  a JSON object, such as `{"action": "open-pr", "branch": "task-a"}`, for
  the agents and for the scripts running them. With `--wait` it asks again
  while the action is `wait` (pull-request.feature), and only then: any
  other action, one that needs a human included, is printed at once.

  Background:
    Given a git repository with a commit

  @sha:eff7194a8df6
  Scenario: With no task in progress, a task is taken from the source
    Given a task source "todo.md"
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "take-task"
    And the next action has "source" "todo.md"

  @sha:5bef18e8fe13
  Scenario: A task source that does not exist is a workflow failure
    Given a task source "todo.md" that does not exist
    When I run "shampoo next"
    Then the exit code is 2

  @sha:f0d7e7478372
  Scenario: A task whose guard has not passed goes on
    Given a task source "todo.md"
    And a branch "task-a"
    And a check "lint" that exits 1
    And a rule guarding task with check "lint"
    And a changed file "main.go"
    And "shampoo guard task" has run
    When I run "shampoo next"
    Then the next action is "continue"
    And the next action has "branch" "task-a"

  @sha:1ec42eed6d98
  Scenario: A task whose guard passed opens a pull request
    Given a task source "todo.md"
    And a branch "task-a"
    And a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"
    And the next action has "branch" "task-a"

  @sha:6ca30fba3843
  Scenario: A task over its rule's budget repairs the harness
    Given a task source "todo.md"
    And a branch "task-a"
    And a check "lint" that exits 1
    And a rule guarding task with check "lint" and a zero budget
    And a changed file "main.go"
    And "shampoo guard task" has run
    When I run "shampoo next"
    Then the next action is "repair-harness"
    And the next action has "branch" "task-a"

  @sha:4bc6e44803ab
  Scenario: A task over its limit of failed repairs is handed to a human
    Given a task source "todo.md"
    And settings allowing 0 failed attempt in harness repair
    And a branch "task-a"
    And a check "lint" that exits 1
    And a rule guarding task with check "lint" and a zero budget
    And a changed file "main.go"
    And "shampoo guard task" has run
    When I run "shampoo next"
    Then the next action is "hand-to-human"
    And the next action has "branch" "task-a"

  @skip
  @sha:cfd7c813cf49
  Scenario: A wait whose first action is not wait ends at once
    Given a task source "todo.md"
    And a branch "task-a"
    And a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next --wait"
    Then the exit code is 0
    And the next action is "open-pr"
    And stdout is what "shampoo next" prints
    And stderr is empty

  @skip
  @sha:edbad8794cc9
  Scenario: A wait does not wait for a task handed to a human
    Given a task source "todo.md"
    And settings allowing 0 failed attempt in harness repair
    And a branch "task-a"
    And a check "lint" that exits 1
    And a rule guarding task with check "lint" and a zero budget
    And a changed file "main.go"
    And "shampoo guard task" has run
    When I run "shampoo next --wait"
    Then the exit code is 0
    And the next action is "hand-to-human"
    And stderr is empty

  @skip
  @sha:b501b0a9b5ac
  Scenario Outline: A malformed timeout is a usage error
    Given a task source "todo.md"
    When I run "shampoo next <arguments>"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "<reason>"

    Examples:
      | arguments             | reason            |
      | --wait --timeout soon | soon              |
      | --wait --timeout 10   | missing unit      |
      | --wait --timeout 0s   | 0s                |
      | --wait --timeout -1m  | -1m               |
      | --wait --timeout      | needs an argument |
      | --timeout 1m          | without --wait    |
