Feature: Guard a transition
  `shampoo guard <transition>` selects the rules that guard the transition
  and whose paths cover what changed, runs each of their checks once in the
  order of their needs, and judges the rules after each check. A check is
  skipped when a check it needs failed or was skipped. The guard stops
  when a judgment reaches its rule's stop. It exits 0 on pass, 1 on a
  task failure, 2 on a workflow failure, 3 when a stop sends the work to
  harness repair, and 4 when failed repairs exceed their limit.
  `shampoo hook <transition>` runs the same guard for an agent's hook: it
  exits 0 and answers the hook in one JSON object carrying every agent's
  fields.

  aoni reads the same `.shampoo/`. What only aoni acts on is ignored: the
  `human_review` of a rule, a rule whose judge decides nothing but whether
  a human review applies, and `[state-machine.human-review]`.

  Background:
    Given a git repository with a commit

  @sha:fefade2e2479
  Scenario: A passing check lets the edit through
    Given a check "lint" that exits 0
    And a rule guarding edit with check "lint"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 0

  @sha:0cbc8fed24a4
  Scenario: A violation sends the edit back
    Given a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And stderr contains "no-todo"
    And stderr contains "found TODO"

  @sha:7e7b2cd6655c
  Scenario: A misbehaving check is a workflow failure
    Given a check "lint" that exits 2
    And a rule guarding edit with check "lint" judging exit 2 as a workflow failure
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 2

  @sha:9043b0b89519
  Scenario: A judge command deciding a violation sends the edit back
    Given a check "test" that exits 0
    And a rule "coverage" guarding edit with check "test" whose judge prints "too low" and exits 1
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And stderr contains "coverage"
    And stderr contains "too low"

  @sha:bd5660afc27d
  Scenario: A judge charging its budget lets the edit through
    Given a check "test" that exits 0
    And a rule guarding edit with check "test" whose judge exits 3 charging its budget
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 0

  @sha:62697e11cb9a
  Scenario: A rule whose paths miss the change is not checked
    Given a check "lint" that exits 1
    And a rule guarding edit for paths "**.go" with check "lint"
    And a changed file "README.md"
    When I run "shampoo guard edit"
    Then the exit code is 0

  @sha:b7d57b6bd7cf
  Scenario: A rule guarding another transition is not checked
    Given a check "lint" that exits 1
    And a rule guarding pr with check "lint"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 0

  @sha:5491bdd775c8
  Scenario: Rules pointing to the same check share one run
    Given a check "test" that records that it ran
    And a rule guarding edit with check "test"
    And a rule guarding edit with check "test"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the check "test" has run once

  @sha:b417c4a066bf
  Scenario: A check runs after the checks it needs
    Given a check "build" that records that it ran
    And a check "acceptance" that needs "build" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the checks ran in the order "build", "acceptance"

  @sha:cf230dc7a5e4
  Scenario: A violation within its budget does not stop the checks that do not need its check
    Given a check "build" that exits 1
    And a rule "build" guarding edit with check "build"
    And a check "lint" that records that it ran
    And a rule "lint" guarding edit with check "lint"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And the check "lint" has run once

  @sha:e9776d735272
  Scenario: A check is skipped when a check it needs fails
    Given a check "build" that exits 1
    And a rule guarding edit with check "build"
    And a check "acceptance" that needs "build" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And the check "acceptance" has not run
    And stderr contains "check acceptance is skipped: check build failed"

  @sha:d42c07679204
  Scenario: A check that needs a skipped check is skipped
    Given a check "build" that exits 1
    And a rule guarding edit with check "build"
    And a check "image" that needs "build" and records that it ran
    And a check "acceptance" that needs "image" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And the check "image" has not run
    And the check "acceptance" has not run
    And stderr contains "check acceptance is skipped: check build failed"

  @sha:a7b3b7824872
  Scenario: A failed check that no rule judges fails the rules of the checks that need it
    Given a check "build" that prints "cannot compile" and exits 1
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "scenarios" guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And the check "acceptance" has not run
    And stderr contains "scenarios"
    And stderr contains "cannot compile"

  @sha:d23b686309e0
  Scenario: A misbehaving check that no rule judges is a workflow failure of the rules that need it
    Given a check "build" that exits 2
    And a check "acceptance" that needs "build" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 2
    And the check "acceptance" has not run

  @sha:1e5673636d80
  Scenario: Repeated failures of a check that no rule judges send the work to harness repair
    Given a check "build" that exits 1
    And a check "acceptance" that needs "build" and records that it ran
    And a rule "scenarios" guarding edit with check "acceptance" and a stop at 2 violations in the latest 2 runs
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 3
    And stderr contains "scenarios exceeds its budget"

  @sha:0ae775087671
  Scenario: A check charging its budget does not skip the checks that need it
    Given a check "build" that exits 3
    And a rule guarding edit with check "build" judging exit 3 as a charge to its budget
    And a check "acceptance" that needs "build" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 0
    And the check "acceptance" has run once

  @sha:bf8b658d0a1d
  Scenario: A violation found by a judge command does not skip the checks that need its check
    Given a check "test" that exits 0
    And a rule "coverage" guarding edit with check "test" whose judge prints "too low" and exits 1
    And a check "acceptance" that needs "test" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And the check "acceptance" has run once

  @sha:d3c9f18f1743
  Scenario: A violation exceeding a zero budget stops the checks after it
    Given a check "build" that exits 1
    And a rule guarding edit with check "build" and a zero budget
    And a check "acceptance" that needs "build" and records that it ran
    And a rule guarding edit with check "acceptance"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 3
    And the check "acceptance" has not run

  @sha:0f83e4f59d23
  Scenario: Every rule on a check is judged before stopping
    Given a check "lint" that exits 1
    And a rule "strict" guarding edit with check "lint" and a zero budget
    And a rule "lenient" guarding edit with check "lint"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 3
    And stderr contains "strict"
    And stderr contains "lenient"

  @sha:8a0d183c5d4b
  Scenario: Nothing changed since the last pass runs no check
    Given a check "test" that records that it ran
    And a rule guarding edit with check "test"
    And a changed file "main.go"
    And "shampoo guard edit" has passed
    When I run "shampoo guard edit"
    Then the check "test" has run once

  @sha:9a63ec93bf2f
  Scenario: A change after the last pass is checked
    Given a check "test" that records that it ran
    And a rule guarding edit with check "test"
    And a changed file "main.go"
    And "shampoo guard edit" has passed
    And a changed file "README.md"
    When I run "shampoo guard edit"
    Then the check "test" has run twice

  @sha:e68a4f5d750f
  Scenario: Violations burning a budget fast send the work to harness repair
    Given a check "lint" that exits 1
    And a rule "no-todo" guarding edit with check "lint" and a stop at 2 violations in the latest 2 runs
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 3
    And stderr contains "no-todo exceeds its budget"
    And stderr contains "repair the harness"

  @sha:5e1af9e95f01
  Scenario: A budget burnt through the window is reported
    Given a check "lint" that exits 1
    And a rule "no-todo" guarding edit with check "lint" and a budget of 1 violation in 2 runs
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And stderr contains "no-todo burns its budget"

  @sha:90fa3c0a6750
  Scenario: Failed repairs beyond their limit hand the task to a human
    Given settings allowing 1 failed attempt in harness repair
    And a check "lint" that exits 1
    And a rule guarding edit with check "lint" and a zero budget
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 4

  @sha:98e6ba68126e
  Scenario: A merged task is summarized into statistics
    Given a branch "task-a"
    And a check "lint" that exits 0
    And a rule guarding edit with check "lint"
    And a changed file "main.go"
    And "shampoo guard edit" has passed
    And the branch "task-a" is committed and merged
    When I run "shampoo guard edit"
    Then the statistics have a line for task "task-a"

  @sha:c4a489b31d31
  Scenario: An unchanged tree after a failure is not checked again
    Given a check "lint" that records that it ran and exits 1
    And a rule guarding edit with check "lint"
    And a changed file "main.go"
    And "shampoo guard edit" has run
    When I run "shampoo guard edit"
    Then the exit code is 1
    And the check "lint" has run once

  @sha:1058bc79c62e
  Scenario: A rule guarding task is checked when the task is done
    Given a branch "task-a"
    And a check "lint" that exits 1
    And a rule guarding task with check "lint"
    And a changed file "main.go"
    When I run "shampoo guard task"
    Then the exit code is 1

  @sha:16db287a50df
  Scenario: A task's committed changes are checked when the task is done
    Given a branch "task-a"
    And a check "lint" that records that it ran
    And a rule guarding task with check "lint"
    And a changed file "main.go"
    And the changes are committed
    When I run "shampoo guard task"
    Then the check "lint" has run once

  @sha:065e5b2a73fd
  Scenario: Violations at edit do not count toward the stop at task
    Given a check "lint" that exits 1
    And a rule "no-todo" guarding edit and task with check "lint" and a stop at task of 2 violations in the latest 2 runs
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    And "shampoo guard edit" has run
    When I run "shampoo guard task"
    Then the exit code is 1

  @sha:62568703dfe5
  Scenario: The default stop at edit lets a change fail on its way
    Given a check "lint" that exits 1
    And a rule guarding edit with check "lint" and the default budgets
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1

  @sha:1c516ddd6998
  Scenario: A file ignored after a check leaves the change
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "scratch.txt" with check "lint"
    And a changed file "scratch.txt"
    And "shampoo guard task" has run
    And "scratch.txt" is ignored in this clone
    And a changed file "main.go"
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:1810d5a4394d
  Scenario: A tracked file stays in the change though it is ignored
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "README.md" with check "lint"
    And "README.md" is ignored in this clone
    And a changed file "README.md"
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:7be0b628e041
  Scenario Outline: A change to a file whose changes git is told to pass over is checked
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "README.md" with check "lint"
    And "README.md" is marked "<mark>" in the index
    And a changed file "README.md"
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

    Examples:
      | mark             |
      | assume-unchanged |
      | skip-worktree    |

  @sha:bf8a01a2896b
  Scenario: The deletion of a file assumed unchanged is checked
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "README.md" with check "lint"
    And "README.md" is marked "assume-unchanged" in the index
    And "README.md" is deleted
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:36c2810d2c99
  Scenario: A file left out of a sparse checkout is not a change
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "docs/guide.md" with check "lint"
    And a changed file "docs/guide.md"
    And the changes are committed
    And a sparse checkout without "docs"
    And a changed file "main.go"
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has not run

  @sha:cf96b4dc268f
  Scenario: A file written outside a sparse checkout is checked
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "docs/new.md" with check "lint"
    And a changed file "docs/guide.md"
    And the changes are committed
    And a sparse checkout without "docs"
    And a changed file "docs/new.md"
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:e33a43fc1e93
  Scenario: A file rewritten at the same size in the second it was staged is checked
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "README.md" with check "lint"
    And "README.md" is rewritten at the same size in the second it was staged
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:a9df2ec3f5f3
  Scenario: A temporary directory inside the worktree adds nothing to the change
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "tmp/**" with check "lint"
    And the temporary directory is "tmp" in the worktree
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has not run

  @sha:737e5865bb3b
  Scenario: A guard leaves the user's index as it was
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And "README.md" is marked "assume-unchanged" in the index
    And a changed file "README.md"
    And the index is noted
    When I run "shampoo guard task"
    Then the exit code is 0
    And the index is as noted

  @sha:a7594775eb0d
  Scenario: A guard leaves a split index as it was
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a split index
    And a changed file "README.md"
    And the index is noted
    When I run "shampoo guard task"
    Then the exit code is 0
    And the index is as noted

  @sha:7d83fc570357
  Scenario: A file in a merge conflict is checked
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "README.md" with check "lint"
    And "README.md" is in a merge conflict
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:c95da2435df7
  Scenario: A change to a skip-worktree file git is told to expect is checked
    Given a check "lint" that records that it ran
    And a rule guarding task for paths "README.md" with check "lint"
    And the git setting "sparse.expectFilesOutsideOfPatterns" is "true"
    And "README.md" is marked "skip-worktree" in the index
    And a changed file "README.md"
    When I run "shampoo guard task"
    Then the exit code is 0
    And the check "lint" has run once

  @sha:af62c9ab1b68
  Scenario: A guard leaves the index of a submodule as it was
    Given a check "lint" that exits 0
    And a rule guarding task with check "lint"
    And a submodule "module" with a file touched since it was checked out
    And the index is noted
    When I run "shampoo guard task"
    Then the exit code is 0
    And the index is as noted

  @sha:c27c283b5dce
  Scenario: A violation answers a hook in JSON that sends the agent back
    Given a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint"
    And a changed file "main.go"
    When I run "shampoo hook edit"
    Then the exit code is 0
    And the answer has "code" 1
    And the answer has "decision" "block"
    And the answer's "reason" contains "found TODO"
    And the answer's "followup_message" contains "found TODO"
    And the answer's "additional_context" contains "found TODO"

  @sha:679c15a12cc7
  Scenario: A stop to harness repair answers a hook in JSON that sends the agent back
    Given a check "lint" that exits 1
    And a rule "strict" guarding edit with check "lint" and a zero budget
    And a changed file "main.go"
    When I run "shampoo hook edit"
    Then the exit code is 0
    And the answer has "code" 3
    And the answer has "decision" "block"
    And the answer's "reason" contains "repair the harness"

  @sha:6d380502a7f0
  Scenario: A pass answers a hook in JSON that lets the agent go on
    Given a check "lint" that exits 0
    And a rule guarding edit with check "lint"
    And a changed file "main.go"
    When I run "shampoo hook edit"
    Then the exit code is 0
    And the answer has "code" 0
    And the answer has no "decision"
    And the answer has no "followup_message"

  @sha:8e22f1440169
  Scenario: A workflow failure answers a hook in JSON that shows it to the human
    Given a check "lint" that exits 2
    And a rule guarding edit with check "lint" judging exit 2 as a workflow failure
    And a changed file "main.go"
    When I run "shampoo hook edit"
    Then the exit code is 0
    And the answer has "code" 2
    And the answer has no "decision"
    And the answer's "systemMessage" contains "workflow-failure"

  @sha:d49e4cab1ea7
  Scenario: Repairs beyond their limit answer a hook in JSON that shows it to the human
    Given settings allowing 1 failed attempt in harness repair
    And a check "lint" that exits 1
    And a rule guarding edit with check "lint" and a zero budget
    And a changed file "main.go"
    And "shampoo guard edit" has run
    And a changed file "main.go"
    When I run "shampoo hook edit"
    Then the exit code is 0
    And the answer has "code" 4
    And the answer has no "decision"
    And the answer's "systemMessage" contains "hand the task to a human"

  @sha:6e08093c23d6
  Scenario: A guard asked for JSON is a usage error
    When I run "shampoo guard edit --json"
    Then the exit code is 2
    And stderr contains "shampoo hook <transition>"

  @sha:b32dde0e99af
  Scenario: A rule keeps guarding when aoni reads a human review in it
    Given a check "lint" that prints "found TODO" and exits 1
    And a rule "no-todo" guarding edit with check "lint" and the human review "always"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 1
    And stderr contains "no-todo"

  @sha:715d07e88fac
  Scenario: A rule deciding only aoni's human review is not checked
    Given a check "bump" that records that it ran and exits 1
    And a rule "dependency-updates" that only decides whether aoni asks for a human review with check "bump"
    And a changed file "go.mod"
    When I run "shampoo guard edit"
    Then the exit code is 0
    And the check "bump" has not run

  @sha:531e2d0f18c3
  Scenario: The settings of aoni's human review are ignored
    Given a check "lint" that exits 0
    And a rule guarding edit with check "lint"
    And the settings show aoni's human review in "difit"
    And a changed file "main.go"
    When I run "shampoo guard edit"
    Then the exit code is 0
