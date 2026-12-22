package budget

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/toms74209200/shampoo/internal/rule"
	"github.com/toms74209200/shampoo/internal/usage"
)

type Line struct {
	Run        string        `json:"run"`
	Task       string        `json:"task"`
	Transition string        `json:"transition"`
	Rule       string        `json:"rule"`
	Check      string        `json:"check"`
	Policy     string        `json:"policy,omitempty"`
	Outcome    rule.Outcome  `json:"outcome"`
	Millis     int64         `json:"millis"`
	Exceptions *int          `json:"exceptions,omitempty"`
	Skipped    bool          `json:"skipped,omitempty"`
	Tokens     *usage.Tokens `json:"tokens,omitempty"`
	Changed    int           `json:"changed,omitempty"`
	Kind       string        `json:"kind,omitempty"`
	Facts      Facts         `json:"facts,omitempty"`
}

type Summary struct {
	Task       string           `json:"task"`
	Kind       string           `json:"kind,omitempty"`
	Attempts   map[string]int   `json:"attempts"`
	Violations map[string]int   `json:"violations"`
	Findings   map[string]int   `json:"findings"`
	Millis     map[string]int64 `json:"millis"`
	Repairs    int              `json:"repairs"`
	Questions  int              `json:"questions"`
	Tokens     *usage.Tokens    `json:"tokens,omitempty"`
	Changed    int              `json:"changed,omitempty"`
	Telemetry
}

func Used(run, branch, defaultBranch string, tokens usage.Tokens, changed int) []Line {
	if branch == defaultBranch {
		return nil
	}
	return []Line{{Run: run, Task: branch, Transition: "usage", Tokens: &tokens, Changed: changed}}
}

func ParseLedger(data []byte) []Line {
	var lines []Line
	for _, raw := range bytes.Split(data, []byte("\n")) {
		var line Line
		if err := json.Unmarshal(raw, &line); err == nil {
			lines = append(lines, line)
		}
	}
	return lines
}

func Violations(lines []Line, ruleID string, transition rule.Transition, runs int) int {
	violations, seen := 0, 0
	for _, line := range slices.Backward(lines) {
		if seen == runs {
			break
		}
		if line.Rule != ruleID || line.Transition != string(transition) {
			continue
		}
		seen++
		if line.Outcome == rule.TaskFailure || line.Outcome == rule.Budget {
			violations++
		}
	}
	return violations
}

func Failures(lines []Line, ruleID string, runs int) int {
	failures, seen := 0, 0
	for _, line := range slices.Backward(lines) {
		if seen == runs {
			break
		}
		if line.Rule != ruleID {
			continue
		}
		seen++
		if line.Outcome == rule.WorkflowFailure {
			failures++
		}
	}
	return failures
}

func Overruns(lines []Line, check string, limit int64, runs int) int {
	overruns := 0
	seen := map[string]bool{}
	for _, line := range slices.Backward(lines) {
		if len(seen) == runs && !seen[line.Run] {
			break
		}
		if line.Check != check || line.Skipped || seen[line.Run] {
			continue
		}
		seen[line.Run] = true
		if line.Millis > limit {
			overruns++
		}
	}
	return overruns
}

func Repairs(lines []Line, task string) int {
	repairs := 0
	for _, line := range lines {
		if line.Task == task && line.Outcome == rule.Exceeded {
			repairs++
		}
	}
	return repairs
}

type Compaction struct {
	Kept      []Line
	Summaries []Summary
}

func Compact(lines []Line, open []string, window int) Compaction {
	latest, runs := map[string]int{}, map[string]int{}
	keep := make([]bool, len(lines))
	for i, line := range slices.Backward(lines) {
		if line.Tokens != nil || line.Kind != "" || line.Transition == Observed {
			keep[i] = slices.Contains(open, line.Task)
			continue
		}
		key := "rule:" + line.Rule
		if line.Policy != "" {
			key = "policy:" + line.Policy
		}
		keep[i] = latest[key] < window || slices.Contains(open, line.Task)
		latest[key]++
		if !line.Skipped {
			keep[i] = keep[i] || runs[key] < window
			runs[key]++
		}
	}
	var kept []Line
	var summaries []Summary
	index := map[string]int{}
	attempted := map[string]bool{}
	timed := map[[2]string]bool{}
	for i, line := range lines {
		merged := line.Task != "" && !slices.Contains(open, line.Task)
		if keep[i] {
			summarized := line
			if merged {
				summarized.Task = ""
			}
			kept = append(kept, summarized)
		}
		if !merged {
			continue
		}
		at, ok := index[line.Task]
		if !ok {
			at = len(summaries)
			index[line.Task] = at
			summaries = append(summaries, Summary{Task: line.Task, Attempts: map[string]int{}, Violations: map[string]int{}, Findings: map[string]int{}, Millis: map[string]int64{}, Telemetry: ParseTelemetry(lines, line.Task)})
		}
		if line.Kind != "" {
			summaries[at].Kind = line.Kind
			continue
		}
		if line.Transition == Observed {
			continue
		}
		if t := line.Tokens; t != nil {
			total := usage.Tokens{}
			if summaries[at].Tokens != nil {
				total = *summaries[at].Tokens
			}
			total.Input += t.Input
			total.CacheCreation += t.CacheCreation
			total.CacheRead += t.CacheRead
			total.Output += t.Output
			summaries[at].Tokens = &total
			summaries[at].Changed = line.Changed
			continue
		}
		if !attempted[line.Run] {
			attempted[line.Run] = true
			summaries[at].Attempts[line.Transition]++
		}
		if line.Outcome == rule.Exceeded {
			summaries[at].Repairs++
			continue
		}
		if line.Outcome == rule.Question {
			summaries[at].Questions++
			continue
		}
		if line.Outcome == rule.Finding {
			summaries[at].Findings[line.Policy]++
			continue
		}
		if !timed[[2]string{line.Run, line.Check}] {
			timed[[2]string{line.Run, line.Check}] = true
			summaries[at].Millis[line.Check] += line.Millis
		}
		if line.Outcome == rule.TaskFailure || line.Outcome == rule.Budget {
			summaries[at].Violations[line.Rule]++
		}
	}
	return Compaction{Kept: kept, Summaries: summaries}
}
