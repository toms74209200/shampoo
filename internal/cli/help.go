package cli

const HelpText = `Usage: shampoo <command> [args]

  shampoo next                Print what to do next from state as JSON
  shampoo next --wait [--timeout <duration>]
                              Ask again while the action is wait
  shampoo guard <transition>  Run edit/task guard by hand (no stdin)
  shampoo hook <transition>   Run guard for agent hooks (input on stdin)
  shampoo policies            Print policies (JSON via policies --json)
  shampoo ask                 Open an issue to ask a human (JSON stdin)
  shampoo init                Set up shampoo in a project (JSON stdin)
  shampoo review              Record a review of the tree (JSON stdin)
  shampoo review --resolve <id> accepted|declined
                              Resolve a finding other than must
  shampoo review --dispute <id>
                              Dispute a must finding (reason as JSON stdin)
  shampoo help                Print what commands do (also -h, --help)
  shampoo version             Print build version (also -v, --version)
`
