//go:build small

package next

import (
	"crypto/rand"
	mathrand "math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
	"github.com/toms74209200/shampoo/internal/policy"
	"github.com/toms74209200/shampoo/internal/question"
	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

func TestParse(t *testing.T) {
	source := rand.Text()
	branch := rand.Text()
	tree, base := rand.Text(), rand.Text()
	first, second := rand.Text(), rand.Text()
	elsewhere := rand.Text()
	url, older, other := rand.Text(), rand.Text(), rand.Text()
	start := time.Now()
	pr := func(state string, pushed bool, expected []string, runs ...Run) *PullRequest {
		return &PullRequest{State: state, Pushed: pushed, Commits: []string{first, second}, Latest: start, Expected: expected, Runs: runs}
	}
	tests := []struct {
		name        string
		observation Observation
		want        Observed
	}{
		{name: "when Parse with no task source then returns no source", observation: Observation{Source: "", SourceFound: false, Default: true}, want: NoSource{Source: ""}},
		{name: "when Parse with a task file not found then returns no source", observation: Observation{Source: "todo.md", SourceFound: false, Default: true}, want: NoSource{Source: "todo.md"}},
		{name: "when Parse with a task URL then returns starting without looking for a file", observation: Observation{Source: "https://github.example/issues", SourceFound: false, Default: true}, want: Starting{}},
		{name: "when Parse with the default branch then returns starting", observation: Observation{Source: source, SourceFound: true, Branch: branch, Default: true}, want: Starting{}},
		{name: "when Parse with a task branch and a review policy not marked for review then returns ready", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "layout"}}}, want: Settled{State: Ready{Branch: branch}}},
		{name: "when Parse with a task branch and a workflow due for review then returns editing", observation: Observation{Source: source, SourceFound: true, Branch: branch, Standing: budget.Standing{Due: budget.Review{Asked: []string{first}}}}, want: Settled{State: Editing{Branch: branch}}},
		{name: "when Parse with a task branch and more open questions than the limit then returns editing", observation: Observation{Source: source, SourceFound: true, Branch: branch, MaxOpen: 1}, want: Settled{State: Editing{Branch: branch}}},
		{name: "when Parse with a passed task guard then returns ready", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass")}, want: Settled{State: Ready{Branch: branch}}},
		{name: "when Parse with a budget exceeded then returns repairing", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("budget-exceeded")}, want: Settled{State: Repairing{Branch: branch}}},
		{name: "when Parse with repairs beyond their limit then returns handed", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("repair-exceeded")}, want: Settled{State: Handed{Branch: branch}}},
		{name: "when Parse with a task failure then returns editing", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("task-failure")}, want: Settled{State: Editing{Branch: branch}}},
		{name: "when Parse with no judgment of the current tree then returns editing", observation: Observation{Source: source, SourceFound: true, Branch: branch}, want: Settled{State: Editing{Branch: branch}}},
		{name: "when Parse with a passed task guard and policies for review then returns done with them and the requirements", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "layout"}, {ID: "functions", Review: true}}, Requirements: map[string]any{"model": source}, Severities: []review.Severity{{Name: "nit", Fields: []string{"fix"}}}}, want: Settled{State: Done{Branch: branch, Policies: []string{"functions"}, Requirements: map[string]any{"model": source}, Severities: []review.Severity{{Name: "nit", Fields: []string{"fix"}}}}}},
		{name: "when Parse with a review with findings on the current tree then returns editing with them", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}, Convergence: budget.Converging{}}, want: Settled{State: Editing{Branch: branch, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}}},
		{name: "when Parse with a review with findings on an earlier tree then returns done to review again", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Base: base, Record: &Record{Branch: branch, Tree: other, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}}, want: Settled{State: Done{Branch: branch, Policies: []string{"functions"}, Change: Span{From: other, To: tree}, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}}},
		{name: "when Parse with a review with findings on the same tree and earlier commits then returns done to review again", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Head: second, Base: base, Record: &Record{Branch: branch, Tree: tree, Commit: first, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}, Convergence: budget.Converging{}}, want: Settled{State: Done{Branch: branch, Policies: []string{"functions"}, Change: Span{From: tree, To: tree}, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}}},
		{name: "when Parse with a disputed must finding on the same tree and commit then returns done to review again", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Head: first, Base: base, Record: &Record{Branch: branch, Tree: tree, Commit: first, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url, Status: review.Disputed{Reason: review.Dispute(older)}}}}, Convergence: budget.Converging{}}, want: Settled{State: Done{Branch: branch, Policies: []string{"functions"}, Change: Span{From: tree, To: tree}, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url, Status: review.Disputed{Reason: review.Dispute(older)}}}}}},
		{name: "when Parse with a review with findings on the same tree and commit then returns editing with them", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Head: first, Record: &Record{Branch: branch, Tree: tree, Commit: first, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}, Convergence: budget.Converging{}}, want: Settled{State: Editing{Branch: branch, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}}},
		{name: "when Parse with a review without findings on an earlier tree then returns ready", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: other}}, want: Settled{State: Ready{Branch: branch}}},
		{name: "when Parse with findings that diverge then returns repairing their policies once each", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}, review.Must{Policy: "tests", Evidence: url}, review.Must{Policy: "functions", Evidence: older}}}, Convergence: budget.Diverging{}}, want: Settled{State: Repairing{Branch: branch, Policies: []string{"functions", "tests"}}}},
		{name: "when Parse with findings that diverge beyond the repair attempts then returns handed", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}, Convergence: budget.Exhausted{}}, want: Settled{State: Handed{Branch: branch}}},
		{name: "when Parse with a review with an unresolved finding other than must then returns editing with it", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: other, Findings: review.Findings{review.Nit{ID: 1, Fix: url}, review.Imo{ID: 2, Alternative: url, Tradeoff: url, Resolution: review.Resolution("declined")}}}}, want: Settled{State: Editing{Branch: branch, Findings: review.Findings{review.Nit{ID: 1, Fix: url}}}}},
		{name: "when Parse with a review whose findings other than must are resolved on an earlier tree then returns ready", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: other, Findings: review.Findings{review.Task{ID: 1, Title: url, Cases: []string{url}, Resolution: review.Resolution("accepted")}}}}, want: Settled{State: Ready{Branch: branch}}},
		{name: "when Parse with a must finding and an unresolved one on an earlier tree then returns editing with both", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: other, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url}, review.Nit{ID: 2, Fix: url}}}, Convergence: budget.Converging{}}, want: Settled{State: Editing{Branch: branch, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url}, review.Nit{ID: 2, Fix: url}}}}},
		{name: "when Parse with a must finding and the others resolved on an earlier tree then returns done to review again", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Base: base, Record: &Record{Branch: branch, Tree: other, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url}, review.Nit{ID: 2, Fix: url, Resolution: review.Resolution("declined")}}}}, want: Settled{State: Done{Branch: branch, Policies: []string{"functions"}, Change: Span{From: other, To: tree}, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url}, review.Nit{ID: 2, Fix: url, Resolution: review.Resolution("declined")}}}}},
		{name: "when Parse with must findings that diverge beside others then returns repairing the policies of the must findings", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Nit{ID: 1, Fix: url}, review.Must{ID: 2, Policy: "tests", Evidence: url}}}, Convergence: budget.Diverging{}}, want: Settled{State: Repairing{Branch: branch, Policies: []string{"tests"}}}},
		{name: "when Parse with a review of another task then returns done", observation: Observation{Source: source, SourceFound: true, Branch: branch, Tree: tree, Verdict: rule.Outcome("pass"), Policies: []policy.Policy{{ID: "functions", Review: true}}, Base: base, Record: &Record{Branch: other, Tree: tree}}, want: Settled{State: Done{Branch: branch, Policies: []string{"functions"}, Change: Span{From: base, To: tree}}}},
		{name: "when Parse with a passed guard on commits the pull request lacks then returns ready", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", false, nil)}, want: Settled{State: Ready{Branch: branch}}},
		{name: "when Parse with a task failure on an open pull request then returns editing", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("task-failure"), PullRequest: pr("OPEN", true, nil)}, want: Settled{State: Editing{Branch: branch}}},
		{name: "when Parse with a merged pull request then returns merged", observation: Observation{Source: source, SourceFound: true, Branch: branch, PullRequest: pr("MERGED", true, nil)}, want: Settled{State: Merged{Branch: branch, Times: budget.TaskMerged{Lead: budget.Unknown{}, PR: budget.Unknown{}, CI: budget.Unknown{}}}}},
		{name: "when Parse with a closed pull request then returns handed", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("CLOSED", true, nil)}, want: Settled{State: Handed{Branch: branch}}},
		{name: "when Parse with no run of an expected workflow then returns waiting", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}), Now: start.Add(59 * time.Minute), MaxWait: time.Hour}, want: Settled{State: Waiting{Branch: branch, Workflows: []string{"go"}, Until: start.Add(time.Hour)}}},
		{name: "when Parse with no run of an expected workflow for the longest wait then returns stalled since the latest commit", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}), Now: start.Add(time.Hour), MaxWait: time.Hour}, want: Stalled{Branch: branch, Since: start, MaxWait: time.Hour}},
		{name: "when Parse with an expected workflow running then returns waiting", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "go", Commit: second, Status: "in_progress", URL: url, Created: start}), Now: start, MaxWait: time.Hour}, want: Settled{State: Waiting{Branch: branch, Workflows: []string{"go"}, Until: start.Add(time.Hour)}}},
		{name: "when Parse with an expected workflow failed then returns failing with its run", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go", "commit"}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "failure", URL: url, Created: start})}, want: Settled{State: Failing{Branch: branch, Failures: []Failure{{Workflow: "go", URL: url}}}}},
		{name: "when Parse with every expected workflow passed then returns passed", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go", "docs", "lint"}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "success", Created: start}, Run{Workflow: "docs", Commit: second, Status: "completed", Conclusion: "skipped", Created: start}, Run{Workflow: "lint", Commit: second, Status: "completed", Conclusion: "neutral", Created: start})}, want: Passed{Branch: branch, CI: budget.Unknown{}}},
		{name: "when Parse with later runs of the expected workflows then returns passed from the earliest creation of these to their latest update", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), Created: budget.At{Time: start}, PullRequest: &PullRequest{State: "OPEN", Pushed: true, Opened: budget.At{Time: start.Add(time.Second)}, Expected: []string{"go", "docs"}, Commits: []string{first, second}, Runs: []Run{{Workflow: "go", Commit: first, Status: "completed", Conclusion: "success", Created: start, Updated: start.Add(9 * time.Hour)}, {Workflow: "go", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(2 * time.Minute), Updated: start.Add(7 * time.Minute)}, {Workflow: "docs", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(time.Minute), Updated: start.Add(5 * time.Minute)}}}}, want: Passed{Branch: branch, Created: budget.At{Time: start}, Opened: budget.At{Time: start.Add(time.Second)}, CI: budget.Known{Time: 6 * time.Minute}}},
		{name: "when Parse with a first run created earliest and a last one updated latest then returns passed with the time from one to the other", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: &PullRequest{State: "OPEN", Pushed: true, Expected: []string{"go", "docs"}, Commits: []string{second}, Runs: []Run{{Workflow: "go", Commit: second, Status: "completed", Conclusion: "success", Created: start, Updated: start.Add(7 * time.Minute)}, {Workflow: "docs", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(time.Minute), Updated: start.Add(9 * time.Minute)}}}}, want: Passed{Branch: branch, CI: budget.Known{Time: 9 * time.Minute}}},
		{name: "when Parse with runs of a pushed commit that did not execute then returns passed with the time of those before", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "go", Commit: first, Status: "completed", Conclusion: "success", Created: start.Add(0 * time.Minute), Updated: start.Add(3 * time.Minute)}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "action_required", Created: start.Add(2 * time.Minute), Updated: start.Add(2 * time.Minute)})}, want: Passed{Branch: branch, CI: budget.Known{Time: 3 * time.Minute}}},
		{name: "when Parse with a workflow run again on a later commit then returns passed from the run of the other before it", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go", "docs"}, Run{Workflow: "go", Commit: first, Status: "completed", Conclusion: "success", Created: start.Add(1 * time.Minute), Updated: start.Add(3 * time.Minute)}, Run{Workflow: "docs", Commit: first, Status: "completed", Conclusion: "success", Created: start.Add(0 * time.Minute), Updated: start.Add(2 * time.Minute)}, Run{Workflow: "docs", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(4 * time.Minute), Updated: start.Add(6 * time.Minute)})}, want: Passed{Branch: branch, CI: budget.Known{Time: 5 * time.Minute}}},
		{name: "when Parse with runs of a workflow not expected then returns passed without their time", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "nightly", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(0 * time.Minute), Updated: start.Add(9 * time.Minute)}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(2 * time.Minute), Updated: start.Add(4 * time.Minute)})}, want: Passed{Branch: branch, CI: budget.Known{Time: 2 * time.Minute}}},
		{name: "when Parse with no workflow expected then returns passed with no time of CI", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, nil, Run{Workflow: "nightly", Commit: second, Status: "completed", Conclusion: "success", Created: start.Add(0 * time.Minute), Updated: start.Add(9 * time.Minute)})}, want: Passed{Branch: branch, CI: budget.Unknown{}}},
		{name: "when Parse with a pull request merged elsewhere then returns merged with its times but that of CI", observation: Observation{Source: source, SourceFound: true, Branch: branch, Created: budget.At{Time: start}, PullRequest: &PullRequest{State: "MERGED", Opened: budget.At{Time: start.Add(time.Minute)}, Merged: budget.At{Time: start.Add(time.Hour)}, Commits: []string{second}, Runs: []Run{{Workflow: "go", Commit: second, Created: start, Updated: start.Add(time.Minute)}}}}, want: Settled{State: Merged{Branch: branch, Times: budget.TaskMerged{Lead: budget.Known{Time: time.Hour}, PR: budget.Known{Time: 59 * time.Minute}, CI: budget.Unknown{}}}}},
		{name: "when Parse with a run on an earlier commit then returns passed", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "go", Commit: first, Status: "completed", Conclusion: "success", Created: start})}, want: Passed{Branch: branch, CI: budget.Unknown{}}},
		{name: "when Parse with a later run that did not execute then returns passed by the earlier run", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "go", Commit: first, Status: "completed", Conclusion: "success", Created: start}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "action_required", Created: start.Add(time.Minute)})}, want: Passed{Branch: branch, CI: budget.Unknown{}}},
		{name: "when Parse with a failed run before a passed one then returns passed", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "success", URL: other, Created: start.Add(time.Minute)}, Run{Workflow: "go", Commit: first, Status: "completed", Conclusion: "failure", URL: older, Created: start})}, want: Passed{Branch: branch, CI: budget.Unknown{}}},
		{name: "when Parse with one of several expected workflows completed then returns waiting for the others", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go", "docs", "lint"}, Run{Workflow: "go", Commit: second, Status: "completed", Conclusion: "success", Created: start}, Run{Workflow: "docs", Commit: second, Status: "queued", Created: start}), Now: start, MaxWait: time.Minute}, want: Settled{State: Waiting{Branch: branch, Workflows: []string{"docs", "lint"}, Until: start.Add(time.Minute)}}},
		{name: "when Parse with a run on a commit outside the pull request then returns waiting", observation: Observation{Source: source, SourceFound: true, Branch: branch, Verdict: rule.Outcome("pass"), PullRequest: pr("OPEN", true, []string{"go"}, Run{Workflow: "go", Commit: elsewhere, Status: "completed", Conclusion: "success", Created: start}), Now: start, MaxWait: time.Hour}, want: Settled{State: Waiting{Branch: branch, Workflows: []string{"go"}, Until: start.Add(time.Hour)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.observation)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestStart(t *testing.T) {
	source := rand.Text()
	branch := rand.Text()
	first, second := rand.Text(), rand.Text()
	url, other := rand.Text(), rand.Text()
	number := mathrand.Int()
	tests := []struct {
		name        string
		opened      question.Open
		observation Observation
		want        Observed
	}{
		{name: "when Start with the default branch then returns idle with the source", opened: question.Open{}, observation: Observation{Source: source, SourceFound: true, Branch: branch, Default: true, Verdict: rule.Outcome("pass")}, want: Concluding{Then: Settled{State: Idle{Source: source}}}},
		{name: "when Start with the default branch and open questions within the limit then returns idle", opened: question.Open{Questions: []string{url}}, observation: Observation{Source: source, SourceFound: true, Default: true, MaxOpen: 1}, want: Concluding{Then: Settled{State: Idle{Source: source}}}},
		{name: "when Start with the default branch and more open questions than the limit then returns blocked by them", opened: question.Open{Questions: []string{url, other}}, observation: Observation{Source: source, SourceFound: true, Default: true, MaxOpen: 1}, want: Settled{State: Blocked{Questions: []string{url, other}}}},
		{name: "when Start with the default branch and a steady workflow then returns idle with the effect of the latest review", opened: question.Open{}, observation: Observation{Source: source, SourceFound: true, Default: true, Costs: budget.Judged{}, Standing: budget.Standing{Effect: []budget.Comparison{{Measure: other}}, Due: budget.Steady{}}}, want: Concluding{Then: Settled{State: Idle{Source: source, Effect: []budget.Comparison{{Measure: other}}}}}},
		{name: "when Start with the default branch and tasks whose cost is not judged then returns judging them", opened: question.Open{Questions: []string{url}}, observation: Observation{Source: source, SourceFound: true, Default: true, MaxOpen: 1, Costs: budget.Unjudged{Check: second, Costings: []budget.Costing{{Task: first}}}}, want: Judging{Check: second, Costings: []budget.Costing{{Task: first}}, Opened: question.Open{Questions: []string{url}}}},
		{name: "when Start with the default branch and a workflow due for review then returns the reviews judged and reviewing it with the tasks", opened: question.Open{}, observation: Observation{Source: source, SourceFound: true, Default: true, Standing: budget.Standing{Judged: []budget.StatLine{{Of: number}}, Effect: []budget.Comparison{{Measure: other}}, Due: budget.Review{Raised: []budget.Raise{{Count: number}}, Asked: []string{first}, Repaired: []string{second}, Costly: []budget.Costly{{Task: source}}}}}, want: Concluding{Judged: []budget.StatLine{{Of: number}}, Then: DueReview{Raised: []budget.Raise{{Count: number}}, Review: ReviewingWorkflow{Asked: []string{first}, Repaired: []string{second}, Costly: []budget.Costly{{Task: source}}, Effect: []budget.Comparison{{Measure: other}}}}}},
		{name: "when Start with the default branch and failing workflow reviews then returns escalating with what is due", opened: question.Open{}, observation: Observation{Source: source, SourceFound: true, Default: true, Standing: budget.Standing{Due: budget.Escalate{Failed: []budget.FailedReview{{Line: budget.StatLine{Of: number}}}, Asked: []budget.MergedTask{{Task: first}}}}}, want: Concluding{Then: Escalating{Due: budget.Escalate{Failed: []budget.FailedReview{{Line: budget.StatLine{Of: number}}}, Asked: []budget.MergedTask{{Task: first}}}}}},
		{name: "when Start with the default branch and an open escalation then returns blocked by it", opened: question.Open{Workflows: []string{url}}, observation: Observation{Source: source, SourceFound: true, Default: true, Standing: budget.Standing{Due: budget.Review{Asked: []string{first}}}}, want: Settled{State: Blocked{Questions: []string{url}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Start(tt.observation, tt.opened)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDecide(t *testing.T) {
	source := rand.Text()
	branch := rand.Text()
	url := rand.Text()
	workflow := rand.Text()
	tests := []struct {
		name  string
		state State
		want  Action
	}{
		{name: "when Decide with reviewing the workflow then returns reviewing it with the tasks", state: ReviewingWorkflow{Asked: []string{url}, Repaired: []string{branch}, Costly: []budget.Costly{{Task: url}}, Effect: []budget.Comparison{{Measure: source}}}, want: Action{Action: "review-workflow", Asked: []string{url}, Repaired: []string{branch}, Costly: []budget.Costly{{Task: url}}, Effect: []budget.Comparison{{Measure: source}}}},
		{name: "when Decide with idle then returns taking a task from the source", state: Idle{Source: source, Effect: []budget.Comparison{{Measure: url}}}, want: Action{Action: "take-task", Source: source, Effect: []budget.Comparison{{Measure: url}}}},
		{name: "when Decide with blocked then returns waiting for a human with the questions", state: Blocked{Questions: []string{url}}, want: Action{Action: "wait-for-human", Questions: []string{url}}},
		{name: "when Decide with editing then returns going on with the task and its findings", state: Editing{Branch: branch, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}, want: Action{Action: "continue", Branch: branch, Findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}}},
		{name: "when Decide with repairing then returns repairing the harness with the policies", state: Repairing{Branch: branch, Policies: []string{"functions"}}, want: Action{Action: "repair-harness", Branch: branch, Policies: []string{"functions"}}},
		{name: "when Decide with handed then returns handing the task to a human", state: Handed{Branch: branch}, want: Action{Action: "hand-to-human", Branch: branch}},
		{name: "when Decide with ready then returns opening a pull request", state: Ready{Branch: branch}, want: Action{Action: "open-pr", Branch: branch}},
		{name: "when Decide with failing then returns fixing the pull request", state: Failing{Branch: branch, Failures: []Failure{{Workflow: "go", URL: url}}}, want: Action{Action: "fix-pr", Branch: branch, Failures: []Failure{{Workflow: "go", URL: url}}}},
		{name: "when Decide with waiting then returns waiting", state: Waiting{Branch: branch, Workflows: []string{workflow}}, want: Action{Action: "wait", Branch: branch}},
		{name: "when Decide with merged then returns merged", state: Merged{Branch: branch}, want: Action{Action: "merged", Branch: branch}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Decide(tt.state)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDecideReview(t *testing.T) {
	branch, source, url := rand.Text(), rand.Text(), rand.Text()
	from, to := rand.Text(), rand.Text()
	tests := []struct {
		name    string
		state   Done
		want    Action
		prompts []string
		absent  []string
	}{
		{name: "when Decide with done then returns reviewing the change with a prompt naming the change, the policies and how to record", state: Done{Branch: branch, Policies: []string{"functions"}, Requirements: map[string]any{"model": source}, Severities: []review.Severity{{Name: "must", Fields: []string{"policy", "at"}}}, Change: Span{From: from, To: to}}, want: Action{Action: "review", Branch: branch, Policies: []string{"functions"}, Requirements: map[string]any{"model": source}, Severities: []review.Severity{{Name: "must", Fields: []string{"policy", "at"}}}, Change: &Span{From: from, To: to}}, prompts: []string{"git diff " + from + " " + to, "functions", "must (policy, at)", "shampoo review"}, absent: []string{"previous review", "repeats"}},
		{name: "when Decide with done after a review then returns the previous findings in the action and the prompt", state: Done{Branch: branch, Policies: []string{"functions"}, Change: Span{From: from, To: to}, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url}}}, want: Action{Action: "review", Branch: branch, Policies: []string{"functions"}, Change: &Span{From: from, To: to}, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: url}}}, prompts: []string{"previous review", url, `"repeats": <its id>`, "dispute"}},
		{name: "when Decide with done with severities in use then returns a prompt without the others", state: Done{Branch: branch, Severities: []review.Severity{{Name: "nit", Fields: []string{"fix"}}}, Change: Span{From: from, To: to}}, want: Action{Action: "review", Branch: branch, Severities: []review.Severity{{Name: "nit", Fields: []string{"fix"}}}, Change: &Span{From: from, To: to}}, prompts: []string{"nit (fix): wording or layout"}, absent: []string{"another design", "outside what makes the task done"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Decide(tt.state)

			prompt := got.Prompt
			tt.want.Prompt = prompt
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
			for _, text := range tt.prompts {
				if !strings.Contains(prompt, text) {
					t.Errorf("got prompt %q, want it to contain %q", prompt, text)
				}
			}
			for _, text := range tt.absent {
				if strings.Contains(prompt, text) {
					t.Errorf("got prompt %q, want it without %q", prompt, text)
				}
			}
		})
	}
}

func TestReviewed(t *testing.T) {
	branch := rand.Text()
	url := rand.Text()
	tests := []struct {
		name        string
		findings    []review.Finding
		convergence budget.Convergence
		wantOutcome rule.Outcome
		wantOutput  string
	}{
		{name: "when Reviewed with findings that converge then returns pass without output", findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}, convergence: budget.Converging{}, wantOutcome: rule.Outcome("pass"), wantOutput: ""},
		{name: "when Reviewed with findings that diverge then returns exceeded with repairing their policies once each", findings: review.Findings{review.Must{Policy: "functions", Evidence: url}, review.Must{Policy: "tests", Evidence: url}, review.Must{Policy: "functions", Evidence: url}}, convergence: budget.Diverging{}, wantOutcome: rule.Outcome("budget-exceeded"), wantOutput: `{"action":"repair-harness","branch":"` + branch + `","policies":["functions","tests"]}` + "\n"},
		{name: "when Reviewed with findings that diverge beyond the repair attempts then returns handed with handing to a human", findings: review.Findings{review.Must{Policy: "functions", Evidence: url}}, convergence: budget.Exhausted{}, wantOutcome: rule.Outcome("repair-exceeded"), wantOutput: `{"action":"hand-to-human","branch":"` + branch + `"}` + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outcome, output, err := Reviewed(branch, tt.findings, tt.convergence)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if outcome != tt.wantOutcome || output != tt.wantOutput {
				t.Errorf("got %q %q, want %q %q", outcome, output, tt.wantOutcome, tt.wantOutput)
			}
		})
	}
}

func TestSpans(t *testing.T) {
	branch, other, base, reviewed, tree := rand.Text(), rand.Text(), rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name   string
		record *Record
		want   Spans
	}{
		{name: "when Spans with a review of the branch then returns from the base to it, from it to the tree and its findings", record: &Record{Branch: branch, Tree: reviewed, Findings: review.Findings{review.Must{ID: 1, Evidence: tree}}}, want: Spans{Before: Span{From: base, To: reviewed}, Since: Span{From: reviewed, To: tree}, Findings: review.Findings{review.Must{ID: 1, Evidence: tree}}}},
		{name: "when Spans with a review of another branch then returns from the base to the tree without findings", record: &Record{Branch: other, Tree: reviewed, Findings: review.Findings{review.Must{ID: 1, Evidence: tree}}}, want: Spans{Before: Span{From: base, To: base}, Since: Span{From: base, To: tree}}},
		{name: "when Spans with no review then returns from the base to the tree", record: nil, want: Spans{Before: Span{From: base, To: base}, Since: Span{From: base, To: tree}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.record.Spans(branch, base, tree)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDisputed(t *testing.T) {
	branch, other, tree, reason := rand.Text(), rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name    string
		record  *Record
		branch  string
		id      int
		want    Record
		wantErr bool
	}{
		{name: "when Disputed with a must finding then returns the record with it disputed", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree}}}, branch: branch, id: 1, want: Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree, Status: review.Disputed{Reason: review.Dispute(reason)}}, review.Nit{ID: 2, Fix: tree}}}},
		{name: "when Disputed with a must finding disputed already then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree, Status: review.Disputed{Reason: review.Dispute(tree)}}}}, branch: branch, id: 1, wantErr: true},
		{name: "when Disputed with a must finding kept after a dispute then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree, Status: review.Kept{}, Repeats: 2}}}, branch: branch, id: 1, wantErr: true},
		{name: "when Disputed with a must finding repeating one left unfixed then returns the record with it disputed", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree, Repeats: 2}}}, branch: branch, id: 1, want: Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree, Status: review.Disputed{Reason: review.Dispute(reason)}, Repeats: 2}}}},
		{name: "when Disputed with a finding other than must then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree}}}, branch: branch, id: 2, wantErr: true},
		{name: "when Disputed with an id of no finding then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}}}, branch: branch, id: 3, wantErr: true},
		{name: "when Disputed with a review of another branch then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}}}, branch: other, id: 1, wantErr: true},
		{name: "when Disputed with no review then returns an error", record: nil, branch: branch, id: 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.record.Disputed(tt.branch, tt.id, review.Dispute(reason))

			if tt.wantErr != (err != nil) || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestResolved(t *testing.T) {
	branch, other, tree := rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name       string
		record     *Record
		branch     string
		id         int
		resolution review.Resolution
		want       Record
		wantErr    bool
	}{
		{name: "when Resolved with a finding other than must then returns the record with it resolved", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree}}}, branch: branch, id: 2, resolution: review.Resolution("accepted"), want: Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree, Resolution: review.Resolution("accepted")}}}},
		{name: "when Resolved with a must finding then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree}}}, branch: branch, id: 1, resolution: review.Resolution("accepted"), wantErr: true},
		{name: "when Resolved with an id of no finding then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree}}}, branch: branch, id: 3, resolution: review.Resolution("declined"), wantErr: true},
		{name: "when Resolved with a review of another branch then returns an error", record: &Record{Branch: branch, Tree: tree, Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: tree}, review.Nit{ID: 2, Fix: tree}}}, branch: other, id: 2, resolution: review.Resolution("declined"), wantErr: true},
		{name: "when Resolved with no review then returns an error", record: nil, branch: branch, id: 2, resolution: review.Resolution("declined"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.record.Resolved(tt.branch, tt.id, tt.resolution)

			if tt.wantErr != (err != nil) || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseRecord(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    *Record
		wantErr bool
	}{
		{name: "when ParseRecord with no data then returns no record", data: "", want: nil},
		{name: "when ParseRecord with a record then returns it", data: `{"branch": "task-a", "tree": "t1", "findings": [{"id": 1, "severity": "must", "policy": "functions", "evidence": "a wrapper"}]}`, want: &Record{Branch: "task-a", Tree: "t1", Findings: review.Findings{review.Must{ID: 1, Policy: "functions", Evidence: "a wrapper"}}}},
		{name: "when ParseRecord with a record of no branch then returns it with none", data: `{"tree": "t1", "findings": []}`, want: &Record{Tree: "t1", Findings: review.Findings{}}},
		{name: "when ParseRecord with invalid JSON then returns an error", data: `{"tree"`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRecord([]byte(tt.data))

			if tt.wantErr && err == nil {
				t.Errorf("got %#v, want an error", got)
			}
			if !tt.wantErr && (err != nil || !reflect.DeepEqual(got, tt.want)) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}
