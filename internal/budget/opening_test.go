//go:build small

package budget

import (
	"reflect"
	"testing"
)

func TestOpen(t *testing.T) {
	tests := []struct {
		name      string
		announced string
		branch    string
		want      Opening
	}{
		{name: "when Open with a branch not known when the review was announced then returns the line of its kind", announced: `{"kind":"workflow","known":["main","task-a"]}`, branch: "fix-policies", want: Opened{Line: Line{Task: "fix-policies", Transition: "open", Kind: "workflow"}}},
		{name: "when Open with a branch known when the review was announced then returns unopened", announced: `{"kind":"workflow","known":["main","task-a"]}`, branch: "task-a", want: Unopened{}},
		{name: "when Open with no branch checked out then returns unopened", announced: `{"kind":"workflow","known":["main"]}`, branch: "HEAD", want: Unopened{}},
		{name: "when Open with nothing announced then returns unopened", announced: "", branch: "task-a", want: Unopened{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Open([]byte(tt.announced), tt.branch)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
