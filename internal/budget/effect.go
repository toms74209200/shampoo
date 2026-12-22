package budget

import (
	"math"
)

const (
	enough   = 10
	rounding = 1e-9
)

type Verdict string

const (
	Improved       Verdict = "improved"
	Unchanged      Verdict = "unchanged"
	Worse          Verdict = "worse"
	RaisedAgain    Verdict = "raised again"
	NotRaisedAgain Verdict = "not raised again"
)

type Comparison struct {
	Measure string  `json:"measure"`
	Before  float64 `json:"before"`
	After   float64 `json:"after"`
	Verdict Verdict `json:"verdict"`
}

func Effect(before, after []MergedTask) []Comparison {
	var effect []Comparison
	for _, measure := range []string{"questions", "repairs", "attempts", "violations", "findings", "millis", "input-tokens", "cache-creation-tokens", "cache-read-tokens", "output-tokens", "changed", "lead-time", "pr-time", "ci-time", "review-time", "failed-ci", "workflow-failures", "disputes"} {
		var logs [2][]float64
		for side, tasks := range [][]MergedTask{before, after[:min(len(after), enough)]} {
			for _, task := range tasks {
				if value, recorded := task.Measures[measure]; recorded {
					logs[side] = append(logs[side], math.Log1p(value))
				}
			}
		}
		if min(len(logs[0]), len(logs[1])) < enough {
			continue
		}
		var means, errors [2]float64
		for side, values := range logs {
			count := float64(len(values))
			for _, value := range values {
				means[side] += value / count
			}
			for _, value := range values {
				errors[side] += (value - means[side]) * (value - means[side]) / (count - 1) / count
			}
		}
		difference, margin := means[1]-means[0], 3*math.Sqrt(errors[0]+errors[1])+rounding
		verdict := Unchanged
		switch {
		case difference > margin:
			verdict = Worse
		case difference < -margin:
			verdict = Improved
		}
		effect = append(effect, Comparison{Measure: measure, Before: math.Round(math.Expm1(means[0])*100) / 100, After: math.Round(math.Expm1(means[1])*100) / 100, Verdict: verdict})
	}
	return effect
}
