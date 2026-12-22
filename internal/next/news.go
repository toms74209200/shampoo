package next

import (
	"slices"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
)

//sumtype:decl
type News interface{ news() }

type Nothing struct{}

type Noted struct{ Facts budget.Facts }

func (Nothing) news() {}
func (Noted) news()   {}

func ParseNews(lines []budget.Line, task string, state State, now time.Time) News {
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
	if len(facts) == 0 {
		return Nothing{}
	}
	return Noted{Facts: facts}
}
