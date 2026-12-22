package budget

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/toms74209200/shampoo/internal/settings"
	"github.com/toms74209200/shampoo/internal/usage"
)

var ErrCostCheck = errors.New("the cost check misbehaved")

type StatLine struct {
	Task      string       `json:"task,omitempty"`
	Questions int          `json:"questions,omitempty"`
	Repairs   int          `json:"repairs,omitempty"`
	Review    string       `json:"review,omitempty"`
	Raised    []Raise      `json:"raised,omitempty"`
	Of        int          `json:"of,omitempty"`
	Failed    bool         `json:"failed,omitempty"`
	Outcomes  []Outcome    `json:"outcomes,omitempty"`
	Effect    []Comparison `json:"effect,omitempty"`
	Issue     string       `json:"issue,omitempty"`
	Check     string       `json:"check,omitempty"`
	Costly    bool         `json:"costly,omitempty"`
	Output    string       `json:"output,omitempty"`
}

//sumtype:decl
type Stat interface{ stat() }

type MergedTask struct {
	Task          string
	Comparability Comparability
	Questions     int
	Repairs       int
	Violations    map[string]int
	Findings      map[string]int
	Spent         Spent
	Measures      map[string]float64
	Record        string
}

//sumtype:decl
type Comparability interface{ comparability() }

type Comparable struct{}

type Incomparable struct{}

func (Comparable) comparability()   {}
func (Incomparable) comparability() {}

//sumtype:decl
type Spent interface{ spent() }

type Unmeasured struct{}

type Measured struct {
	Tokens  usage.Tokens
	Changed int
}

func (Unmeasured) spent() {}
func (Measured) spent()   {}

type CostJudged struct {
	Task    string
	Verdict CostVerdict
}

//sumtype:decl
type CostVerdict interface{ costVerdict() }

type Costly struct {
	Task   string `json:"task"`
	Check  string `json:"check"`
	Output string `json:"output"`
}

type Affordable struct{}

func (Costly) costVerdict()     {}
func (Affordable) costVerdict() {}

type WorkflowReviewed struct{ Raised []Raise }

type WorkflowReviewedUnexplained struct{}

type ReviewJudged struct {
	Of         int
	Conclusion Conclusion
}

type HumanReviewed struct{ Issue string }

func (MergedTask) stat()                  {}
func (WorkflowReviewed) stat()            {}
func (WorkflowReviewedUnexplained) stat() {}
func (ReviewJudged) stat()                {}
func (HumanReviewed) stat()               {}
func (CostJudged) stat()                  {}

func ParseStats(data []byte) []Stat {
	var stats []Stat
	for _, raw := range bytes.Split(data, []byte("\n")) {
		var line struct {
			StatLine
			Kind       string         `json:"kind"`
			Violations map[string]int `json:"violations"`
			Findings   map[string]int `json:"findings"`
			Tokens     *usage.Tokens  `json:"tokens"`
			Changed    int            `json:"changed"`
		}
		if err := json.Unmarshal(raw, &line); err != nil {
			continue
		}
		verdict := map[bool]CostVerdict{true: Costly{Task: line.Task, Check: line.Check, Output: line.Output}, false: Affordable{}}[line.Costly]
		var spent Spent = Unmeasured{}
		if line.Tokens != nil {
			spent = Measured{Tokens: *line.Tokens, Changed: line.Changed}
		}
		reviewed := map[bool]Stat{true: WorkflowReviewed{Raised: line.Raised}, false: WorkflowReviewedUnexplained{}}[len(line.Raised) > 0]
		conclusion := map[bool]Conclusion{true: Failed{Line: line.StatLine}, false: Held{Line: line.StatLine}}[line.Failed]
		comparability := map[bool]Comparability{true: Incomparable{}, false: Comparable{}}[line.Kind == "workflow"]
		parsed := map[string]Stat{
			"":         MergedTask{Task: line.Task, Comparability: comparability, Questions: line.Questions, Repairs: line.Repairs, Violations: line.Violations, Findings: line.Findings, Spent: spent, Measures: ParseMeasures(raw), Record: string(raw)},
			"workflow": reviewed,
			"judged":   ReviewJudged{Of: line.Of, Conclusion: conclusion},
			"human":    HumanReviewed{Issue: line.Issue},
			"cost":     CostJudged{Task: line.Task, Verdict: verdict},
		}
		if stat, ok := parsed[line.Review]; ok {
			stats = append(stats, stat)
		}
	}
	return stats
}

//sumtype:decl
type Due interface{ due() }

type Steady struct{}

type Review struct {
	Raised   []Raise
	Asked    []string
	Repaired []string
	Costly   []Costly
}

type CostlyTask struct {
	Task   MergedTask
	Check  string
	Output string
}

type FailedReview struct {
	Raised []Raise
	Line   StatLine
}

type Escalate struct {
	Failed   []FailedReview
	Raised   []Raise
	Limits   settings.WorkflowReview
	Merged   int
	Asked    []MergedTask
	Repaired []MergedTask
	Costly   []CostlyTask
}

func (Steady) due()   {}
func (Review) due()   {}
func (Escalate) due() {}

type Standing struct {
	Due    Due
	Judged []StatLine
	Effect []Comparison
}

func Reviewing(stats []Stat, limits settings.WorkflowReview) Standing {
	number, merged := 0, 0
	var reviews []Raising
	settled := map[int]Conclusion{}
	between := [][]MergedTask{nil}
	var since []MergedTask
	var judged []Costly
	for _, stat := range stats {
		switch stat := stat.(type) {
		case WorkflowReviewed:
			number++
			reviews = append(reviews, Raising{Number: number, At: merged, Between: len(between), Raised: stat.Raised})
			between = append(between, nil)
			since, judged = nil, nil
		case WorkflowReviewedUnexplained:
			number++
			between = append(between, nil)
			since, judged = nil, nil
		case ReviewJudged:
			settled[stat.Of] = stat.Conclusion
		case HumanReviewed:
			between = append(between, nil)
			reviews, since, judged = nil, nil, nil
		case MergedTask:
			since = append(since, stat)
			switch stat.Comparability.(type) {
			case Comparable:
				merged++
				between[len(between)-1] = append(between[len(between)-1], stat)
			case Incomparable:
			}
		case CostJudged:
			switch verdict := stat.Verdict.(type) {
			case Costly:
				if !slices.Contains(judged, verdict) {
					judged = append(judged, verdict)
				}
			case Affordable:
			}
		}
	}
	recent := since[max(0, len(since)-limits.Tasks):]
	var asked, repaired []MergedTask
	var costly []CostlyTask
	for _, stat := range recent {
		if stat.Questions > 0 {
			asked = append(asked, stat)
		}
		if stat.Repairs > 0 {
			repaired = append(repaired, stat)
		}
	}
	for _, verdict := range judged {
		if at := slices.IndexFunc(recent, func(stat MergedTask) bool { return stat.Task == verdict.Task }); at >= 0 {
			costly = append(costly, CostlyTask{Task: recent[at], Check: verdict.Check, Output: verdict.Output})
		}
	}
	review := Review{}
	for _, task := range asked {
		review.Asked = append(review.Asked, task.Task)
	}
	for _, task := range repaired {
		review.Repaired = append(review.Repaired, task.Task)
	}
	var costlyTasks []string
	for _, found := range costly {
		review.Costly = append(review.Costly, Costly{Task: found.Task.Task, Check: found.Check, Output: found.Output})
		costlyTasks = append(costlyTasks, found.Task.Task)
	}
	for _, raise := range []Raise{{For: ForAsked{}, Tasks: review.Asked, Limit: limits.MaxQuestions}, {For: ForRepaired{}, Tasks: review.Repaired, Limit: limits.MaxRepairs}, {For: ForCostly{}, Tasks: costlyTasks}} {
		raise.Count = len(raise.Tasks)
		if raise.Count > raise.Limit {
			review.Raised = append(review.Raised, raise)
		}
	}
	window := max(limits.Tasks, enough)
	var failed []FailedReview
	var lines []StatLine
	effects := [][]Comparison{nil}
	for i, after := range between[1:] {
		before := between[i]
		effects = append(effects, Effect(before[max(0, len(before)-window):], after))
	}
	raisings := append(slices.Clone(reviews), Raising{At: merged, Raised: review.Raised})
	for i, past := range reviews {
		conclusion, recorded := settled[past.Number]
		if !recorded {
			conclusion = Conclude(past, effects[past.Between], raisings[i+1:], window)
			lines = append(lines, conclusion.Lines()...)
		}
		switch conclusion := conclusion.(type) {
		case Failed:
			failed = append(failed, FailedReview{Raised: past.Raised, Line: conclusion.Line})
		case Held:
			failed = nil
		case Pending:
		}
		if raisings[i+1].At-past.At > window {
			failed = nil
		}
	}
	var due Due = review
	switch {
	case len(review.Raised) == 0:
		due = Steady{}
	case len(failed) > limits.MaxFailedAttempts:
		due = Escalate{Failed: failed, Raised: review.Raised, Limits: limits, Merged: len(recent), Asked: asked, Repaired: repaired, Costly: costly}
	}
	return Standing{Due: due, Judged: lines, Effect: effects[len(effects)-1]}
}

type Costing struct {
	Task    string
	Records []byte
}

//sumtype:decl
type Costs interface{ costs() }

type Judged struct{}

type Unjudged struct {
	Check    string
	Costings []Costing
}

func (Judged) costs()   {}
func (Unjudged) costs() {}

func Uncosted(stats []Stat, limits settings.WorkflowReview) Costs {
	var check string
	switch judge := limits.CostJudge.(type) {
	case settings.NoCostCheck:
		return Judged{}
	case settings.CostCheck:
		check = judge.ID
	}
	var records []byte
	var costings []Costing
	for _, stat := range stats {
		switch stat := stat.(type) {
		case MergedTask:
			records = append(append(records, stat.Record...), '\n')
			costings = append(costings, Costing{Task: stat.Task, Records: records[:len(records):len(records)]})
		case CostJudged:
			costings = costings[max(0, len(costings)-limits.Tasks):]
			if at := slices.IndexFunc(costings, func(costing Costing) bool { return costing.Task == stat.Task }); at >= 0 {
				costings = slices.Delete(costings, at, at+1)
			}
		case WorkflowReviewed, WorkflowReviewedUnexplained, HumanReviewed:
			costings = nil
		case ReviewJudged:
		}
	}
	if len(costings) == 0 {
		return Judged{}
	}
	return Unjudged{Check: check, Costings: costings[max(0, len(costings)-limits.Tasks):]}
}

func ParseCost(task, check string, code int, output []byte) (StatLine, error) {
	if code != 0 && code != 1 {
		return StatLine{}, fmt.Errorf("%w: %s exited %d on %s: %s", ErrCostCheck, check, code, task, output)
	}
	return StatLine{Review: "cost", Task: task, Check: check, Costly: code == 1, Output: string(output)}, nil
}
