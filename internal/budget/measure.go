package budget

import (
	"encoding/json"

	"github.com/toms74209200/shampoo/internal/usage"
)

func ParseMeasures(record []byte) map[string]float64 {
	measures := map[string]float64{}
	var recorded map[string]json.RawMessage
	if err := json.Unmarshal(record, &recorded); err != nil {
		return measures
	}
	for _, key := range []string{"lead-time", "pr-time", "ci-time", "review-time", "failed-ci", "workflow-failures", "exceptions", "severities", "resolutions", "disputes", "kept"} {
		if _, told := recorded[key]; told {
			measures["failed-ci"], measures["workflow-failures"], measures["disputes"] = 0, 0, 0
		}
	}
	for _, number := range []string{"questions", "repairs", "lead-time", "pr-time", "ci-time", "review-time"} {
		var value *float64
		if err := json.Unmarshal(recorded[number], &value); err == nil && value != nil {
			measures[number] = *value
		}
	}
	for _, counts := range []string{"attempts", "violations", "findings", "millis", "failed-ci", "workflow-failures", "disputes"} {
		var values map[string]float64
		if err := json.Unmarshal(recorded[counts], &values); err == nil && values != nil {
			total := 0.0
			for _, value := range values {
				total += value
			}
			measures[counts] = total
		}
	}
	var used struct {
		Tokens  *usage.Tokens `json:"tokens"`
		Changed int           `json:"changed"`
	}
	if err := json.Unmarshal(record, &used); err == nil && used.Tokens != nil {
		measures["input-tokens"] = float64(used.Tokens.Input)
		measures["cache-creation-tokens"] = float64(used.Tokens.CacheCreation)
		measures["cache-read-tokens"] = float64(used.Tokens.CacheRead)
		measures["output-tokens"] = float64(used.Tokens.Output)
		measures["changed"] = float64(used.Changed)
	}
	return measures
}
