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

  @sha:c09d760a3b34
  Scenario: The review is told the change of the task as two trees
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the change of the next action shows "main.go"
    And the next action has no findings

  @sha:01c6afd0ced1
  Scenario: A review again is told only the change since the previous review
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the change of the next action shows "lib.go"
    And the change of the next action does not show "main.go"

  @sha:5c68a6db129f
  Scenario: A review again is told the change since the previous review when the commits are remade
    Given a policy "functions" for review
    And the changes are committed
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "lib.go"
    And the changes are committed
    And the commits are squashed
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the change of the next action shows "lib.go"
    And the change of the next action does not show "main.go"

  @sha:ace26958652c
  Scenario: A review again is told the findings of the previous review and their resolutions
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions" and a nit finding "a typo in the help"
    And the finding 2 is resolved as declined
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the next action has the must finding "a wrapper used once" on policy "functions"
    And the next action has the nit finding "a typo in the help" resolved as declined

  @sha:7861091c3874
  Scenario: The prompt for the reviewing agent carries the review
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the prompt of the next action contains the change of the next action
    And the prompt of the next action contains "functions"
    And the prompt of the next action contains "shampoo review"

  @sha:48fabcac11ab
  Scenario: The prompt for a review again carries the findings of the previous review
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the prompt of the next action contains the change of the next action
    And the prompt of the next action contains "a wrapper used once"

  @sha:a106457c34c1
  Scenario: The prompt names only the severities in use and their fields
    Given a policy "functions" for review
    And settings using the severities "must, nit"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the prompt of the next action contains "evidence"
    And the prompt of the next action does not contain "tradeoff"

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

  @sha:59d7e59957dc
  Scenario: A finding on a policy not marked for review is a workflow failure
    Given a policy "layout"
    And a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "layout"
    Then the exit code is 2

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

  @sha:b127e22a3eb7
  Scenario: A finding with a field not of its severity is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a nit finding with "comment"
    Then the exit code is 2
    And stderr contains "comment"
    And the review is not recorded

  @sha:6ce834b19d10
  Scenario: A finding of an unknown severity is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a finding of severity "should"
    Then the exit code is 2
    And stderr contains "should"
    And the review is not recorded

  @sha:0b22d7b1440c
  Scenario: Every violation of a review is named at once
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a nit finding without "fix" and an imo finding without "tradeoff"
    Then the exit code is 2
    And stderr contains "fix"
    And stderr contains "tradeoff"

  @sha:f9d067ddb4d0
  Scenario: Resolving a finding prints nothing
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a nit finding "a typo in the help"
    When I run "shampoo review --resolve 1 accepted"
    Then the exit code is 0
    And stdout is empty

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

  @sha:5759c9ff9589
  Scenario Outline: A text of a finding longer than the limit is rejected
    Given a policy "functions" for review
    And settings limiting the text of a finding to 10 characters
    And "shampoo guard task" has passed
    When I run "shampoo review" with a <severity> finding whose "<field>" has 11 characters
    Then the exit code is 2
    And stderr contains "<field>"
    And the review is not recorded

    Examples:
      | severity | field       |
      | must     | evidence    |
      | must     | fix         |
      | task     | title       |
      | task     | cases       |
      | imo      | alternative |
      | imo      | tradeoff    |
      | nit      | fix         |

  @sha:573e7b5633aa
  Scenario Outline: A text of a finding within the limit is recorded
    Given a policy "functions" for review
    And settings limiting the text of a finding to 10 characters
    And "shampoo guard task" has passed
    When I run "shampoo review" with a <severity> finding whose "<field>" has 10 characters
    Then the exit code is 0

    Examples:
      | severity | field |
      | nit      | fix   |
      | task     | cases |

  @sha:3a4403bb0967
  Scenario Outline: A text of a finding is limited to 500 characters by default
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a nit finding whose "fix" has <count> characters
    Then the exit code is <code>

    Examples:
      | count | code |
      | 500   | 0    |
      | 501   | 2    |

  @sha:8901b290a540
  Scenario: A limit of no characters on the text of a finding is a workflow failure
    Given a policy "functions" for review
    And settings limiting the text of a finding to 0 characters
    When I run "shampoo next"
    Then the exit code is 2

  @sha:0e612859b16c
  Scenario: A must finding at a line the change does not add is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md"
    Then the exit code is 2
    And stderr contains "README.md"
    And the review is not recorded

  @sha:d77433cc11e8
  Scenario: A must finding past the lines the change adds is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 2 of "main.go"
    Then the exit code is 2
    And stderr contains "main.go"

  @sha:75f1d981d102
  Scenario: A must finding at a line the change removes is recorded
    Given a policy "functions" for review
    And a removed line 1 of "README.md"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at the removed line 1 of "README.md"
    Then the exit code is 0

  @sha:c876eb9c5b68
  Scenario: A must finding at a commit outside the change is rejected
    Given a policy "functions" for review
    And the changes are committed
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at the first commit
    Then the exit code is 2
    And stderr contains "commit"

  @sha:d3bc67c0fdd4
  Scenario: A must finding at a commit of the change is recorded
    Given a policy "functions" for review
    And the changes are committed
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at the latest commit
    Then the exit code is 0

  @sha:9e29667b4192
  Scenario: A must finding at a line the changes since the previous review did not touch is rejected as late
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "main.go"
    Then the exit code is 2
    And stderr contains "late"
    And the review is not recorded

  @sha:bf89f9550f29
  Scenario: A must finding at a line changed since the previous review is recorded
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 2 of "main.go"
    Then the exit code is 0

  @sha:43f10788b56d
  Scenario: A must finding at a late line and a line changed since the previous review is recorded
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at lines 1 and 2 of "main.go"
    Then the exit code is 0

  @sha:0ed9c863c63b
  Scenario: A must finding at a removed line the changes since the previous review did not touch is rejected as late
    Given a policy "functions" for review
    And a removed line 1 of "README.md"
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at the removed line 1 of "README.md"
    Then the exit code is 2
    And stderr contains "late"

  @sha:d5efe07456fa
  Scenario: A must finding at a commit is not rejected as late
    Given a policy "functions" for review
    And the changes are committed
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And the commits are made again with the same tree
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at the latest commit
    Then the exit code is 0

  @sha:2e6dabf4f9ec
  Scenario: Without rejecting late must findings, a late must finding is recorded
    Given a policy "functions" for review
    And settings not rejecting late must findings
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "main.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "main.go"
    Then the exit code is 0

  @skip
  @sha:3123cd4c005e
  Scenario: A must finding at an unchanged line caused by a line of the change is recorded
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" caused by line 1 of "main.go"
    Then the exit code is 0

  @skip
  @sha:585d97e92287
  Scenario: A must finding caused by a line outside the change is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "main.go" caused by line 1 of "README.md"
    Then the exit code is 2
    And stderr contains "caused_by"
    And the review is not recorded

  @skip
  @sha:0fd2feb59013
  Scenario: A must finding caused by a line of the change and a line outside it is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" caused by line 1 of "main.go" and line 1 of "README.md"
    Then the exit code is 2
    And stderr contains "caused_by"
    And the review is not recorded

  @skip
  @sha:035bc9f95171
  Scenario: A must finding with an empty cause is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" with an empty cause
    Then the exit code is 2
    And stderr contains "caused_by"
    And the review is not recorded

  @skip
  @sha:426c5d4723ef
  Scenario: A must finding caused by a commit of the change is recorded
    Given a policy "functions" for review
    And the changes are committed
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" caused by the latest commit
    Then the exit code is 0

  @skip
  @sha:cc273dbf807e
  Scenario: A must finding caused by a removed line of the change is recorded
    Given a policy "functions" for review
    And a removed line 1 of "README.md"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "main.go" caused by the removed line 1 of "README.md"
    Then the exit code is 0

  @skip
  @sha:133a06f228f3
  Scenario Outline: A finding other than must with a cause is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    When I run "shampoo review" with a <severity> finding caused by line 1 of "main.go"
    Then the exit code is 2
    And stderr contains "caused_by"
    And the review is not recorded

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @skip
  @sha:84421ed1c439
  Scenario: A must finding caused by a line the changes since the previous review did not touch is rejected as late
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" caused by line 1 of "main.go"
    Then the exit code is 2
    And stderr contains "late"
    And the review is not recorded

  @skip
  @sha:0a0e867b71b0
  Scenario: A must finding with a cause that repeats a finding is not rejected as late
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" caused by line 1 of "main.go" repeating the finding 1
    Then the exit code is 0

  @skip
  @sha:c0b0aeccfc9c
  Scenario: A must finding caused by a line changed since the previous review is recorded
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found 1 must finding on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" at line 1 of "README.md" caused by line 1 of "lib.go"
    Then the exit code is 0

  @sha:14372b677ef0
  Scenario: A disputed must finding is reviewed again without a change
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And the finding 1 is disputed because "the wrapper is a parse function"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the next action has the must finding "a wrapper used once" disputed because "the wrapper is a parse function"

  @sha:6e0f42121abc
  Scenario: A must finding neither disputed nor changed is still to be fixed
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "continue"

  @sha:14cdbbe999b7
  Scenario: A dispute is recorded
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    When I run "shampoo review --dispute 1" because "the wrapper is a parse function"
    Then the exit code is 0

  @sha:9ffb802c17da
  Scenario Outline: A dispute of a finding other than must is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a <severity> finding "a typo in the help"
    When I run "shampoo review --dispute 1" because "the help has no typo"
    Then the exit code is 2

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:0968995f8517
  Scenario: A dispute without a reason is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    When I run "shampoo review --dispute 1" without a reason
    Then the exit code is 2

  @sha:25ae471f543b
  Scenario: A dispute with a reason longer than the limit is rejected
    Given a policy "functions" for review
    And settings limiting the text of a finding to 10 characters
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper" on policy "functions"
    When I run "shampoo review --dispute 1" because "a parse function"
    Then the exit code is 2

  @sha:a6ad70c181ac
  Scenario: A must finding already disputed cannot be disputed again before the next review
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And the finding 1 is disputed because "the wrapper is a parse function"
    When I run "shampoo review --dispute 1" because "the wrapper is a deep module"
    Then the exit code is 2

  @sha:3a6d21a93dc3
  Scenario: A dispute of an id that names no finding is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    When I run "shampoo review --dispute 2" because "the wrapper is a parse function"
    Then the exit code is 2

  @sha:feec9d0d33ed
  Scenario: Disputes count toward the reviews of a task
    Given a policy "functions" for review
    And settings allowing 1 reviews of a task
    And "shampoo guard task" has passed
    And the review found 2 must findings on policy "functions"
    And the finding 1 is disputed because "the wrapper is a parse function"
    And the finding 2 is disputed because "the wrapper is a deep module"
    And the review found a must finding on policy "functions" repeating the finding 1
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "repair-harness"
    And the next action has the policies "functions"

  @sha:972b809b1eba
  Scenario: A dispute the next review withdraws lets the task open a pull request
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And the finding 1 is disputed because "the wrapper is a parse function"
    And the review found nothing
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "open-pr"

  @sha:124c327f6fd9
  Scenario: A must finding kept after a dispute is recorded although its lines are unchanged
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And the finding 1 is disputed because "the wrapper is a parse function"
    When I run "shampoo review" with a must finding on policy "functions" repeating the finding 1
    Then the exit code is 0

  @sha:01cc58be0003
  Scenario: A must finding kept after a dispute cannot be disputed again
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And the finding 1 is disputed because "the wrapper is a parse function"
    And the review found a must finding on policy "functions" repeating the finding 1
    When I run "shampoo review --dispute 1" because "the wrapper is still a parse function"
    Then the exit code is 2

  @sha:3c82d08e4a99
  Scenario: A must finding left unfixed is recorded again although its lines are unchanged
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" repeating the finding 1
    Then the exit code is 0

  @sha:98da93799fbb
  Scenario: A must finding repeating an id absent from the previous review is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" repeating the finding 2
    Then the exit code is 2
    And stderr contains "repeats"
    And the review is not recorded

  @sha:5a24cdc6a0c3
  Scenario Outline: A finding other than must repeating a finding is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions"
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a <severity> finding repeating the finding 1
    Then the exit code is 2
    And stderr contains "repeats"
    And the review is not recorded

    Examples:
      | severity |
      | task     |
      | imo      |
      | nit      |

  @sha:4c942919998e
  Scenario: A must finding repeating what is not a must finding of the previous review is rejected
    Given a policy "functions" for review
    And "shampoo guard task" has passed
    And the review found a must finding "a wrapper used once" on policy "functions" and a nit finding "a typo in the help"
    And the finding 2 is resolved as declined
    And a changed file "lib.go"
    And "shampoo guard task" has passed
    When I run "shampoo review" with a must finding on policy "functions" repeating the finding 2
    Then the exit code is 2
    And stderr contains "repeats"
    And the review is not recorded

  @sha:3865826612b5
  Scenario: The review is told only the severities in use
    Given a policy "functions" for review
    And settings using the severities "must, nit"
    And "shampoo guard task" has passed
    And no pull request is open
    When I run "shampoo next"
    Then the next action is "review"
    And the next action has the severities "must, nit"

  @sha:1cbe75f9cb8f
  Scenario: A finding of a severity not in use is rejected
    Given a policy "functions" for review
    And settings using the severities "must, nit"
    And "shampoo guard task" has passed
    When I run "shampoo review" with an imo finding
    Then the exit code is 2
    And stderr contains "imo"
    And the review is not recorded

  @sha:8bb75415d9ad
  Scenario: Severities in use without must are a workflow failure
    Given a policy "functions" for review
    And settings using the severities "task, nit"
    When I run "shampoo next"
    Then the exit code is 2
