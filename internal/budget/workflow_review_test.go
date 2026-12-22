//go:build small

package budget

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"reflect"
	"slices"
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
		{name: "when ParseStats with summaries and reviews then returns them in order", data: "{\"task\":\"" + first + "\",\"repairs\":" + fmt.Sprint(one) + ",\"questions\":" + fmt.Sprint(two) + "}\n{\"review\":\"workflow\"}\n{\"review\":\"human\",\"issue\":\"" + second + "\"}\n", want: []Stat{MergedTask{Task: first, Questions: two, Repairs: one, Spent: Unmeasured{}, Measures: map[string]float64{"questions": float64(two), "repairs": float64(one), "attempts": 0, "violations": 0, "findings": 0, "millis": 0}, Record: "{\"task\":\"" + first + "\",\"repairs\":" + fmt.Sprint(one) + ",\"questions\":" + fmt.Sprint(two) + "}"}, WorkflowReviewedUnexplained{}, HumanReviewed{Issue: second}}},
		{name: "when ParseStats with everything recorded of a task then returns it with each measure", data: `{"task":"` + first + `","kind":"` + second + `","attempts":{"edit":2,"task":3},"millis":{"lint":40,"tests":50},"violations":{"lint":6,"` + second + `":1},"findings":{"` + third + `":7,"tests":8},"tokens":{"input":` + fmt.Sprint(three) + `,"cache-creation":` + fmt.Sprint(four) + `,"cache-read":` + fmt.Sprint(five) + `,"output":` + fmt.Sprint(six) + `},"changed":` + fmt.Sprint(seven) + `}`, want: []Stat{MergedTask{Task: first, Kind: second, Violations: map[string]int{"lint": 6, second: 1}, Findings: map[string]int{third: 7, "tests": 8}, Spent: Measured{Tokens: usage.Tokens{Input: three, CacheCreation: four, CacheRead: five, Output: six}, Changed: seven}, Measures: map[string]float64{"questions": 0, "repairs": 0, "attempts": 5, "violations": 7, "findings": 15, "millis": 90, "input-tokens": float64(three), "cache-creation-tokens": float64(four), "cache-read-tokens": float64(five), "output-tokens": float64(six), "changed": float64(seven)}, Record: `{"task":"` + first + `","kind":"` + second + `","attempts":{"edit":2,"task":3},"millis":{"lint":40,"tests":50},"violations":{"lint":6,"` + second + `":1},"findings":{"` + third + `":7,"tests":8},"tokens":{"input":` + fmt.Sprint(three) + `,"cache-creation":` + fmt.Sprint(four) + `,"cache-read":` + fmt.Sprint(five) + `,"output":` + fmt.Sprint(six) + `},"changed":` + fmt.Sprint(seven) + `}`}}},
		{name: "when ParseStats with a broken last line then returns the lines before it", data: "{\"task\":\"" + first + "\"}\n{\"task\":\"" + second, want: []Stat{MergedTask{Task: first, Spent: Unmeasured{}, Measures: map[string]float64{"questions": 0, "repairs": 0, "attempts": 0, "violations": 0, "findings": 0, "millis": 0}, Record: "{\"task\":\"" + first + "\"}"}}},
		{name: "when ParseStats with an unknown review then returns the other lines", data: "{\"review\":\"other\"}\n{\"task\":\"" + first + "\"}\n", want: []Stat{MergedTask{Task: first, Spent: Unmeasured{}, Measures: map[string]float64{"questions": 0, "repairs": 0, "attempts": 0, "violations": 0, "findings": 0, "millis": 0}, Record: "{\"task\":\"" + first + "\"}"}}},
		{name: "when ParseStats with a task judged costly then returns the verdict with the output of its check", data: "{\"review\":\"cost\",\"task\":\"" + first + "\",\"check\":\"" + second + "\",\"costly\":true,\"output\":\"" + third + "\"}\n", want: []Stat{CostJudged{Task: first, Verdict: Costly{Task: first, Check: second, Output: third}}}},
		{name: "when ParseStats with a task judged not costly then returns it as affordable", data: "{\"review\":\"cost\",\"task\":\"" + first + "\",\"check\":\"" + second + "\"}\n", want: []Stat{CostJudged{Task: first, Verdict: Affordable{}}}},
		{name: "when ParseStats with a review and what raised it then returns it with that", data: "{\"review\":\"workflow\",\"raised\":[{\"for\":\"costly\",\"tasks\":[\"" + first + "\"],\"count\":" + fmt.Sprint(one) + ",\"limit\":" + fmt.Sprint(two) + "}]}\n", want: []Stat{WorkflowReviewed{Raised: []Raise{{For: "costly", Tasks: []string{first}, Count: one, Limit: two}}}}},
		{name: "when ParseStats with a review judged as failed then returns it as failed", data: "{\"review\":\"judged\",\"of\":" + fmt.Sprint(one) + ",\"failed\":true,\"outcomes\":[{\"for\":\"asked\",\"verdict\":\"worse\"}],\"effect\":[{\"measure\":\"" + first + "\",\"before\":1.5,\"after\":2.5,\"verdict\":\"worse\"}]}\n", want: []Stat{ReviewJudged{Of: one, Conclusion: Failed{Line: StatLine{Review: "judged", Of: one, Failed: true, Outcomes: []Outcome{{For: "asked", Verdict: "worse"}}, Effect: []Comparison{{Measure: first, Before: 1.5, After: 2.5, Verdict: "worse"}}}}}}},
		{name: "when ParseStats with a review judged as not failed then returns it as held", data: "{\"review\":\"judged\",\"of\":" + fmt.Sprint(one) + "}\n", want: []Stat{ReviewJudged{Of: one, Conclusion: Held{Line: StatLine{Review: "judged", Of: one}}}}},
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
		{name: "when Reviewing with a task judged costly then returns a review naming it once", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third, Output: second}}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third, Output: second}}}, limits: settings.WorkflowReview{Tasks: one, MaxQuestions: two, MaxRepairs: three, MaxFailedAttempts: four}, want: Review{Raised: []Raise{{For: "costly", Tasks: []string{first}, Count: 1}}, Costly: []Costly{{Task: first, Check: third, Output: second}}}},
		{name: "when Reviewing with a task judged affordable then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task judged costly that left the window then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 1, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task judged costly before the latest review then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, WorkflowReviewed{}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with a task named as one judged costly before the latest review then returns steady", stats: []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: third}}, WorkflowReviewed{}, MergedTask{Task: first}, CostJudged{Task: first, Verdict: Affordable{}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with questions within the limit then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with more tasks asking than the limit then returns a review naming them", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 3}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with more tasks repairing than the limit then returns a review naming them", stats: []Stat{MergedTask{Task: first, Repairs: 1}, MergedTask{Task: second, Repairs: 2, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Raised: []Raise{{For: "repaired", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{second}, Repaired: []string{first, second}}},
		{name: "when Reviewing with tasks asking before the window then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, MergedTask{Task: third}, MergedTask{Task: third}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with tasks asking before the latest review then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, WorkflowReviewed{}, MergedTask{Task: third, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Steady{}},
		{name: "when Reviewing with failed reviews up to the limit then returns a review", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with failed reviews beyond the limit then returns an escalation with each", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, MergedTask{Task: third}, WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Review: "judged", Of: 1, Failed: true, Outcomes: []Outcome{{For: "asked", Verdict: "raised again"}}}}, {Raised: []Raise{{For: "asked"}}, Line: StatLine{Review: "judged", Of: 2, Failed: true, Outcomes: []Outcome{{For: "asked", Verdict: "raised again"}}}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 1}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with a failed review beyond the limit and a costly task that repaired then returns an escalation with both", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "costly"}}}, MergedTask{Task: first, Repairs: 1}, MergedTask{Task: second, Repairs: 1}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: second, Output: third}}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "costly"}}, Line: StatLine{Review: "judged", Of: 1, Failed: true, Outcomes: []Outcome{{For: "costly", Verdict: "raised again"}}}}}, Raised: []Raise{{For: "repaired", Tasks: []string{first, second}, Count: 2, Limit: 1}, {For: "costly", Tasks: []string{first}, Count: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, Merged: 2, Repaired: []MergedTask{{Task: first, Repairs: 1}, {Task: second, Repairs: 1}}, Costly: []CostlyTask{{Task: MergedTask{Task: first, Repairs: 1}, Check: second, Output: third}}}},
		{name: "when Reviewing with a review raised for something else before then returns a review", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "costly"}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with failed reviews before a human review then returns a review", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, HumanReviewed{}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with a review judged as held then returns a review", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Held{Line: StatLine{Of: 1}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with a failed review before one judged as held then returns a review", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}, WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 2, Conclusion: Held{Line: StatLine{Of: 2}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with a failed review before one not judged yet then returns an escalation with the failed", stats: []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}, WorkflowReviewed{Raised: []Raise{{For: "costly"}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 1}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with a review recorded without what raised it then returns a review", stats: []Stat{WorkflowReviewedUnexplained{}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with a failed review after one recorded without what raised it then returns an escalation with its number", stats: []Stat{WorkflowReviewedUnexplained{}, WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 2, Conclusion: Failed{Line: StatLine{Of: 2}}}, MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 2}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with tasks asking before a review recorded without what raised it then returns steady", stats: []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}, WorkflowReviewedUnexplained{}}, limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Steady{}},
		{name: "when Reviewing with a failed review and another due at the end of the least window then returns an escalation", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 8), []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}), limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 1}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with a failed review and another due after the least window then returns a review", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 9), []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}), limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with a failed review and another due at the end of a longer window then returns an escalation", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 10), []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}), limits: settings.WorkflowReview{Tasks: 12, MaxQuestions: 1, MaxRepairs: 1}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 1}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 12, MaxQuestions: 1, MaxRepairs: 1}, Merged: 12, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with a failed review and another due after a longer window then returns a review", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 11), []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}), limits: settings.WorkflowReview{Tasks: 12, MaxQuestions: 1, MaxRepairs: 1}, want: Review{Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Asked: []string{first, second}}},
		{name: "when Reviewing with two failed reviews a window apart then returns an escalation with both", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 2, Conclusion: Failed{Line: StatLine{Of: 2}}}}, []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}), limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 1}}, {Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 2}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with two failed reviews more than a window apart then returns an escalation with the later", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 1, Conclusion: Failed{Line: StatLine{Of: 1}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 11), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}, ReviewJudged{Of: 2, Conclusion: Failed{Line: StatLine{Of: 2}}}}, []Stat{MergedTask{Task: first, Questions: 1}, MergedTask{Task: second, Questions: 1}}), limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "asked"}}, Line: StatLine{Of: 2}}}, Raised: []Raise{{For: "asked", Tasks: []string{first, second}, Count: 2, Limit: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1}, Merged: 2, Asked: []MergedTask{{Task: first, Questions: 1}, {Task: second, Questions: 1}}}},
		{name: "when Reviewing with a task costly again as the tenth after a review of one then returns an escalation", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "costly"}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 9), []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: second}}}), limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Escalate{Failed: []FailedReview{{Raised: []Raise{{For: "costly"}}, Line: StatLine{Review: "judged", Of: 1, Failed: true, Outcomes: []Outcome{{For: "costly", Verdict: "raised again"}}}}}, Raised: []Raise{{For: "costly", Tasks: []string{first}, Count: 1}}, Limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, Merged: 2, Costly: []CostlyTask{{Task: MergedTask{Task: first}, Check: second}}}},
		{name: "when Reviewing with a task costly again as the eleventh after a review of one then returns a review", stats: slices.Concat([]Stat{WorkflowReviewed{Raised: []Raise{{For: "costly"}}}}, slices.Repeat([]Stat{MergedTask{Task: third}}, 10), []Stat{MergedTask{Task: first}, CostJudged{Task: first, Verdict: Costly{Task: first, Check: second}}}), limits: settings.WorkflowReview{Tasks: 2, MaxQuestions: 1, MaxRepairs: 1, MaxFailedAttempts: 0}, want: Review{Raised: []Raise{{For: "costly", Tasks: []string{first}, Count: 1}}, Costly: []Costly{{Task: first, Check: second}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Reviewing(tt.stats, tt.limits).Due

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestReviewingEffect(t *testing.T) {
	task := rand.Text()
	tests := []struct {
		name       string
		stats      []Stat
		tasks      int
		wantJudged []StatLine
		wantEffect []Comparison
	}{
		{name: "when Reviewing with enough tasks around a review then returns it judged with its effect", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10)), tasks: 20, wantJudged: []StatLine{{Review: "judged", Of: 1, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}}}, wantEffect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}},
		{name: "when Reviewing with tasks around a review that changed nothing then returns it judged as failed", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10)), tasks: 20, wantJudged: []StatLine{{Review: "judged", Of: 1, Failed: true, Outcomes: []Outcome{{For: "asked", Verdict: "unchanged"}}, Effect: []Comparison{{Measure: "questions", Before: 1, After: 1, Verdict: "unchanged"}}}}, wantEffect: []Comparison{{Measure: "questions", Before: 1, After: 1, Verdict: "unchanged"}}},
		{name: "when Reviewing with a window above ten tasks then returns the effect with each before it", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 5}}}, 10), slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10)), tasks: 20, wantJudged: []StatLine{{Review: "judged", Of: 1, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Before: 2.46, After: 0, Verdict: "improved"}}}}, wantEffect: []Comparison{{Measure: "questions", Before: 2.46, After: 0, Verdict: "improved"}}},
		{name: "when Reviewing with a review judged already then returns its effect only", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10), []Stat{ReviewJudged{Of: 1, Conclusion: Held{Line: StatLine{Of: 1}}}}), tasks: 20, wantJudged: nil, wantEffect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}},
		{name: "when Reviewing with too few tasks after a review then returns neither", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 9)), tasks: 20, wantJudged: nil, wantEffect: nil},
		{name: "when Reviewing with tasks before the window then returns the effect without them", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 5}}}, 3), slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10)), tasks: 10, wantJudged: []StatLine{{Review: "judged", Of: 1, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}}}, wantEffect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}},
		{name: "when Reviewing with a window below ten tasks then returns the effect on ten", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 5}}}, 3), slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10)), tasks: 2, wantJudged: []StatLine{{Review: "judged", Of: 1, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}}}, wantEffect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}},
		{name: "when Reviewing with the task of a workflow review among the others then returns the effect without it", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Kind: "workflow", Measures: map[string]float64{"questions": 5}}}, 1), slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10)), tasks: 20, wantJudged: []StatLine{{Review: "judged", Of: 1, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}}}, wantEffect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}},
		{name: "when Reviewing with a later review not judged yet then returns the earlier judged and no effect", stats: slices.Concat(slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 1}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}, slices.Repeat([]Stat{MergedTask{Task: task, Measures: map[string]float64{"questions": 0}}}, 10), []Stat{WorkflowReviewed{Raised: []Raise{{For: "asked"}}}}), tasks: 20, wantJudged: []StatLine{{Review: "judged", Of: 1, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Before: 1, After: 0, Verdict: "improved"}}}}, wantEffect: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Reviewing(tt.stats, settings.WorkflowReview{Tasks: tt.tasks})

			if !reflect.DeepEqual(got.Judged, tt.wantJudged) || !reflect.DeepEqual(got.Effect, tt.wantEffect) {
				t.Errorf("got %#v, %#v, want %#v, %#v", got.Judged, got.Effect, tt.wantJudged, tt.wantEffect)
			}
		})
	}
}

func TestUncosted(t *testing.T) {
	first, second, check := rand.Text(), rand.Text(), rand.Text()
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
		{name: "when Uncosted with a review judged after a task then returns the task", stats: []Stat{MergedTask{Task: first, Record: second}, ReviewJudged{Of: 1}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.CostCheck{ID: check}}, want: Unjudged{Check: check, Costings: []Costing{{Task: first, Records: []byte(second + "\n")}}}},
		{name: "when Uncosted with a task before a review recorded without what raised it then returns nothing to judge", stats: []Stat{MergedTask{Task: first, Record: second}, WorkflowReviewedUnexplained{}}, limits: settings.WorkflowReview{Tasks: 2, CostJudge: settings.CostCheck{ID: check}}, want: Judged{}},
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

			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
