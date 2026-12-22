//go:build small

package next

import "testing"

func TestFindPullRequest(t *testing.T) {
	tests := []struct {
		name    string
		listed  string
		want    Found
		wantErr bool
	}{
		{name: "when FindPullRequest with no pull request then returns none", listed: `[]`, want: Unopened{}},
		{name: "when FindPullRequest with an open one then returns it", listed: `[{"number": 7, "state": "OPEN", "isCrossRepository": false}]`, want: Opened{Number: 7}},
		{name: "when FindPullRequest with an open one older than others then returns the open one", listed: `[{"number": 9, "state": "CLOSED"}, {"number": 8, "state": "MERGED"}, {"number": 7, "state": "OPEN"}]`, want: Opened{Number: 7}},
		{name: "when FindPullRequest with several open ones then returns the latest", listed: `[{"number": 9, "state": "OPEN"}, {"number": 8, "state": "OPEN"}]`, want: Opened{Number: 9}},
		{name: "when FindPullRequest with none open then returns the latest", listed: `[{"number": 9, "state": "MERGED"}, {"number": 8, "state": "CLOSED"}]`, want: Opened{Number: 9}},
		{name: "when FindPullRequest with a latest one from a fork then returns the latest of the repository", listed: `[{"number": 9, "state": "OPEN", "isCrossRepository": true}, {"number": 8, "state": "CLOSED"}]`, want: Opened{Number: 8}},
		{name: "when FindPullRequest with only ones from forks then returns none", listed: `[{"number": 9, "state": "OPEN", "isCrossRepository": true}, {"number": 8, "state": "CLOSED", "isCrossRepository": true}]`, want: Unopened{}},
		{name: "when FindPullRequest with no list then returns an error", listed: ``, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FindPullRequest([]byte(tt.listed))

			if tt.wantErr != (err != nil) || got != tt.want {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}
