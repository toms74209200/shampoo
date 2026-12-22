package budget

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/toms74209200/shampoo/internal/settings"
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
	Task      string
	Questions int
	Repairs   int
	Record    string
}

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
		var line StatLine
		if err := json.Unmarshal(raw, &line); err != nil {
			continue
		}
		verdict := map[bool]CostVerdict{true: Costly{Task: line.Task, Check: line.Check, Output: line.Output}, false: Affordable{}}[line.Costly]
		parsed := map[string]Stat{
			"":         MergedTask{Task: line.Task, Questions: line.Questions, Repairs: line.Repairs, Record: string(raw)},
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

type Escalate struct {
	Asked    []string
	Repaired []string
	Costly   []Costly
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
				judged = append(judged, verdict)
			case Affordable:
			}
		}
	}
	var asked, repaired []string
	var costly []Costly
	recent := since[max(0, len(since)-limits.Tasks):]
	for _, stat := range recent {
		if stat.Questions > 0 {
			asked = append(asked, stat.Task)
		}
		if stat.Repairs > 0 {
			repaired = append(repaired, stat.Task)
		}
	}
	for _, verdict := range judged {
		if slices.ContainsFunc(recent, func(stat MergedTask) bool { return stat.Task == verdict.Task }) && !slices.Contains(costly, verdict) {
			costly = append(costly, verdict)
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
		return Escalate{Asked: asked, Repaired: repaired, Costly: costly}
	}
	return Review{Asked: asked, Repaired: repaired, Costly: costly}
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

type Opening struct {
	Pending []byte
	Lines   []Line
}

func Open(pending []byte, lines []Line, branch, defaultBranch string) Opening {
	known := slices.ContainsFunc(lines, func(line Line) bool { return line.Task == branch })
	if len(pending) == 0 || slices.Contains([]string{defaultBranch, "HEAD"}, branch) || known {
		return Opening{Pending: pending}
	}
	return Opening{Lines: []Line{{Task: branch, Transition: "open", Kind: string(pending)}}}
}
