package next

import (
	"slices"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
)

func Facts(lines []budget.Line, task string, state State, now time.Time) budget.Facts {
	known := false
	var told budget.Facts
	for _, line := range lines {
		if line.Task == task {
			known = true
			told = append(told, line.Facts...)
		}
	}
	var facts budget.Facts
	switch s := state.(type) {
	case Done:
		asked, ok := budget.ParseAsking(lines, task).(budget.Asked)
		if !ok || asked.Tree != s.Change.To {
			facts = append(facts, budget.ReviewAsked{Tree: s.Change.To, At: now})
		}
	case Failing:
		for _, failure := range s.Failures {
			if failed := budget.RunFailed(failure); !slices.ContainsFunc(told, func(fact budget.Fact) bool { return fact == budget.Fact(failed) }) {
				facts = append(facts, failed)
			}
		}
	case Merged:
		recorded := slices.ContainsFunc(told, func(fact budget.Fact) bool {
			_, ok := fact.(budget.TaskMerged)
			return ok
		})
		if known && !recorded {
			facts = append(facts, s.Times)
		}
	case Idle, Blocked, ReviewingWorkflow, Editing, Repairing, Handed, Ready, Waiting:
	}
	return facts
}
