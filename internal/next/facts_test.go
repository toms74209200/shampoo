//go:build small

package next

import (
	"crypto/rand"
	"reflect"
	"testing"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
)

func TestFacts(t *testing.T) {
	task, other := rand.Text(), rand.Text()
	tree, earlier := rand.Text(), rand.Text()
	workflow, url, older := rand.Text(), rand.Text(), rand.Text()
	now := time.Now()
	before := now.Add(-time.Hour)
	times := budget.TaskMerged{Lead: budget.Known{Time: time.Hour}, PR: budget.Unknown{}, CI: budget.Unknown{}}
	tests := []struct {
		name  string
		lines []budget.Line
		state State
		want  budget.Facts
	}{
		{name: "when Facts with a review to ask then returns it asked", state: Done{Change: Span{To: tree}}, want: budget.Facts{budget.ReviewAsked{Tree: tree, At: now}}},
		{name: "when Facts with a review to ask of an unnamed tree then returns it asked", state: Done{}, want: budget.Facts{budget.ReviewAsked{At: now}}},
		{name: "when Facts with a review asked already then returns none", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: before}}}}, state: Done{Change: Span{To: tree}}, want: nil},
		{name: "when Facts with a review asked of an earlier tree then returns it asked", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewAsked{Tree: earlier, At: before}}}}, state: Done{Change: Span{To: tree}}, want: budget.Facts{budget.ReviewAsked{Tree: tree, At: now}}},
		{name: "when Facts with a review of the same tree recorded then returns another asked", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: before}}}, {Task: task, Transition: "review"}}, state: Done{Change: Span{To: tree}}, want: budget.Facts{budget.ReviewAsked{Tree: tree, At: now}}},
		{name: "when Facts with failed runs then returns each not yet known", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewRecorded{Took: budget.Unknown{}}, budget.RunFailed{Workflow: workflow, URL: older}}}, {Task: other, Facts: budget.Facts{budget.RunFailed{Workflow: workflow, URL: url}}}}, state: Failing{Failures: []Failure{{Workflow: workflow, URL: older}, {Workflow: workflow, URL: url}}}, want: budget.Facts{budget.RunFailed{Workflow: workflow, URL: url}}},
		{name: "when Facts with a merged task then returns its times", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.FindingDisputed{ID: 1}}}}, state: Merged{Times: times}, want: budget.Facts{times}},
		{name: "when Facts with a merge known already then returns none", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.TaskMerged{Lead: budget.Unknown{}, PR: budget.Unknown{}, CI: budget.Unknown{}}}}}, state: Merged{Times: times}, want: nil},
		{name: "when Facts with a merged task that left the ledger then returns none", lines: []budget.Line{{Task: other}}, state: Merged{Times: times}, want: nil},
		{name: "when Facts with a state that observes nothing then returns none", lines: []budget.Line{{Task: task}}, state: Waiting{}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Facts(tt.lines, task, tt.state, now)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestMerge(t *testing.T) {
	branch := rand.Text()
	at := time.Now()
	tests := []struct {
		name   string
		passed Passed
		want   budget.TaskMerged
	}{
		{name: "when Merge with known moments then returns the times until it", passed: Passed{Branch: branch, Created: budget.At{Time: at.Add(-time.Hour)}, Opened: budget.At{Time: at.Add(-time.Minute)}, CI: budget.Known{Time: time.Second}}, want: budget.TaskMerged{Lead: budget.Known{Time: time.Hour}, PR: budget.Known{Time: time.Minute}, CI: budget.Known{Time: time.Second}}},
		{name: "when Merge with an unknown creation then returns no lead time", passed: Passed{Branch: branch, Created: budget.Unknown{}, Opened: budget.At{Time: at.Add(-time.Minute)}, CI: budget.Unknown{}}, want: budget.TaskMerged{Lead: budget.Unknown{}, PR: budget.Known{Time: time.Minute}, CI: budget.Unknown{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.passed.Merge(at)

			if want := (Merged{Branch: branch, Times: tt.want}); got != want {
				t.Errorf("got %#v, want %#v", got, want)
			}
		})
	}
}
