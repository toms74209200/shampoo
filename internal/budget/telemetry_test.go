//go:build small

package budget

import (
	"crypto/rand"
	"encoding/json"
	"testing"
	"time"

	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

func TestParseTelemetry(t *testing.T) {
	task, other := rand.Text(), rand.Text()
	url := rand.Text()
	counts := []int{0, 2, 5}
	tests := []struct {
		name  string
		lines []Line
		want  string
	}{
		{name: "when ParseTelemetry with nothing observed then returns nothing", lines: []Line{{Task: task, Transition: "edit", Rule: "lint", Outcome: rule.Outcome("task-failure")}}, want: `{}`},
		{name: "when ParseTelemetry with what another task did then returns nothing", lines: []Line{{Task: other, Transition: "review", Rule: "lint", Outcome: rule.Outcome("workflow-failure"), Exceptions: &counts[1], Facts: Facts{RunFailed{Workflow: "go", URL: url}}}}, want: `{}`},
		{name: "when ParseTelemetry with a merge then returns its known times", lines: []Line{{Task: task, Facts: Facts{TaskMerged{Lead: Known{Time: 3 * time.Minute}, PR: Known{Time: 2 * time.Minute}, CI: Unknown{}}}}}, want: `{"lead-time":3,"pr-time":2}`},
		{name: "when ParseTelemetry with a merge after CI then returns the time of CI", lines: []Line{{Task: task, Facts: Facts{TaskMerged{Lead: Unknown{}, PR: Unknown{}, CI: Known{Time: time.Minute}}}}}, want: `{"ci-time":1}`},
		{name: "when ParseTelemetry with reviews of known times then returns their sum", lines: []Line{{Run: "c", Task: task, Transition: "task", Rule: "lint", Outcome: rule.Outcome("pass")}, {Run: "a", Task: task, Transition: "review", Facts: Facts{ReviewRecorded{Took: Known{Time: 40 * time.Second}}}}, {Run: "b", Task: task, Transition: "review", Facts: Facts{ReviewRecorded{Took: Known{Time: 80 * time.Second}}}}, {Run: "b", Task: task, Transition: "review", Outcome: rule.Outcome("finding")}}, want: `{"review-time":2}`},
		{name: "when ParseTelemetry with a review of an unknown time then returns no time of the reviews", lines: []Line{{Run: "a", Task: task, Transition: "review", Facts: Facts{ReviewRecorded{Took: Known{Time: time.Minute}}}}, {Run: "b", Task: task, Transition: "review", Facts: Facts{ReviewRecorded{Took: Unknown{}}}}}, want: `{}`},
		{name: "when ParseTelemetry with a review recorded before its time was then returns no time of the reviews", lines: []Line{{Run: "a", Task: task, Transition: "review"}, {Run: "b", Task: task, Transition: "review", Facts: Facts{ReviewRecorded{Took: Known{Time: time.Minute}}}}}, want: `{}`},
		{name: "when ParseTelemetry with failed runs then returns their count by workflow", lines: []Line{{Task: task, Facts: Facts{RunFailed{Workflow: "go", URL: url}, RunFailed{Workflow: "docs", URL: url}}}, {Task: task, Facts: Facts{RunFailed{Workflow: "go", URL: other}}}}, want: `{"failed-ci":{"docs":1,"go":2}}`},
		{name: "when ParseTelemetry with workflow failures then returns their count by rule", lines: []Line{{Task: task, Rule: "lint", Outcome: rule.Outcome("workflow-failure")}, {Task: task, Rule: "lint", Outcome: rule.Outcome("workflow-failure")}, {Task: task, Rule: "lint", Outcome: rule.Outcome("pass")}, {Task: task, Outcome: rule.Outcome("workflow-failure")}}, want: `{"workflow-failures":{"lint":2}}`},
		{name: "when ParseTelemetry with exceptions counted then returns the latest count by rule", lines: []Line{{Task: task, Rule: "lint", Exceptions: &counts[2]}, {Task: task, Rule: "lint", Exceptions: &counts[1]}, {Task: task, Rule: "lint"}, {Task: task, Rule: "mocks", Exceptions: &counts[0]}}, want: `{"exceptions":{"lint":2,"mocks":0}}`},
		{name: "when ParseTelemetry with findings then returns their count by severity over the reviews", lines: []Line{{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "must", Policy: "tests"}, {ID: 2, Severity: "nit"}}}}}, {Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "must", Policy: "tests", Repeats: 1}}}}}}, want: `{"severities":{"must":2,"nit":1}}`},
		{name: "when ParseTelemetry with findings settled then returns the last resolution of each by severity", lines: []Line{
			{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "nit"}, {ID: 2, Severity: "nit"}, {ID: 3, Severity: "imo"}}}}},
			{Task: task, Facts: Facts{FindingResolved{ID: 1, Resolution: review.Resolution("declined")}, FindingResolved{ID: 1, Resolution: review.Resolution("accepted")}, FindingResolved{ID: 2, Resolution: review.Resolution("declined")}, FindingResolved{ID: 3, Resolution: review.Resolution("accepted")}}},
		}, want: `{"severities":{"imo":1,"nit":2},"resolutions":{"imo":{"accepted":1},"nit":{"accepted":1,"declined":1}}}`},
		{name: "when ParseTelemetry with the same id settled in two reviews then returns both", lines: []Line{
			{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "nit"}}}, FindingResolved{ID: 1, Resolution: review.Resolution("accepted")}}},
			{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "nit"}}}, FindingResolved{ID: 1, Resolution: review.Resolution("accepted")}}},
		}, want: `{"severities":{"nit":2},"resolutions":{"nit":{"accepted":2}}}`},
		{name: "when ParseTelemetry with a finding of no recorded review settled or disputed then returns nothing", lines: []Line{{Task: task, Facts: Facts{FindingResolved{ID: 1, Resolution: review.Resolution("accepted")}, FindingDisputed{ID: 2}}}}, want: `{}`},
		{name: "when ParseTelemetry with disputes then returns them and those kept by policy", lines: []Line{
			{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "must", Policy: "tests"}, {ID: 2, Severity: "must", Policy: "layout"}, {ID: 3, Severity: "must", Policy: "tests"}}}, FindingDisputed{ID: 1}, FindingDisputed{ID: 2}}},
			{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "must", Policy: "tests", Repeats: 1}, {ID: 2, Severity: "must", Policy: "tests", Repeats: 3}}}}},
			{Task: task, Facts: Facts{ReviewRecorded{Took: Unknown{}, Found: []Found{{ID: 1, Severity: "must", Policy: "tests", Repeats: 1}}}}},
		}, want: `{"severities":{"must":6},"disputes":{"layout":1,"tests":1},"kept":{"tests":1}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(ParseTelemetry(tt.lines, task))

			if err != nil || string(got) != tt.want {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}
