//go:build small

package budget

import (
	"crypto/rand"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestParseMoment(t *testing.T) {
	tests := []struct {
		name      string
		timestamp string
		want      Moment
	}{
		{name: "when ParseMoment with a timestamp then returns its time", timestamp: "2026-12-22T01:54:02Z", want: At{Time: time.Date(2026, 12, 22, 1, 54, 2, 0, time.UTC)}},
		{name: "when ParseMoment with no timestamp then returns unknown", timestamp: "", want: Unknown{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseMoment(tt.timestamp)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseCreation(t *testing.T) {
	branch := rand.Text()
	tests := []struct {
		name   string
		reflog string
		want   Moment
	}{
		{name: "when ParseCreation with entries after the creation then returns the time of the creation", reflog: branch + "@{300}\tcommit: x\n" + branch + "@{200}\tbranch: Created from HEAD\n", want: At{Time: time.Unix(200, 0)}},
		{name: "when ParseCreation with a branch name holding a brace then returns the time of the creation", reflog: "a{b}@{200}\tbranch: Created from master\n", want: At{Time: time.Unix(200, 0)}},
		{name: "when ParseCreation with an oldest entry other than the creation then returns unknown", reflog: branch + "@{300}\tcommit: x\n", want: Unknown{}},
		{name: "when ParseCreation with no reflog then returns unknown", reflog: "", want: Unknown{}},
		{name: "when ParseCreation with an entry without a time then returns unknown", reflog: branch + "@{0 seconds ago}\tbranch: Created from HEAD\n", want: Unknown{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCreation([]byte(tt.reflog))

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestElapsed(t *testing.T) {
	began := time.Now()
	tests := []struct {
		name string
		from Moment
		to   Moment
		want Took
	}{
		{name: "when Elapsed with two moments then returns the time between them", from: At{Time: began}, to: At{Time: began.Add(time.Minute)}, want: Known{Time: time.Minute}},
		{name: "when Elapsed with the same moment then returns no time as known", from: At{Time: began}, to: At{Time: began}, want: Known{Time: 0}},
		{name: "when Elapsed with an end before the beginning then returns unknown", from: At{Time: began}, to: At{Time: began.Add(-time.Second)}, want: Unknown{}},
		{name: "when Elapsed with an unknown beginning then returns unknown", from: Unknown{}, to: At{Time: began}, want: Unknown{}},
		{name: "when Elapsed with an unknown end after the zero time then returns unknown", from: At{}, to: Unknown{}, want: Unknown{}},
		{name: "when Elapsed with an unknown end then returns unknown", from: At{Time: began}, to: Unknown{}, want: Unknown{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Elapsed(tt.from, tt.to)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTookMarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		took Took
		want string
	}{
		{name: "when MarshalJSON with a known time then returns its whole minutes", took: Known{Time: 119 * time.Second}, want: `{"lead-time":1}`},
		{name: "when MarshalJSON with a known time under a minute then returns zero", took: Known{Time: time.Second}, want: `{"lead-time":0}`},
		{name: "when MarshalJSON with an unknown time then returns no field", took: Unknown{}, want: `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(Telemetry{LeadTime: tt.took})

			if err != nil || string(got) != tt.want {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}
