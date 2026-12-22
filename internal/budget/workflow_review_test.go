//go:build small

package budget

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"reflect"
	"testing"

	"github.com/toms74209200/shampoo/internal/settings"
	"github.com/toms74209200/shampoo/internal/usage"
)

func TestParseStats(t *testing.T) {
	first, second, third := rand.Text(), rand.Text(), rand.Text()
	one, two, three, four, five, six, seven := mathrand.Int(), mathrand.Int(), mathrand.Int(), mathrand.Int(), mathrand.Int(), mathrand.Int(), mathrand.Int()
	tests := []struct {
		name string
		data string
		want []Stat
	}{
		{name: "when ParseStats with summaries and reviews then returns them in order", data: "{\"task\":\"" + first + "\",\"repairs\":" + fmt.Sprint(one) + ",\"questions\":" + fmt.Sprint(two) + "}\n{\"review\":\"workflow\"}\n{\"review\":\"human\",\"issue\":\"" + second + "\"}\n", want: []Stat{MergedTask{Task: first, Questions: two, Repairs: one, Spent: Unmeasured{}, Record: "{\"task\":\"" + first + "\",\"repairs\":" + fmt.Sprint(one) + ",\"questions\":" + fmt.Sprint(two) + "}"}, WorkflowReviewed{}, HumanReviewed{Issue: second}}},
		{name: "when ParseStats with the violations findings tokens and lines of a task then returns them with it", data: `{"task":"` + first + `","violations":{"` + second + `":` + fmt.Sprint(one) + `},"findings":{"` + third + `":` + fmt.Sprint(two) + `},"tokens":{"input":` + fmt.Sprint(three) + `,"cache-creation":` + fmt.Sprint(four) + `,"cache-read":` + fmt.Sprint(five) + `,"output":` + fmt.Sprint(six) + `},"changed":` + fmt.Sprint(seven) + `}`, want: []Stat{MergedTask{Task: first, Violations: map[string]int{second: one}, Findings: map[string]int{third: two}, Spent: Measured{Tokens: usage.Tokens{Input: three, CacheCreation: four, CacheRead: five, Output: six}, Changed: seven}, Record: `{"task":"` + first + `","violations":{"` + second + `":` + fmt.Sprint(one) + `},"findings":{"` + third + `":` + fmt.Sprint(two) + `},"tokens":{"input":` + fmt.Sprint(three) + `,"cache-creation":` + fmt.Sprint(four) + `,"cache-read":` + fmt.Sprint(five) + `,"output":` + fmt.Sprint(six) + `},"changed":` + fmt.Sprint(seven) + `}`}}},
		{name: "when ParseStats with a broken last line then returns the lines before it", data: "{\"task\":\"" + first + "\"}\n{\"task\":\"" + second, want: []Stat{MergedTask{Task: first, Spent: Unmeasured{}, Record: "{\"task\":\"" + first + "\"}"}}},
		{name: "when ParseStats with an unknown review then returns the other lines", data: "{\"review\":\"other\"}\n{\"task\":\"" + first + "\"}\n", want: []Stat{MergedTask{Task: first, Spent: Unmeasured{}, Record: "{\"task\":\"" + first + "\"}"}}},
		{name: "when ParseStats with a task judged costly then returns the verdict with the output of its check", data: "{\"review\":\"cost\",\"task\":\"" + first + "\",\"check\":\"" + second + "\",\"costly\":true,\"output\":\"" + third + "\"}\n", want: []Stat{CostJudged{Task: first, Verdict: Costly{Task: first, Check: second, Output: third}}}},
		{name: "when ParseStats with a task judged not costly then returns it as affordable", data: "{\"review\":\"cost\",\"task\":\"" + first + "\",\"check\":\"" + second + "\"}\n", want: []Stat{CostJudged{Task: first, Verdict: Affordable{}}}},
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
	one, two, three, four := mathrand.Int(), mathrand.Int(), mathrand.Int(), mathrand.Int()
	tests := []struct {
		name   string
		stats  []Stat
		limits settings.WorkflowReview
		want   Due
	}{
		{name: "when Reviewing with a task judged costly then returns a review naming it once", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third, Output: second}}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third, Output: second}}}, limits: settings.WorkflowReview{Tasks: one, MaxQuestions: two, MaxRepairs: three, MaxFailedAttempts: four}, want: Review{Costly: []Costly{{Task: first, Check: third, Output: second}}}},
		{name: "when Reviewing with a task judged affordable then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task judged costly that left the window then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 1, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task judged costly before the latest review then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, WorkflowReviewed{}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task named as one judged costly before the latest review then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, WorkflowReviewed{}, MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task named as one judged costly before a human reviewed then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, HumanReviewed{}, MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with questions within the limit then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with more tasks asking than the limit then returns a review naming them", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 3}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{first, second}}},
		{name: "when Reviewing with more tasks repairing than the limit then returns a review naming them", stats: []Stat{MergedTask{Task: first, Repairs: 1}, MergedTask{Task: second, Repairs: 2, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{second}, Repaired: []string{first, second}}},
		{name: "when Reviewing with tasks asking before the window then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, MergedTask{Task: third}, MergedTask{Task: third}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with tasks asking before the latest review then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, WorkflowReviewed{}, MergedTask{Task: third, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with failed reviews up to the limit then returns a review", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Asked: []string{first, second}}},
		{name: "when Reviewing with failed reviews beyond the limit then returns an escalation", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: third}, WorkflowReviewed{}, MergedTask{Task: first, Questions: one}, MergedTask{Task: second, Questions: two}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: three, MaxFailedAttempts: 1}, want: Escalate{Failed: 2, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: three, MaxFailedAttempts: 1}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: one}, {Task: second, Questions: two}}}},
		{name: "when Reviewing with failed reviews beyond the limit and a costly task that repaired then returns an escalation with both", stats: []Stat{WorkflowReviewed{}, MergedTask{Task: first, Repairs: one, Spent: Measured{Changed: two}}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: second, Output: third}}}, limits: settings.WorkflowReview{Tasks: 2, MaxRepairs: 1}, want: Escalate{Failed: 1, Limits: settings.WorkflowReview{Tasks: 2, MaxRepairs: 1}, Merged: 1, Repaired: []MergedTask{{Task: first, Repairs: one, Spent: Measured{Changed: two}}}, Costly: []CostlyTask{{Task: MergedTask{Task: first, Repairs: one, Spent: Measured{Changed: two}}, Check: second, Output: third}}}},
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
		want   Costs
	}{
		{name: "when Uncosted with no cost check then returns nothing to judge", stats: []Stat{MergedTask{Task: "a", Record: "1"}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.NoCostCheck{}}, want: Judged{}},
		{name: "when Uncosted with tasks not judged then returns each with the records up to it", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.CostCheck{ID: "c"}}, want: Unjudged{Check: "c", Costings: []Costing{{Task: "a", Records: []byte("1\n")}, {Task: "b", Records: []byte("1\n2\n")}}}},
		{name: "when Uncosted with a task judged then returns the others", stats: []Stat{MergedTask{Task: "a", Record: "1"}, CostJudged{Task: "a", Verdict: Affordable{}}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.CostCheck{ID: "c"}}, want: Unjudged{Check: "c", Costings: []Costing{{Task: "b", Records: []byte("1\n2\n")}}}},
		{name: "when Uncosted with two tasks of one name and one judged then returns the later", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "a", Record: "2"}, CostJudged{Task: "a", Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.CostCheck{ID: "c"}}, want: Unjudged{Check: "c", Costings: []Costing{{Task: "a", Records: []byte("1\n2\n")}}}},
		{name: "when Uncosted with a task judged after one of its name left the window then returns nothing to judge", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "a", Record: "2"}, CostJudged{Task: "a", Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 1, CostJudge: settings.CostCheck{ID: "c"}}, want: Judged{}},
		{name: "when Uncosted with a task before the latest review then returns those after it with every record", stats: []Stat{MergedTask{Task: "a", Record: "1"}, WorkflowReviewed{}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.CostCheck{ID: "c"}}, want: Unjudged{Check: "c", Costings: []Costing{{Task: "b", Records: []byte("1\n2\n")}}}},
		{name: "when Uncosted with more tasks than the window then returns the latest", stats: []Stat{MergedTask{Task: "a", Record: "1"}, MergedTask{Task: "b", Record: "2"}}, limits: settings.WorkflowReview{Tasks: 1, CostJudge: settings.CostCheck{ID: "c"}}, want: Unjudged{Check: "c", Costings: []Costing{{Task: "b", Records: []byte("1\n2\n")}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Uncosted(tt.stats, tt.limits)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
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
