//go:build small

package budget

import (
	"crypto/rand"
	"reflect"
	"testing"
)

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
