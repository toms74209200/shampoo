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
	Task      string `json:"task,omitempty"`
	Questions int    `json:"questions,omitempty"`
	Repairs   int    `json:"repairs,omitempty"`
	Review    string `json:"review,omitempty"`
	Issue     string `json:"issue,omitempty"`
	Check     string `json:"check,omitempty"`
	Costly    bool   `json:"costly,omitempty"`
	Output    string `json:"output,omitempty"`
}

//sumtype:decl
type Stat interface{ stat() }

type MergedTask struct {
	Task       string
	Questions  int
	Repairs    int
	Violations map[string]int
	Findings   map[string]int
	Spent      Spent
	Record     string
}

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

type WorkflowReviewed struct{}

type HumanReviewed struct{ Issue string }

func (MergedTask) stat()       {}
func (WorkflowReviewed) stat() {}
func (HumanReviewed) stat()    {}
func (CostJudged) stat()       {}

func ParseStats(data []byte) []Stat {
	var stats []Stat
	for _, raw := range bytes.Split(data, []byte("\n")) {
		var line struct {
			StatLine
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
		parsed := map[string]Stat{
			"":         MergedTask{Task: line.Task, Questions: line.Questions, Repairs: line.Repairs, Violations: line.Violations, Findings: line.Findings, Spent: spent, Record: string(raw)},
			"workflow": WorkflowReviewed{},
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
	Asked    []string
	Repaired []string
	Costly   []Costly
}

type CostlyTask struct {
	Task   MergedTask
	Check  string
	Output string
}

type Escalate struct {
	Failed   int
	Limits   settings.WorkflowReview
	Merged   int
	Asked    []MergedTask
	Repaired []MergedTask
	Costly   []CostlyTask
}

func (Steady) due()   {}
func (Review) due()   {}
func (Escalate) due() {}

func Reviewing(stats []Stat, limits settings.WorkflowReview) Due {
	merged := 0
	var reviews []int
	var humans []bool
	var since []MergedTask
	var judged []Costly
	for _, stat := range stats {
		switch stat := stat.(type) {
		case WorkflowReviewed:
			reviews = append(reviews, merged)
			humans = append(humans, false)
			since, judged = nil, nil
		case HumanReviewed:
			reviews = append(reviews, merged)
			humans = append(humans, true)
			since, judged = nil, nil
		case MergedTask:
			merged++
			since = append(since, stat)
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
	if len(asked) <= limits.MaxQuestions && len(repaired) <= limits.MaxRepairs && len(costly) == 0 {
		return Steady{}
	}
	failed, after := 0, merged
	for i, at := range slices.Backward(reviews) {
		if humans[i] || after-at > limits.Tasks {
			break
		}
		failed++
		after = at
	}
	if failed > limits.MaxFailedAttempts {
		return Escalate{Failed: failed, Limits: limits, Merged: len(recent), Asked: asked, Repaired: repaired, Costly: costly}
	}
	var review Review
	for _, task := range asked {
		review.Asked = append(review.Asked, task.Task)
	}
	for _, task := range repaired {
		review.Repaired = append(review.Repaired, task.Task)
	}
	for _, found := range costly {
		review.Costly = append(review.Costly, Costly{Task: found.Task.Task, Check: found.Check, Output: found.Output})
	}
	return review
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
		case WorkflowReviewed, HumanReviewed:
			costings = nil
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
