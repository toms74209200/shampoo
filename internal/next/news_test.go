//go:build small

package next

import (
	"crypto/rand"
	"reflect"
	"testing"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
)

func TestParseNews(t *testing.T) {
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
		want  News
	}{
		{name: "when ParseNews with a review to ask then returns it asked", state: Done{Change: Span{To: tree}}, want: Noted{Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: now}}}},
		{name: "when ParseNews with a review to ask of an unnamed tree then returns it asked", state: Done{}, want: Noted{Facts: budget.Facts{budget.ReviewAsked{At: now}}}},
		{name: "when ParseNews with a review asked already then returns nothing", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: before}}}}, state: Done{Change: Span{To: tree}}, want: Nothing{}},
		{name: "when ParseNews with a review asked of an earlier tree then returns it asked", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewAsked{Tree: earlier, At: before}}}}, state: Done{Change: Span{To: tree}}, want: Noted{Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: now}}}},
		{name: "when ParseNews with a review of the same tree recorded then returns another asked", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: before}}}, {Task: task, Transition: "review"}}, state: Done{Change: Span{To: tree}}, want: Noted{Facts: budget.Facts{budget.ReviewAsked{Tree: tree, At: now}}}},
		{name: "when ParseNews with failed runs then returns each not yet known", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.ReviewRecorded{Took: budget.Unknown{}}, budget.RunFailed{Workflow: workflow, URL: older}}}, {Task: other, Facts: budget.Facts{budget.RunFailed{Workflow: workflow, URL: url}}}}, state: Failing{Failures: []Failure{{Workflow: workflow, URL: older}, {Workflow: workflow, URL: url}}}, want: Noted{Facts: budget.Facts{budget.RunFailed{Workflow: workflow, URL: url}}}},
		{name: "when ParseNews with a merged task then returns its times", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.FindingDisputed{ID: 1}}}}, state: Merged{Times: times}, want: Noted{Facts: budget.Facts{times}}},
		{name: "when ParseNews with a merge known already then returns nothing", lines: []budget.Line{{Task: task, Facts: budget.Facts{budget.TaskMerged{Lead: budget.Unknown{}, PR: budget.Unknown{}, CI: budget.Unknown{}}}}}, state: Merged{Times: times}, want: Nothing{}},
		{name: "when ParseNews with a merged task that left the ledger then returns nothing", lines: []budget.Line{{Task: other}}, state: Merged{Times: times}, want: Nothing{}},
		{name: "when ParseNews with a state that observes nothing then returns nothing", lines: []budget.Line{{Task: task}}, state: Waiting{}, want: Nothing{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseNews(tt.lines, task, tt.state, now)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
