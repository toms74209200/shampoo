package budget

import (
	"time"

	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

type Telemetry struct {
	LeadTime    Took                                 `json:"lead-time,omitzero"`
	PRTime      Took                                 `json:"pr-time,omitzero"`
	CITime      Took                                 `json:"ci-time,omitzero"`
	ReviewTime  Took                                 `json:"review-time,omitzero"`
	FailedCI    map[string]int                       `json:"failed-ci,omitempty"`
	Misjudged   map[string]int                       `json:"workflow-failures,omitempty"`
	Exceptions  map[string]int                       `json:"exceptions,omitempty"`
	Severities  map[string]int                       `json:"severities,omitempty"`
	Resolutions map[string]map[review.Resolution]int `json:"resolutions,omitempty"`
	Disputes    map[string]int                       `json:"disputes,omitempty"`
	Kept        map[string]int                       `json:"kept,omitempty"`
}

func ParseTelemetry(lines []Line, task string) Telemetry {
	told := Telemetry{LeadTime: Unknown{}, PRTime: Unknown{}, CITime: Unknown{}, ReviewTime: Unknown{}, FailedCI: map[string]int{}, Misjudged: map[string]int{}, Exceptions: map[string]int{}, Severities: map[string]int{}, Resolutions: map[string]map[review.Resolution]int{}, Disputes: map[string]int{}, Kept: map[string]int{}}
	reviews, timed := map[string]bool{}, map[string]bool{}
	var reviewing time.Duration
	found := map[int]Found{}
	disputed := map[int]bool{}
	type settled struct {
		severity   string
		resolution review.Resolution
	}
	resolved := map[[2]int]settled{}
	round := 0
	for _, line := range lines {
		if line.Task != task {
			continue
		}
		if line.Transition == "review" {
			reviews[line.Run] = true
		}
		if line.Rule != "" && line.Outcome == rule.WorkflowFailure {
			told.Misjudged[line.Rule]++
		}
		if line.Exceptions != nil {
			told.Exceptions[line.Rule] = *line.Exceptions
		}
		for _, fact := range line.Facts {
			switch fact := fact.(type) {
			case ReviewAsked:
			case ReviewRecorded:
				if took, ok := fact.Took.(Known); ok {
					timed[line.Run] = true
					reviewing += took.Time
				}
				round++
				latest := map[int]Found{}
				for _, finding := range fact.Found {
					latest[finding.ID] = finding
					told.Severities[finding.Severity]++
					if disputed[finding.Repeats] {
						told.Kept[finding.Policy]++
					}
				}
				found, disputed = latest, map[int]bool{}
			case FindingResolved:
				if finding, ok := found[fact.ID]; ok {
					resolved[[2]int{round, fact.ID}] = settled{severity: finding.Severity, resolution: fact.Resolution}
				}
			case FindingDisputed:
				disputed[fact.ID] = true
				if finding, ok := found[fact.ID]; ok {
					told.Disputes[finding.Policy]++
				}
			case RunFailed:
				told.FailedCI[fact.Workflow]++
			case TaskMerged:
				told.LeadTime, told.PRTime, told.CITime = fact.Lead, fact.PR, fact.CI
			}
		}
	}
	for _, finding := range resolved {
		if told.Resolutions[finding.severity] == nil {
			told.Resolutions[finding.severity] = map[review.Resolution]int{}
		}
		told.Resolutions[finding.severity][finding.resolution]++
	}
	if len(reviews) > 0 && len(timed) == len(reviews) {
		told.ReviewTime = Known{Time: reviewing}
	}
	return told
}
