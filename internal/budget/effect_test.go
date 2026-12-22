//go:build small

package budget

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestEffect(t *testing.T) {
	names := []string{"questions", "repairs", "attempts", "violations", "findings", "millis", "input-tokens", "cache-creation-tokens", "cache-read-tokens", "output-tokens", "changed", "lead-time", "pr-time", "ci-time", "review-time", "failed-ci", "workflow-failures", "disputes"}
	tests := []struct {
		name   string
		before []float64
		after  []float64
		want   []Comparison
	}{
		{name: "when Effect with values that fell then returns improved", before: slices.Repeat([]float64{1}, 10), after: slices.Repeat([]float64{0}, 10), want: []Comparison{{Before: 1, After: 0, Verdict: Improved{}}}},
		{name: "when Effect with values that rose then returns worse", before: slices.Repeat([]float64{0}, 10), after: slices.Repeat([]float64{1}, 10), want: []Comparison{{Before: 0, After: 1, Verdict: Worse{}}}},
		{name: "when Effect with one value on both sides then returns unchanged", before: slices.Repeat([]float64{1}, 11), after: slices.Repeat([]float64{1}, 10), want: []Comparison{{Before: 1, After: 1, Verdict: Unchanged{}}}},
		{name: "when Effect with a fall just beyond three deviations then returns improved", before: append(slices.Repeat([]float64{1}, 9), make([]float64, 6)...), after: append(slices.Repeat([]float64{1}, 1), make([]float64, 9)...), want: []Comparison{{Before: 0.52, After: 0.07, Verdict: Improved{}}}},
		{name: "when Effect with a fall just within three deviations then returns unchanged", before: append(slices.Repeat([]float64{1}, 8), make([]float64, 5)...), after: append(slices.Repeat([]float64{1}, 1), make([]float64, 9)...), want: []Comparison{{Before: 0.53, After: 0.07, Verdict: Unchanged{}}}},
		{name: "when Effect with more values after than compared then returns that of the first", before: slices.Repeat([]float64{1}, 10), after: append(slices.Repeat([]float64{1}, 10), 0, 0, 0), want: []Comparison{{Before: 1, After: 1, Verdict: Unchanged{}}}},
		{name: "when Effect with too few values before then returns nothing", before: make([]float64, 9), after: make([]float64, 10), want: nil},
		{name: "when Effect with too few values after then returns nothing", before: make([]float64, 10), after: make([]float64, 9), want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range names {
				var before, after []MergedTask
				for _, value := range tt.before {
					before = append(before, MergedTask{Measures: map[string]float64{name: value}})
				}
				for _, value := range tt.after {
					after = append(after, MergedTask{Measures: map[string]float64{name: value}})
				}
				want := slices.Clone(tt.want)
				for i := range want {
					want[i].Measure = name
				}

				got := Effect(before, after)

				if !reflect.DeepEqual(got, want) {
					t.Errorf("got %#v, want %#v", got, want)
				}
			}
		})
	}
}

func TestComparisonMarshal(t *testing.T) {
	tests := []struct {
		name string
		from Comparison
		want string
	}{
		{name: "when Comparison with improved then returns its JSON", from: Comparison{Measure: "a", Before: 2, After: 1.5, Verdict: Improved{}}, want: `{"measure":"a","before":2,"after":1.5,"verdict":"improved"}`},
		{name: "when Comparison with unchanged then returns its JSON", from: Comparison{Measure: "a", Before: 2, After: 2, Verdict: Unchanged{}}, want: `{"measure":"a","before":2,"after":2,"verdict":"unchanged"}`},
		{name: "when Comparison with worse then returns its JSON", from: Comparison{Measure: "a", Before: 0, After: 1, Verdict: Worse{}}, want: `{"measure":"a","before":0,"after":1,"verdict":"worse"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.from)

			if err != nil || string(got) != tt.want {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestComparisonUnmarshalJSON(t *testing.T) {
	var syntax *json.SyntaxError
	tests := []struct {
		name    string
		data    string
		want    Comparison
		wantErr func(error) bool
	}{
		{name: "when UnmarshalJSON with improved then returns it", data: `{"measure":"a","before":2,"after":1.5,"verdict":"improved"}`, want: Comparison{Measure: "a", Before: 2, After: 1.5, Verdict: Improved{}}, wantErr: func(err error) bool { return err == nil }},
		{name: "when UnmarshalJSON with unchanged then returns it", data: `{"verdict":"unchanged"}`, want: Comparison{Verdict: Unchanged{}}, wantErr: func(err error) bool { return err == nil }},
		{name: "when UnmarshalJSON with worse then returns it", data: `{"verdict":"worse"}`, want: Comparison{Verdict: Worse{}}, wantErr: func(err error) bool { return err == nil }},
		{name: "when UnmarshalJSON with an unknown verdict then returns an error naming it", data: `{"verdict":"other"}`, wantErr: func(err error) bool { return err != nil && strings.Contains(err.Error(), `"other"`) }},
		{name: "when UnmarshalJSON with broken data then returns an error of its syntax", data: `{"verdict":`, wantErr: func(err error) bool { return errors.As(err, &syntax) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Comparison

			err := got.UnmarshalJSON([]byte(tt.data))

			if !reflect.DeepEqual(got, tt.want) || !tt.wantErr(err) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}
