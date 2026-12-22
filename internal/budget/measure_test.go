//go:build small

package budget

import (
	"reflect"
	"testing"
)

func TestParseMeasures(t *testing.T) {
	tests := []struct {
		name   string
		record string
		want   map[string]float64
	}{
		{name: "when ParseMeasures with everything recorded then returns each number and the total of each count", record: `{"questions":1,"repairs":2,"attempts":{"edit":3,"task":4},"violations":{"a":5,"b":6},"findings":{"a":7,"b":8},"millis":{"a":9,"b":10},"lead-time":11,"pr-time":12,"ci-time":13,"review-time":14,"failed-ci":{"a":15,"b":16},"workflow-failures":{"a":17,"b":18},"disputes":{"a":19,"b":20},"tokens":{"input":21,"cache-creation":22,"cache-read":23,"output":24},"changed":25}`, want: map[string]float64{"questions": 1, "repairs": 2, "attempts": 7, "violations": 11, "findings": 15, "millis": 19, "lead-time": 11, "pr-time": 12, "ci-time": 13, "review-time": 14, "failed-ci": 31, "workflow-failures": 35, "disputes": 39, "input-tokens": 21, "cache-creation-tokens": 22, "cache-read-tokens": 23, "output-tokens": 24, "changed": 25}},
		{name: "when ParseMeasures with nothing recorded then returns none", record: `{"task":"a"}`, want: map[string]float64{}},
		{name: "when ParseMeasures with zeros recorded then returns them", record: `{"questions":0,"repairs":0,"attempts":{},"violations":{},"findings":{},"millis":{}}`, want: map[string]float64{"questions": 0, "repairs": 0, "attempts": 0, "violations": 0, "findings": 0, "millis": 0}},
		{name: "when ParseMeasures with null for a number and a count then returns neither", record: `{"questions":null,"attempts":null}`, want: map[string]float64{}},
		{name: "when ParseMeasures with tokens and no changed line then returns no line changed", record: `{"tokens":{}}`, want: map[string]float64{"input-tokens": 0, "cache-creation-tokens": 0, "cache-read-tokens": 0, "output-tokens": 0, "changed": 0}},
		{name: "when ParseMeasures with changed lines and no tokens then returns none", record: `{"changed":3}`, want: map[string]float64{}},
		{name: "when ParseMeasures with values of other types then returns none of them", record: `{"repairs":"a","attempts":{"edit":1,"task":"a"},"tokens":{"input":1,"output":"a"},"questions":2}`, want: map[string]float64{"questions": 2}},
		{name: "when ParseMeasures with a broken record then returns none", record: `{"questions":1`, want: map[string]float64{}},
		{name: "when ParseMeasures with a lead time then returns no failure and no dispute", record: `{"lead-time":0}`, want: map[string]float64{"lead-time": 0, "failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with a time of the pull request then returns no failure and no dispute", record: `{"pr-time":1}`, want: map[string]float64{"pr-time": 1, "failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with a time of CI then returns no failure and no dispute", record: `{"ci-time":1}`, want: map[string]float64{"ci-time": 1, "failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with a time of reviews then returns no failure and no dispute", record: `{"review-time":1}`, want: map[string]float64{"review-time": 1, "failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with failed runs then returns no other failure and no dispute", record: `{"failed-ci":{"a":1}}`, want: map[string]float64{"failed-ci": 1, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with workflow failures then returns no failed run and no dispute", record: `{"workflow-failures":{"a":1}}`, want: map[string]float64{"failed-ci": 0, "workflow-failures": 1, "disputes": 0}},
		{name: "when ParseMeasures with disputes then returns no failure", record: `{"disputes":{"a":1}}`, want: map[string]float64{"failed-ci": 0, "workflow-failures": 0, "disputes": 1}},
		{name: "when ParseMeasures with exceptions then returns no failure and no dispute", record: `{"exceptions":{"a":1}}`, want: map[string]float64{"failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with severities then returns no failure and no dispute", record: `{"severities":{"nit":1}}`, want: map[string]float64{"failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with resolutions then returns no failure and no dispute", record: `{"resolutions":{"nit":{"accepted":1}}}`, want: map[string]float64{"failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
		{name: "when ParseMeasures with findings kept then returns no failure and no dispute", record: `{"kept":{"a":1}}`, want: map[string]float64{"failed-ci": 0, "workflow-failures": 0, "disputes": 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseMeasures([]byte(tt.record))

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
