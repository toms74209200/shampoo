package budget

import (
	"time"

	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

type Reviews struct {
	Attempts int
	Max      int
}

func Diverged(lines []Line, task string, limit Reviews) bool {
	var counts []int
	runs := map[string]int{}
	for _, line := range lines {
		if line.Task != task || line.Transition != "review" {
			continue
		}
		at, seen := runs[line.Run]
		if !seen {
			at = len(counts)
			runs[line.Run] = at
			counts = append(counts, 0)
		}
		if line.Outcome == rule.Finding {
			counts[at]++
		}
	}
	charges := 0
	for i := 1; i < len(counts); i++ {
		if counts[i] >= counts[i-1] {
			charges++
		}
	}
	last := len(counts) - 1
	return last >= 0 && counts[last] > 0 && (len(counts) > limit.Max || last > 0 && counts[last] >= counts[last-1] && charges > limit.Attempts)
}

func Reviewed(ledger []byte, run, task string, findings review.Findings, limit Reviews, now time.Time) []Line {
	var asked Moment = Unknown{}
	switch asking := ParseAsking(ParseLedger(ledger), task).(type) {
	case Asked:
		asked = At{Time: asking.At}
	case Unasked:
	}
	recorded := ReviewRecorded{Took: Elapsed(asked, At{Time: now})}
	for _, finding := range findings {
		switch finding := finding.(type) {
		case review.Must:
			recorded.Found = append(recorded.Found, Found{ID: finding.ID, Severity: "must", Policy: finding.Policy, Repeats: finding.Repeats})
		case review.Task:
			recorded.Found = append(recorded.Found, Found{ID: finding.ID, Severity: "task"})
		case review.Imo:
			recorded.Found = append(recorded.Found, Found{ID: finding.ID, Severity: "imo"})
		case review.Nit:
			recorded.Found = append(recorded.Found, Found{ID: finding.ID, Severity: "nit"})
		}
	}
	lines := []Line{{Run: run, Task: task, Transition: "review", Outcome: rule.Pass, Facts: Facts{recorded}}}
	for _, finding := range findings {
		switch finding := finding.(type) {
		case review.Must:
			lines = append(lines, Line{Run: run, Task: task, Transition: "review", Policy: finding.Policy, Outcome: rule.Finding})
		case review.Task, review.Imo, review.Nit:
		}
	}
	if Diverged(append(ParseLedger(ledger), lines...), task, limit) {
		lines = append(lines, Line{Run: run, Task: task, Transition: "review", Outcome: rule.Exceeded})
	}
	return lines
}

//sumtype:decl
type Convergence interface{ convergence() }

type Converging struct{}

type Diverging struct{}

type Exhausted struct{}

func (Converging) convergence() {}
func (Diverging) convergence()  {}
func (Exhausted) convergence()  {}

func Converge(lines []Line, task string, limit Reviews, repairAttempts int) Convergence {
	if !Diverged(lines, task, limit) {
		return Converging{}
	}
	if Repairs(lines, task) > repairAttempts {
		return Exhausted{}
	}
	return Diverging{}
}
