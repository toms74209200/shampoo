//go:build small

package review

import (
	"crypto/rand"
	"encoding/json"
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
		maxLength   int
		change      Change
		checks      []Check
		severities  []Severity
		previous    Findings
		data        string
		want        Findings
		wantErr     bool
		wantMessage []string
	}{
		{name: "when Parse with a must finding on a policy for review then returns it with its id", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "inline it"}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "main.go", Line: 3}}, Evidence: text, Fix: "inline it"}}},
		{name: "when Parse with a finding of each other severity then returns them with ids in order", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "task", "title": "` + text + `", "cases": ["an empty list"]}, {"severity": "imo", "alternative": "` + text + `", "tradeoff": "longer"}, {"severity": "nit", "fix": "` + text + `"}]}`, want: Findings{Task{ID: 1, Title: text, Cases: []string{"an empty list"}}, Imo{ID: 2, Alternative: text, Tradeoff: "longer"}, Nit{ID: 3, Fix: text}}},
		{name: "when Parse with no finding then returns an empty review", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": []}`, want: Findings{}},
		{name: "when Parse with a must finding on a policy not for review then returns an error naming it and the policies for review", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "layout", "at": [{"commit": "abc1234"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`policy "layout" is not marked for review; the policies marked for review are functions, tests`}},
		{name: "when Parse with a must finding on an unknown policy then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "comments", "at": [{"commit": "abc1234"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`policy "comments" does not exist`}},
		{name: "when Parse with a must finding and no policy for review then returns an error saying so", policies: []policy.Policy{{ID: "layout"}}, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "layout", "at": [{"commit": "abc1234"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`no policy is marked for review`}},
		{name: "when Parse with a finding without a field of its severity then returns an error naming the field", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "imo", "alternative": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity imo has no tradeoff`}},
		{name: "when Parse with a field of its severity left empty then returns an error naming the field", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "task", "title": "` + text + `", "cases": []}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity task has no cases`}},
		{name: "when Parse with a field not of its severity then returns an error naming the field", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "nit", "fix": "` + text + `", "comment": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity nit has comment, which is not one of its fields fix`}},
		{name: "when Parse with an unknown severity then returns an error naming it and the severities", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "should", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 has severity "should", which is not one of must, task, imo, nit`}},
		{name: "when Parse with a finding without a severity then returns an error naming the severities", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 has no severity; the severities are must, task, imo, nit`}},
		{name: "when Parse with a field of the wrong type then returns an error naming the finding", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "task", "title": "` + text + `", "cases": "an empty list"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity task`}},
		{name: "when Parse with several violations then returns an error naming each", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "nit"}, {"severity": "imo", "alternative": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity nit has no fix`, `finding 2 of severity imo has no tradeoff`}},
		{name: "when Parse with a text at the length limit then returns the finding", policies: marked, maxLength: 4, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "task", "title": "abcd", "cases": ["éèêë"]}]}`, want: Findings{Task{ID: 1, Title: "abcd", Cases: []string{"éèêë"}}}},
		{name: "when Parse with a text longer than the length limit then returns an error naming the field", policies: marked, maxLength: 4, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "imo", "alternative": "abcde", "tradeoff": "abcd"}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity imo has alternative of 5 characters, more than 4`}},
		{name: "when Parse with a case longer than the length limit then returns an error naming the cases", policies: marked, maxLength: 4, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "task", "title": "abcd", "cases": ["abcd", "abcde"]}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity task has cases of 5 characters, more than 4`}},
		{name: "when Parse with a policy id longer than the length limit then returns the finding", policies: []policy.Policy{{ID: "product-of-applications", Review: true}}, maxLength: 4, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "product-of-applications", "at": [{"commit": "abc1234"}], "evidence": "abcd", "fix": "abcd"}]}`, want: Findings{Must{ID: 1, Policy: "product-of-applications", At: []Location{Commit{SHA: "abc1234"}}, Evidence: "abcd", Fix: "abcd"}}},
		{name: "when Parse with a must finding at a line the change does not add then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 4}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 is at line 4 of main.go, which the change has not added`}},
		{name: "when Parse with a must finding at a line the change removes then returns it", policies: marked, maxLength: 500, change: Change{Removed: map[string][]int{"README.md": {1}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1, "side": "old"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Removed{File: "README.md", Line: 1}}, Evidence: text, Fix: text}}},
		{name: "when Parse with a must finding at a removed line the change does not remove then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"README.md": {1}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1, "side": "old"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 is at line 1 of README.md, which the change has not removed`}},
		{name: "when Parse with a must finding at a commit outside the change then returns an error naming it", policies: marked, maxLength: 500, change: Change{Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"commit": "def5678"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 is at commit def5678, which is not a commit of the change`}},
		{name: "when Parse with a must finding at locations one of which is outside the change then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"commit": "abc1234"}, {"file": "lib.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 is at line 3 of lib.go`}},
		{name: "when Parse with a location of an unknown side then returns an error naming the side", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3, "side": "olde"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`side "olde" is not new or old`}},
		{name: "when Parse with a location of a file and a commit then returns an error", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3, "commit": "abc1234"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`a file and a line of it, or a commit, not both`}},
		{name: "when Parse with a commit of 7 characters in the change then returns the finding", policies: marked, maxLength: 500, change: Change{Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"commit": "abc1234"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Commit{SHA: "abc1234"}}, Evidence: text, Fix: text}}},
		{name: "when Parse with a commit of 6 characters in the change then returns an error", policies: marked, maxLength: 500, change: Change{Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"commit": "abc123"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`commit "abc123" is shorter than 7 characters`}},
		{name: "when Parse with a commit shorter than 7 characters then returns an error", policies: marked, maxLength: 500, change: Change{Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"commit": "a"}], "evidence": "` + text + `", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`commit "a" is shorter than 7 characters`}},
		{name: "when Parse with a supplied check that finds a violation then returns an error naming it", policies: marked, maxLength: 500, checks: []Check{func(int, []Location) []string { return []string{"a supplied violation"} }}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "nit", "fix": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`a supplied violation`}},
		{name: "when Parse with a supplied check that finds nothing then returns the finding", policies: marked, maxLength: 500, checks: []Check{func(int, []Location) []string { return nil }}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "nit", "fix": "` + text + `"}]}`, want: Findings{Nit{ID: 1, Fix: text}}},
		{name: "when Parse with a finding of a severity not in use then returns an error naming it and those in use", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "imo", "alternative": "` + text + `", "tradeoff": "` + text + `"}]}`, wantErr: true, wantMessage: []string{`finding 1 has severity "imo", which is not one of must, nit`}},
		{name: "when Parse with a must finding repeating a must finding of the previous review then returns it repeating", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 2}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "main.go", Line: 3}}, Evidence: text, Fix: text, Repeats: 2}}},
		{name: "when Parse with a must finding repeating a disputed must finding then returns it kept", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text, Status: Disputed{Reason: Dispute(text)}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 2}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "main.go", Line: 3}}, Evidence: text, Fix: text, Status: Kept{}, Repeats: 2}}},
		{name: "when Parse with a must finding repeating an id absent from the previous review then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 3}]}`, wantErr: true, wantMessage: []string{`finding 1 repeats 3, which is not a must finding of the previous review`}},
		{name: "when Parse with a must finding repeating a finding other than must then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Nit{ID: 2, Fix: text}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 2}]}`, wantErr: true, wantMessage: []string{`finding 1 repeats 2, which is not a must finding of the previous review`}},
		{name: "when Parse with a must finding repeating with no previous review then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 1}]}`, wantErr: true, wantMessage: []string{`finding 1 repeats 1, which is not a must finding of the previous review`}},
		{name: "when Parse with a finding other than must repeating a finding then returns an error naming the field", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text}}, data: `{"findings": [{"severity": "nit", "fix": "` + text + `", "repeats": 2}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity nit has repeats, which is not one of its fields fix`}},
		{name: "when Parse with a must finding repeating a kept must finding then returns it kept", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text, Status: Kept{}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 2}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "main.go", Line: 3}}, Evidence: text, Fix: text, Status: Kept{}, Repeats: 2}}},
		{name: "when Parse with a must finding repeating a finding then returns it without applying the supplied checks", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, checks: []Check{func(int, []Location) []string { return []string{"a supplied violation"} }}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 2}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "main.go", Line: 3}}, Evidence: text, Fix: text, Repeats: 2}}},
		{name: "when Parse with a must finding repeating a text then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": "x"}]}`, wantErr: true, wantMessage: []string{`finding 1 repeats "x", which is not a must finding of the previous review`}},
		{name: "when Parse with a must finding repeating a fraction then returns an error naming it", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, previous: Findings{Must{ID: 2, Policy: "functions", Evidence: text}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "main.go", "line": 3}], "evidence": "` + text + `", "fix": "` + text + `", "repeats": 1.5}]}`, wantErr: true, wantMessage: []string{`finding 1 repeats 1.5, which is not a must finding of the previous review`}},
		{name: "when Parse with a must finding outside the change caused by a line of the change then returns it with its cause", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"file": "main.go", "line": 3}]}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "README.md", Line: 1}}, Evidence: text, Fix: text, Cause: CausedBy{Locations: []Location{Added{File: "main.go", Line: 3}}}}}},
		{name: "when Parse with a must finding caused by a removed line and a commit of the change then returns it with its causes", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"file": "lib.go", "line": 2, "side": "old"}, {"commit": "abc1234"}]}]}`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "README.md", Line: 1}}, Evidence: text, Fix: text, Cause: CausedBy{Locations: []Location{Removed{File: "lib.go", Line: 2}, Commit{SHA: "abc1234"}}}}}},
		{name: "when Parse with a must finding caused by a line outside the change then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"file": "main.go", "line": 4}]}]}`, wantErr: true, wantMessage: []string{`finding 1 names in caused_by line 4 of main.go, which the change has not added`}},
		{name: "when Parse with a must finding caused by a removed line outside the change then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"file": "lib.go", "line": 3, "side": "old"}]}]}`, wantErr: true, wantMessage: []string{`finding 1 names in caused_by line 3 of lib.go, which the change has not removed`}},
		{name: "when Parse with a must finding caused by a commit outside the change then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"commit": "def5678"}]}]}`, wantErr: true, wantMessage: []string{`finding 1 names in caused_by commit def5678, which is not a commit of the change`}},
		{name: "when Parse with a must finding with an empty cause then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": []}]}`, wantErr: true, wantMessage: []string{`finding 1 has caused_by without a location`}},
		{name: "when Parse with a must finding with a cause that is not a list then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": "main.go"}]}`, wantErr: true, wantMessage: []string{`finding 1 has caused_by that is not a list of locations`}},
		{name: "when Parse with a must finding with a null cause then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": null}]}`, wantErr: true, wantMessage: []string{`finding 1 has caused_by without a location`}},
		{name: "when Parse with a must finding with a cause that is not a location then returns an error naming caused_by", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md", "line": 1}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"file": "main.go"}]}]}`, wantErr: true, wantMessage: []string{`finding 1 has caused_by location 1 that is not one`}},
		{name: "when Parse with a must finding with a cause whose at is not a location then returns an error naming at", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "must", "policy": "functions", "at": [{"file": "README.md"}], "evidence": "` + text + `", "fix": "` + text + `", "caused_by": [{"file": "main.go", "line": 3}]}]}`, wantErr: true, wantMessage: []string{`finding 1 has at location 1 that is not one`}},
		{name: "when Parse with a finding other than must with a cause then returns an error naming the field", policies: marked, maxLength: 500, change: Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{"findings": [{"severity": "nit", "fix": "` + text + `", "caused_by": [{"file": "main.go", "line": 3}]}]}`, wantErr: true, wantMessage: []string{`finding 1 of severity nit has caused_by, which is not one of its fields fix`}},
		{name: "when Parse with no findings field then returns an error", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{}`, wantErr: true, wantMessage: []string{`no findings`}},
		{name: "when Parse with invalid JSON then returns an error", policies: marked, maxLength: 500, severities: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}, data: `{`, wantErr: true, wantMessage: []string{`invalid review`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data), Rules{Policies: tt.policies, MaxLength: tt.maxLength, Change: tt.change, Checks: tt.checks, Severities: tt.severities, Previous: tt.previous})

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

func TestParseDispute(t *testing.T) {
	reason := rand.Text()
	tests := []struct {
		name      string
		data      string
		maxLength int
		want      Dispute
		wantErr   bool
	}{
		{name: "when ParseDispute with a reason then returns it", data: `{"reason": "` + reason + `"}`, maxLength: 26, want: Dispute(reason)},
		{name: "when ParseDispute with a reason longer than the limit then returns an error", data: `{"reason": "` + reason + `"}`, maxLength: 25, wantErr: true},
		{name: "when ParseDispute with an empty reason then returns an error", data: `{"reason": ""}`, maxLength: 26, wantErr: true},
		{name: "when ParseDispute with a blank reason then returns an error", data: `{"reason": " "}`, maxLength: 26, wantErr: true},
		{name: "when ParseDispute with no reason then returns an error", data: `{}`, maxLength: 26, wantErr: true},
		{name: "when ParseDispute with no JSON then returns an error", data: reason, maxLength: 26, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDispute([]byte(tt.data), tt.maxLength)

			if tt.wantErr != (err != nil) || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestFindingsMarshalJSON(t *testing.T) {
	text := rand.Text()
	tests := []struct {
		name     string
		findings Findings
		want     string
	}{
		{name: "when MarshalJSON with a finding of each severity then returns each with its severity and fields", findings: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "main.go", Line: 3}, Commit{SHA: text, BodyLine: 2}}, Evidence: text, Fix: text}, Task{ID: 2, Title: text, Cases: []string{text}, Resolution: Resolution("accepted")}, Imo{ID: 3, Alternative: text, Tradeoff: text}, Nit{ID: 4, Fix: text, Resolution: Resolution("declined")}}, want: `[{"id":1,"severity":"must","policy":"functions","at":[{"file":"main.go","line":3},{"commit":"` + text + `","body-line":2}],"evidence":"` + text + `","fix":"` + text + `"},{"id":2,"severity":"task","title":"` + text + `","cases":["` + text + `"],"resolution":"accepted"},{"id":3,"severity":"imo","alternative":"` + text + `","tradeoff":"` + text + `"},{"id":4,"severity":"nit","fix":"` + text + `","resolution":"declined"}]`},
		{name: "when MarshalJSON with a must finding caused by the change then returns it with caused_by", findings: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "README.md", Line: 1}}, Evidence: text, Fix: text, Cause: CausedBy{Locations: []Location{Added{File: "main.go", Line: 3}}}}}, want: `[{"id":1,"severity":"must","policy":"functions","at":[{"file":"README.md","line":1}],"evidence":"` + text + `","fix":"` + text + `","caused_by":[{"file":"main.go","line":3}]}]`},
		{name: "when MarshalJSON with no findings then returns an empty list", findings: Findings{}, want: `[]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.findings.MarshalJSON()

			if err != nil || string(got) != tt.want {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestFindingsUnmarshalJSON(t *testing.T) {
	text := rand.Text()
	tests := []struct {
		name    string
		data    string
		want    Findings
		wantErr bool
	}{
		{name: "when UnmarshalJSON with a finding of each severity then returns each case", data: `[{"id":1,"severity":"must","policy":"functions","at":[{"file":"main.go","line":3,"side":"old"}],"evidence":"` + text + `","fix":"` + text + `"},{"id":2,"severity":"task","title":"` + text + `","cases":["` + text + `"]},{"id":3,"severity":"imo","alternative":"` + text + `","tradeoff":"` + text + `","resolution":"declined"},{"id":4,"severity":"nit","fix":"` + text + `","resolution":"accepted"}]`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Removed{File: "main.go", Line: 3}}, Evidence: text, Fix: text}, Task{ID: 2, Title: text, Cases: []string{text}}, Imo{ID: 3, Alternative: text, Tradeoff: text, Resolution: Resolution("declined")}, Nit{ID: 4, Fix: text, Resolution: Resolution("accepted")}}},
		{name: "when UnmarshalJSON with a must finding with caused_by then returns it with its cause", data: `[{"id":1,"severity":"must","policy":"functions","at":[{"file":"README.md","line":1}],"evidence":"` + text + `","fix":"` + text + `","caused_by":[{"commit":"abc1234"}]}]`, want: Findings{Must{ID: 1, Policy: "functions", At: []Location{Added{File: "README.md", Line: 1}}, Evidence: text, Fix: text, Cause: CausedBy{Locations: []Location{Commit{SHA: "abc1234"}}}}}},
		{name: "when UnmarshalJSON with no findings then returns an empty list", data: `[]`, want: Findings{}},
		{name: "when UnmarshalJSON with an unknown severity then returns an error", data: `[{"id":1,"severity":"should","fix":"` + text + `"}]`, wantErr: true},
		{name: "when UnmarshalJSON with invalid JSON then returns an error", data: `[{`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Findings

			err := got.UnmarshalJSON([]byte(tt.data))

			if tt.wantErr != (err != nil) || (!tt.wantErr && !reflect.DeepEqual(got, tt.want)) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseChange(t *testing.T) {
	commit := rand.Text()
	tests := []struct {
		name    string
		patch   string
		commits []string
		want    Change
	}{
		{name: "when ParseChange with hunks then returns the lines each side changes and the commits", patch: "diff --git a/main.go b/main.go\n--- a/main.go\n+++ b/main.go\n@@ -2,2 +2,3 @@\n-a\n-b\n+c\n+d\n+e\n@@ -9 +10 @@\n-f\n+g\n", commits: []string{commit}, want: Change{Added: map[string][]int{"main.go": {2, 3, 4, 10}}, Removed: map[string][]int{"main.go": {2, 3, 9}}, Commits: []string{commit}}},
		{name: "when ParseChange with a new file then returns its lines added and none removed", patch: "diff --git a/lib.go b/lib.go\nnew file mode 100644\n--- /dev/null\n+++ b/lib.go\n@@ -0,0 +1,2 @@\n+a\n+b\n", want: Change{Added: map[string][]int{"lib.go": {1, 2}}, Removed: map[string][]int{}}},
		{name: "when ParseChange with a deleted file then returns its lines removed and none added", patch: "diff --git a/old.go b/old.go\ndeleted file mode 100644\n--- a/old.go\n+++ /dev/null\n@@ -1 +0,0 @@\n-a\n", want: Change{Added: map[string][]int{}, Removed: map[string][]int{"old.go": {1}}}},
		{name: "when ParseChange with removed and added lines that look like file headers then returns them as lines", patch: "diff --git a/q.sql b/q.sql\n--- a/q.sql\n+++ b/q.sql\n@@ -1 +1 @@\n--- a comment\n+++ a sum\n@@ -5 +5 @@\n-a\n+b\n", want: Change{Added: map[string][]int{"q.sql": {1, 5}}, Removed: map[string][]int{"q.sql": {1, 5}}}},
		{name: "when ParseChange with quoted paths then returns them unquoted", patch: "diff --git \"a/caf\\303\\251.go\" \"b/caf\\303\\251.go\"\n--- \"a/caf\\303\\251.go\"\n+++ \"b/caf\\303\\251.go\"\n@@ -1 +1 @@\n-a\n+b\n", want: Change{Added: map[string][]int{"café.go": {1}}, Removed: map[string][]int{"café.go": {1}}}},
		{name: "when ParseChange with a path git ends with a tab then returns the path without it", patch: "diff --git a/a b.go b/a b.go\n--- a/a b.go\t\n+++ b/a b.go\t\n@@ -1 +1 @@\n-a\n+b\n", want: Change{Added: map[string][]int{"a b.go": {1}}, Removed: map[string][]int{"a b.go": {1}}}},
		{name: "when ParseChange with no newline at the end of a file then returns the lines after it as lines", patch: "diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1 +1,2 @@\n-a\n\\ No newline at end of file\n+a\n+++ x\n", want: Change{Added: map[string][]int{"x": {1, 2}}, Removed: map[string][]int{"x": {1}}}},
		{name: "when ParseChange with no patch then returns no lines", patch: "", want: Change{Added: map[string][]int{}, Removed: map[string][]int{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseChange([]byte(tt.patch), tt.commits)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestLate(t *testing.T) {
	tests := []struct {
		name   string
		before Change
		since  Change
		id     int
		judged []Location
		want   int
	}{
		{name: "when Late with a finding only at a line untouched since the previous review then returns a violation", since: Change{Added: map[string][]int{"main.go": {2}}}, id: 1, judged: []Location{Added{File: "main.go", Line: 1}}, want: 1},
		{name: "when Late with a finding also at a line changed since the previous review then returns none", since: Change{Added: map[string][]int{"main.go": {2}}}, id: 1, judged: []Location{Added{File: "main.go", Line: 1}, Added{File: "main.go", Line: 2}}, want: 0},
		{name: "when Late with a finding at a line removed before the previous review then returns a violation", before: Change{Removed: map[string][]int{"README.md": {1}}}, id: 1, judged: []Location{Removed{File: "README.md", Line: 1}}, want: 1},
		{name: "when Late with a finding at a line removed since the previous review then returns none", id: 1, judged: []Location{Removed{File: "README.md", Line: 1}}, want: 0},
		{name: "when Late with a finding at a commit then returns none", id: 1, judged: []Location{Commit{SHA: "abc1234"}}, want: 0},
		{name: "when Late with a finding at no location then returns none", id: 1, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Late(tt.before, tt.since)(tt.id, tt.judged)

			if len(got) != tt.want {
				t.Errorf("got %q, want %d violations", got, tt.want)
			}
		})
	}
}

func TestParseLocations(t *testing.T) {
	tests := []struct {
		name     string
		data     string
		want     []Location
		wantErrs int
	}{
		{name: "when ParseLocations with a line, a removed line and a commit then returns each", data: `[{"file": "main.go", "line": 3}, {"file": "lib.go", "line": 2, "side": "old"}, {"commit": "abc1234", "body-line": 1}]`, want: []Location{Added{File: "main.go", Line: 3}, Removed{File: "lib.go", Line: 2}, Commit{SHA: "abc1234", BodyLine: 1}}},
		{name: "when ParseLocations with a location that is not one then returns an error for it beside the others", data: `[{"file": "main.go"}, {"file": "main.go", "line": 3}]`, want: []Location{Added{File: "main.go", Line: 3}}, wantErrs: 1},
		{name: "when ParseLocations with an empty list then returns none", data: `[]`},
		{name: "when ParseLocations with null then returns none", data: `null`},
		{name: "when ParseLocations with nothing then returns none", data: ``},
		{name: "when ParseLocations with a value that is not a list then returns an error", data: `"main.go"`, wantErrs: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := ParseLocations(json.RawMessage(tt.data))

			if !reflect.DeepEqual(got, tt.want) || len(errs) != tt.wantErrs {
				t.Errorf("got %#v, %v, want %#v with %d errors", got, errs, tt.want, tt.wantErrs)
			}
		})
	}
}

func TestChangeOutside(t *testing.T) {
	change := Change{Added: map[string][]int{"main.go": {3}}, Removed: map[string][]int{"lib.go": {2}}, Commits: []string{"abc1234567"}}
	tests := []struct {
		name      string
		locations []Location
		want      []string
	}{
		{name: "when Outside with locations in the change then returns none", locations: []Location{Added{File: "main.go", Line: 3}, Removed{File: "lib.go", Line: 2}, Commit{SHA: "abc1234"}}},
		{name: "when Outside with a line the change does not add then returns it", locations: []Location{Added{File: "main.go", Line: 4}}, want: []string{"line 4 of main.go, which the change has not added"}},
		{name: "when Outside with a line the change does not remove then returns it", locations: []Location{Removed{File: "lib.go", Line: 3}}, want: []string{"line 3 of lib.go, which the change has not removed"}},
		{name: "when Outside with a commit outside the change then returns it", locations: []Location{Commit{SHA: "def5678"}}, want: []string{"commit def5678, which is not a commit of the change"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := change.Outside(tt.locations)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInUse(t *testing.T) {
	tests := []struct {
		name  string
		names []string
		want  []Severity
	}{
		{name: "when InUse with names then returns their severities in the order of all severities", names: []string{"nit", "must"}, want: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "nit", Fields: []string{"fix"}}}},
		{name: "when InUse with every name then returns every severity", names: []string{"must", "task", "imo", "nit"}, want: []Severity{{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}}, {Name: "task", Fields: []string{"title", "cases"}}, {Name: "imo", Fields: []string{"alternative", "tradeoff"}}, {Name: "nit", Fields: []string{"fix"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := InUse(tt.names)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
