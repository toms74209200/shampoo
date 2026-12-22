//go:build small

package budget

import (
	"crypto/rand"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/toms74209200/shampoo/internal/review"
)

func TestFactsJSON(t *testing.T) {
	first, second := rand.Text(), rand.Text()
	at := time.Now().UTC().Truncate(time.Second)
	tests := []struct {
		name  string
		facts Facts
	}{
		{name: "when Facts with an asked review then returns it read as written", facts: Facts{ReviewAsked{Tree: first, At: at}}},
		{name: "when Facts with a recorded review then returns it read as written", facts: Facts{ReviewRecorded{Took: Known{Time: 1500 * time.Millisecond}, Found: []Found{{ID: 1, Severity: "must", Policy: first, Repeats: 2}, {ID: 2, Severity: "nit"}}}}},
		{name: "when Facts with a review of an unknown time then returns it unknown", facts: Facts{ReviewRecorded{Took: Unknown{}}}},
		{name: "when Facts with a review of no time then returns it known", facts: Facts{ReviewRecorded{Took: Known{Time: 0}}}},
		{name: "when Facts with a settled and a disputed finding then returns them read as written", facts: Facts{FindingResolved{ID: 3, Resolution: review.Resolution("declined")}, FindingDisputed{ID: 4}}},
		{name: "when Facts with a failed run then returns it read as written", facts: Facts{RunFailed{Workflow: first, URL: second}}},
		{name: "when Facts with a merged task then returns its times apart", facts: Facts{TaskMerged{Lead: Known{Time: time.Hour}, PR: Known{Time: time.Minute}, CI: Known{Time: time.Second}}}},
		{name: "when Facts with a merged task of unknown times then returns them unknown", facts: Facts{TaskMerged{Lead: Unknown{}, PR: Unknown{}, CI: Unknown{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Facts

			encoded, err := json.Marshal(tt.facts)
			if err != nil {
				t.Fatal(err)
			}
			err = json.Unmarshal(encoded, &got)

			if err != nil || !reflect.DeepEqual(got, tt.facts) {
				t.Errorf("got %#v, %v from %s, want %#v", got, err, encoded, tt.facts)
			}
		})
	}
}

func TestFactsUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    Facts
		wantErr bool
	}{
		{name: "when UnmarshalJSON with a fact of another version then returns the facts beside it", data: `[{"fact": "seen-later"}, {"fact": "finding-disputed", "id": 1}]`, want: Facts{FindingDisputed{ID: 1}}},
		{name: "when UnmarshalJSON with an asked review without its time then returns no fact", data: `[{"fact": "review-asked", "tree": "t"}]`, want: nil},
		{name: "when UnmarshalJSON with something other than a list then returns an error", data: `{}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Facts

			err := json.Unmarshal([]byte(tt.data), &got)

			if tt.wantErr != (err != nil) || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseAsking(t *testing.T) {
	task, other := rand.Text(), rand.Text()
	first, second := rand.Text(), rand.Text()
	at := time.Now()
	tests := []struct {
		name  string
		lines []Line
		want  Asking
	}{
		{name: "when ParseAsking with a review asked then returns it", lines: []Line{{Task: task, Facts: Facts{ReviewAsked{Tree: first, At: at}}}}, want: Asked{Tree: first, At: at}},
		{name: "when ParseAsking with a review asked of another change then returns the latest", lines: []Line{{Task: task, Facts: Facts{ReviewAsked{Tree: first, At: at}}}, {Task: task, Facts: Facts{ReviewAsked{Tree: second, At: at.Add(time.Hour)}}}}, want: Asked{Tree: second, At: at.Add(time.Hour)}},
		{name: "when ParseAsking with a review recorded after it was asked then returns unasked", lines: []Line{{Task: task, Facts: Facts{ReviewAsked{Tree: first, At: at}}}, {Task: task, Transition: "review"}}, want: Unasked{}},
		{name: "when ParseAsking with a review of another task then returns unasked", lines: []Line{{Task: other, Facts: Facts{ReviewAsked{Tree: first, At: at}}}}, want: Unasked{}},
		{name: "when ParseAsking with other lines after it was asked then returns it", lines: []Line{{Task: task, Facts: Facts{ReviewAsked{Tree: first, At: at}}}, {Task: other, Transition: "review"}, {Task: task, Transition: "task", Facts: Facts{FindingDisputed{ID: 1}}}}, want: Asked{Tree: first, At: at}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseAsking(tt.lines, task)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
