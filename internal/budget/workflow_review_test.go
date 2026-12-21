//go:build small

package budget

import (
	"crypto/rand"
	"reflect"
	"testing"

	"github.com/toms74209200/shampoo/internal/settings"
	"github.com/toms74209200/shampoo/internal/usage"
)

func TestParseStats(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []Stat
	}{
		{name: "when ParseStats with summaries and reviews then returns them in order", data: "{\"task\":\"a\",\"repairs\":1,\"questions\":2}\n{\"review\":\"workflow\"}\n{\"review\":\"human\",\"issue\":\"u\"}\n", want: []Stat{MergedTask{Task: "a", Questions: 2, Repairs: 1, Record: "{\"task\":\"a\",\"repairs\":1,\"questions\":2}"}, WorkflowReviewed{}, HumanReviewed{Issue: "u"}}},
		{name: "when ParseStats with the violations findings tokens and lines of a task then returns them with it", data: `{"task":"a","violations":{"r":1},"findings":{"p":2},"tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"changed":5}`, want: []Stat{MergedTask{Task: "a", Violations: map[string]int{"r": 1}, Findings: map[string]int{"p": 2}, Tokens: &usage.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Changed: 5, Record: `{"task":"a","violations":{"r":1},"findings":{"p":2},"tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4},"changed":5}`}}},
		{name: "when ParseStats with a broken last line then returns the lines before it", data: "{\"task\":\"a\"}\n{\"task\":\"b", want: []Stat{MergedTask{Task: "a", Record: "{\"task\":\"a\"}"}}},
		{name: "when ParseStats with an unknown review then returns the other lines", data: "{\"review\":\"other\"}\n{\"task\":\"a\"}\n", want: []Stat{MergedTask{Task: "a", Record: "{\"task\":\"a\"}"}}},
		{name: "when ParseStats with a task judged costly then returns the verdict with the output of its check", data: "{\"review\":\"cost\",\"task\":\"a\",\"check\":\"c\",\"costly\":true,\"output\":\"o\"}\n", want: []Stat{CostJudged{Task: "a", Verdict: Costly{Task: "a", Check: "c", Output: "o"}}}},
		{name: "when ParseStats with a task judged not costly then returns it as affordable", data: "{\"review\":\"cost\",\"task\":\"a\",\"check\":\"c\"}\n", want: []Stat{CostJudged{Task: "a", Verdict: Affordable{}}}},
		{name: "when ParseStats with no data then returns no line", data: "", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseStats([]byte(tt.data))

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestReviewing(t *testing.T) {
	first, second, third := rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name   string
		stats  []Stat
		limits settings.WorkflowReview
		want   Due
	}{
		{name: "when Reviewing with a task judged costly then returns a review naming it once", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Costly: []Costly{{Task: first, Check: third}}}},
		{name: "when Reviewing with a task judged affordable then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task judged costly before the latest review then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, WorkflowReviewed{}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task named as one judged costly before the latest review then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, WorkflowReviewed{}, MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task named as one judged costly before a human reviewed then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, HumanReviewed{}, MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with questions within the limit then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with more tasks asking than the limit then returns a review naming them", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 3}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{first, second}}},
		{name: "when Reviewing with more tasks repairing than the limit then returns a review naming them", stats: []Stat{MergedTask{Task: first, Repairs: 1}, MergedTask{Task: second, Repairs: 2, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{second}, Repaired: []string{first, second}}},
		{name: "when Reviewing with tasks asking before the window then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, MergedTask{Task: third}, MergedTask{Task: third}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with tasks asking before the latest review then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, WorkflowReviewed{}, MergedTask{Task: third, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with failed reviews up to the limit then returns a review", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{first, second}}},
		{name: "when Reviewing with failed reviews beyond the limit then returns an escalation", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: third}, WorkflowReviewed{}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Escalate{Failed: 2, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with failed reviews beyond the limit and a costly task that repaired then returns an escalation with both", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: first, Repairs: 2, Changed: 3}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: second, Output: third}}}, limits: settings.WorkflowReview{Tasks: 2, MaxRepairs: 1}, want: Escalate{Failed: 1, Limits: settings.WorkflowReview{Tasks: 2, MaxRepairs: 1}, Merged: 1, Repaired: []MergedTask{{Task: first, Repairs: 2, Changed: 3}}, Costly: []CostlyTask{{Task: MergedTask{Task: first, Repairs: 2, Changed: 3}, Check: second, Output: third}}}},
		{name: "when Reviewing with a review followed by more tasks than the window then returns a review", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: third}, WorkflowReviewed{}, MergedTask{Task: third}, MergedTask{Task: third}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{first, second}}},
		{name: "when Reviewing with failed reviews before a human review then returns a review", stats: []Stat{WorkflowReviewed{}, HumanReviewed{}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Asked: []string{first, second}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Reviewing(tt.stats, tt.limits)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestUncosted(t *testing.T) {
	tests := []struct {
		name   string
		stats  []Stat
		limits settings.WorkflowReview
		want   []Costing
	}{
		{name: "when Uncosted with no cost check then returns none", stats: []Stat{MergedTask{Task: "a", Record: "1"}}, limits: settings.WorkflowReview{Tasks: 2}, want: nil},
		{name: "when Uncosted with tasks not judged then returns each with the records up to it", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 2, CostCheck: "c"}, want: []Costing{{Task: "a", Records: []byte("1\n")}, {Task: "b", Records: []byte("1\n2\n")}}},
		{name: "when Uncosted with a task judged then returns the others", stats: []Stat{MergedTask{Task: "a", Record: "1"}, CostJudged{Task: "a", Verdict: Affordable{}}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 2, CostCheck: "c"}, want: []Costing{{Task: "b", Records: []byte("1\n2\n")}}},
		{name: "when Uncosted with two tasks of one name and one judged then returns the later", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "a", Record: "2"}, CostJudged{Task: "a", Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, CostCheck: "c"}, want: []Costing{{Task: "a", Records: []byte("1\n2\n")}}},
		{name: "when Uncosted with a task judged after one of its name left the window then returns the others", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "a", Record: "2"}, CostJudged{Task: "a", Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 1, CostCheck: "c"}, want: []Costing{}},
		{name: "when Uncosted with a task before the latest review then returns those after it with every record", stats: []Stat{MergedTask{Task: "a", Record: "1"}, WorkflowReviewed{}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 2, CostCheck: "c"}, want: []Costing{{Task: "b", Records: []byte("1\n2\n")}}},
		{name: "when Uncosted with more tasks than the window then returns the latest", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 1, CostCheck: "c"}, want: []Costing{{Task: "b", Records: []byte("1\n2\n")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Uncosted(tt.stats, tt.limits)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseCost(t *testing.T) {
	task, check, output := rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name    string
		code    int
		want    StatLine
		wantErr bool
	}{
		{name: "when ParseCost with a check that passed then returns the task as not costly", code: 0, want: StatLine{Review: "cost", Task: task, Check: check, Output: output}},
		{name: "when ParseCost with a check that exited 1 then returns the task as costly", code: 1, want: StatLine{Review: "cost", Task: task, Check: check, Costly: true, Output: output}},
		{name: "when ParseCost with a check that exited otherwise then returns an error", code: 2, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCost(task, check, tt.code, []byte(output))

			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	branch, defaultBranch, kind := rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name    string
		pending []byte
		lines   []Line
		branch  string
		want    Opening
	}{
		{name: "when Open with a new branch and a pending kind then returns the line of its kind with none pending", pending: []byte(kind), branch: branch, want: Opening{Lines: []Line{{Task: branch, Transition: "open", Kind: kind}}}},
		{name: "when Open with nothing pending then returns no line", branch: branch, want: Opening{}},
		{name: "when Open with the default branch then returns the kind still pending", pending: []byte(kind), branch: defaultBranch, want: Opening{Pending: []byte(kind)}},
		{name: "when Open with no branch checked out then returns the kind still pending", pending: []byte(kind), branch: "HEAD", want: Opening{Pending: []byte(kind)}},
		{name: "when Open with a branch already in the ledger then returns the kind still pending", pending: []byte(kind), lines: []Line{{Task: branch}}, branch: branch, want: Opening{Pending: []byte(kind)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Open(tt.pending, tt.lines, tt.branch, defaultBranch)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
