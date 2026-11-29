//go:build small

package review

import (
	"crypto/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/toms74209200/shampoo/internal/policy"
)

func TestParse(t *testing.T) {
	text := rand.Text()
	marked := []policy.Policy{{ID: "functions", Review: true}, {ID: "tests", Review: true}, {ID: "layout"}}
	tests := []struct {
		name        string
		policies    []policy.Policy
		data        string
		want        []Finding
		wantErr     bool
		wantMessage []string
	}{
		{name: "when Parse with a must finding on a policy for review then returns it with its id", policies: marked, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "inline it"}]}`, want: []Finding{{ID: 1, Severity: "must", Policy: "functions", At: []Location{{File: "main.go", Line: 3}}, Evidence: text, Fix: "inline it"}}},
		{name: "when Parse with a finding of each other severity then returns them with ids in order", policies: marked, data: `{"findings": [{"severity": "task", "title": "` + text + `", "cases": ["an empty list"]}, {"severity": "imo", "alternative": "` + text + `", "tradeoff": "longer"}, {"severity": "nit", "fix": "` + text + `"}]}`, want: []Finding{{ID: 1, Severity: "task", Title: text, Cases: []string{"an empty list"}}, {ID: 2, Severity: "imo", Alternative: text, Tradeoff: "longer"}, {ID: 3, Severity: "nit", Fix: text}}},
		{name: "when Parse with no finding then returns an empty review", policies: marked, data: `{"findings": []}`, want: []Finding{}},
		{name: "when Parse with a must finding on a policy not for review then returns an error naming it and the policies for review", policies: marked, data: `{"findings": [{"severity": "must", "policy": "layout", "at": [{"commit": "abc"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`policy "layout" is not marked for review; the policies marked for review are functions, tests`}},
		{name: "when Parse with a must finding on an unknown policy then returns an error naming it", policies: marked, data: `{"findings": [{"severity": "must", "policy": "comments", "at": [{"commit": "abc"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`policy "comments" does not exist`}},
		{name: "when Parse with a must finding and no policy for review then returns an error saying so", policies: []policy.Policy{{ID: "layout"}}, data: `{"findings": [{"severity": "must", "policy": "layout", "at": [{"commit": "abc"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`no policy is marked for review`}},
		{name: "when Parse with a finding without a field of its severity then returns an error naming the field", policies: marked, data: `{"findings": [{"severity": "imo", "alternative": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity imo has no tradeoff`}},
		{name: "when Parse with a field of its severity left empty then returns an error naming the field", policies: marked, data: `{"findings": [{"severity": "task", "title": "` + text + `", "cases": []}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity task has no cases`}},
		{name: "when Parse with a field not of its severity then returns an error naming the field", policies: marked, data: `{"findings": [{"severity": "nit", "fix": "` + text + `", "comment": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity nit has comment, which is not one of its fields fix`}},
		{name: "when Parse with an unknown severity then returns an error naming it and the severities", policies: marked, data: `{"findings": [{"severity": "should", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 has severity "should", which is not one of must, task, imo, nit`}},
		{name: "when Parse with a finding without a severity then returns an error naming the severities", policies: marked, data: `{"findings": [{"fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 has no severity`}},
		{name: "when Parse with a field of the wrong type then returns an error naming the finding", policies: marked, data: `{"findings": [{"severity": "task", "title": "` + text + `", "cases": "an empty list"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity task`}},
		{name: "when Parse with several violations then returns an error naming each", policies: marked, data: `{"findings": [{"severity": "nit"}, {"severity": "imo", "alternative": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity nit has no fix`, `finding 2 of severity imo has no tradeoff`}},
		{name: "when Parse with no findings field then returns an error", policies: marked, data: `{}`, wantErr: true, wantMessage: []string{`no findings`}},
		{name: "when Parse with invalid JSON then returns an error", policies: marked, data: `{`, wantErr: true, wantMessage: []string{`invalid review`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data), tt.policies)

			if tt.wantErr && err == nil {
				t.Errorf("got %#v, want an error with %q", got, tt.wantMessage)
			}
			for _, message := range tt.wantMessage {
				if err != nil && !strings.Contains(err.Error(), message) {
					t.Errorf("got %v, want an error with %q", err, message)
				}
			}
			if !tt.wantErr && (err != nil || !reflect.DeepEqual(got, tt.want)) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseResolution(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		want    Resolution
		wantErr bool
	}{
		{name: "when ParseResolution with accepted then returns accepted", s: "accepted", want: Resolution("accepted")},
		{name: "when ParseResolution with declined then returns declined", s: "declined", want: Resolution("declined")},
		{name: "when ParseResolution with another word then returns an error", s: "ignored", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseResolution(tt.s)

			if tt.wantErr != (err != nil) || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
