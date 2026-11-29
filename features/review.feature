Feature: Review a task against its policies
  When a policy is marked for review, a task whose guard has passed is
  reviewed before its pull request. `shampoo next` says to review, with
  the marked policies, the severities of findings and their fields, and
  the project's requirements on the review. The reviewing agent records
  its findings itself with `shampoo review`, which rejects findings
  without the fields of their severity. A `must` finding, of the change
  breaking a policy, sends the task back to its editing, and it is
  reviewed again once changed. Other findings are resolved by the agent
  that did the work with `shampoo review --resolve`, without another
  review; the task opens its pull request once a review has no `must`
  finding and every other finding is resolved. `must` findings that do
  not drop from one review to the next show a policy that does not
  settle what to do, and send the work to repair it. So do `must`
  findings that drop but are still found after too many reviews.

  Background:
    Given a git repository with a commit
    And a task source "todo.md"
    And a branch "task-a"
    And a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a changed file "main.go"

  @sha:47b32f4db431
  Scenario: Without a policy for review, a passed task opens a pull request
    Given a policy "layout"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"

  @sha:a9a17e9269f6
  Scenario: A passed task with a policy for review is reviewed first
    Given a policy "layout"
    And a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the exit code is 0
    And the next action is "review"
    And the next action has "branch" "task-a"
    And the next action has the policies "functions"

  @skip
  @sha:f20abb47bd28
  Scenario: The review is told the severities of findings and their fields
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the next action has the severities "must, task, imo, nit"
    And the next action has the severity "must" with the fields "policy, at, evidence, fix"
    And the next action has the severity "task" with the fields "title, cases"
    And the next action has the severity "imo" with the fields "alternative, tradeoff"
    And the next action has the severity "nit" with the fields "fix"

  @sha:84b6830dacb6
  Scenario: The requirements on the review are handed over
    Given a policy "functions" for review
    And settings requiring "model" "claude-opus-5-5" of the review
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the next action has the requirement "model" "claude-opus-5-5"

  @skip
  @sha:54aa1d251b95
  Scenario: A review with a must finding sends the task back with it
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"
    And the next action has "branch" "task-a"
    And the next action has the must finding "a wrapper used once" on policy "functions"

  @sha:1fc9463d7c9e
  Scenario: A review without findings lets the task open a pull request
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found nothing
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"
    And the next action has no findings

  @skip
  @sha:5662284692ed
  Scenario: A task changed after a review with a must finding is reviewed again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"

  @sha:c0ed05b8634f
  Scenario: A task changed after a review without findings is not reviewed again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found nothing
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"

  @skip
  @sha:4675c3c716c2
  Scenario Outline: A finding other than must goes on to its resolution
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a <severity> finding "<text>"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"
    And the next action has the <severity> finding "<text>" with id 1

    Examples:
      | severity | text                         |
      | task     | an empty list is not handled |
      | imo      | a table instead of a switch  |
      | nit      | a typo in the help           |

  @skip
  @sha:caf71ef8b860
  Scenario Outline: A resolved finding other than must lets the task open a pull request
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a nit finding "a typo in the help"
    And the finding 1 is resolved as <resolution>
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"

    Examples:
      | resolution |
      | accepted   |
      | declined   |

  @skip
  @sha:7bb96db5e266
  Scenario: A task changed after a review without must findings is not reviewed again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a nit finding "a typo in the help"
    And the finding 1 is resolved as accepted
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"

  @skip
  @sha:cf475d79075d
  Scenario: A task changed with a finding unresolved is not reviewed again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions" and a nit finding "a typo in the help"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"
    And the next action has the nit finding "a typo in the help" with id 2

  @skip
  @sha:8df902819b08
  Scenario: A task changed with every other finding resolved is reviewed again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions" and a nit finding "a typo in the help"
    And the finding 2 is resolved as declined
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"

  @skip
  @sha:a8ba8ff12549
  Scenario: Findings that drop from one review to the next keep the task going
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"

  @skip
  @sha:151b32124af1
  Scenario: Findings that do not drop repair the harness
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "repair-harness"
    And the next action has "branch" "task-a"
    And the next action has the policies "functions"

  @skip
  @sha:20f6e5c0b4b9
  Scenario: Findings other than must do not count against convergence
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions" and 3 nit findings
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"

  @sha:154a9dc4cf1c
  Scenario: A review of another task does not count
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found nothing
    And the changes are committed
    And a branch "task-b"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the next action has "branch" "task-b"

  @skip
  @sha:59d7e59957dc
  Scenario: A finding on a policy not marked for review is a workflow failure
    Given a policy "layout"
    And a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "layout"
    Then the exit code is 2

  @skip
  @sha:225c03f6d9be
  Scenario Outline: A finding without a field of its severity is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a <severity> finding without "<field>"
    Then the exit code is 2
    And stderr contains "<field>"
    And the review is not recorded

    Examples:
      | severity | field       |
      | must     | policy      |
      | must     | at          |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @skip
  @sha:b127e22a3eb7
  Scenario: A finding with a field not of its severity is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a nit finding with "comment"
    Then the exit code is 2
    And stderr contains "comment"
    And the review is not recorded

  @skip
  @sha:6ce834b19d10
  Scenario: A finding of an unknown severity is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a finding of severity "should"
    Then the exit code is 2
    And stderr contains "should"
    And the review is not recorded

  @skip
  @sha:0b22d7b1440c
  Scenario: Every violation of a review is named at once
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a nit finding without "fix" and an imo finding without "tradeoff"
    Then the exit code is 2
    And stderr contains "fix"
    And stderr contains "tradeoff"

  @skip
  @sha:f9d067ddb4d0
  Scenario: Resolving a finding prints nothing
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a nit finding "a typo in the help"
    When I run "shampoo review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty

  @skip
  @sha:558127b98b73
  Scenario Outline: Resolving what is not a finding other than must is a usage error
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions" and a nit finding "a typo in the help"
    When I run "shampoo review --resolve <id> <resolution>"
    Then the exit code is 2

    Examples:
      | id | resolution |
      | 1  | accepted   |
      | 3  | accepted   |
      | 2  | ignored    |

  @skip
  @sha:5202a5888fef
  Scenario: Findings that do not drop count against the repair budget
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And settings allowing 0 failed attempt in harness repair
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "hand-to-human"

  @skip
  @sha:365a4d338611
  Scenario: A task whose commits changed after a review with a must finding is reviewed again
    Given a policy "pull-requests" for review
    And the changes are committed
    And "shampoo guard task" has passed
    And the review found a must finding "one commit mixes two changes" on policy "pull-requests"
    And the commits are made again with the same tree
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"

  @skip
  @sha:25d99797fbe5
  Scenario: Findings still found after too many reviews repair the harness
    Given a policy "functions" for review
    And settings allowing 2 reviews of a task
    And "shampoo guard task" has passed
    And the review found 3 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "repair-harness"
    And the next action has the policies "functions"

  @skip
  @sha:01bfebaefe5d
  Scenario: Findings that drop within the reviews of a task go on editing
    Given a policy "functions" for review
    And settings allowing 2 reviews of a task
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"

  @skip
  @sha:eb1324eb9519
  Scenario: A review whose findings do not drop stops to repair the harness
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions"
    Then the exit code is 3
    And the next action is "repair-harness"
    And the next action has "branch" "task-a"
    And the next action has the policies "functions"

  @skip
  @sha:bdcae46d494d
  Scenario: A review beyond the repair budget stops to hand the task to a human
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And settings allowing 0 failed attempt in harness repair
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions"
    Then the exit code is 4
    And the next action is "hand-to-human"
    And the next action has "branch" "task-a"

  @skip
  @sha:913507fa55b2
  Scenario: A review with findings beyond the reviews of a task stops to repair the harness
    Given a policy "functions" for review
    And settings allowing 1 reviews of a task
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions"
    Then the exit code is 3
    And the next action is "repair-harness"

  @skip
  @sha:b6cc248b3a29
  Scenario: A review whose findings drop prints nothing
    Given a policy "functions" for review
    And settings allowing 0 reviews whose findings do not drop
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions"
    Then the exit code is 0
    And stdout is empty
