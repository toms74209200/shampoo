//go:build small

package budget

import (
	"reflect"
	"slices"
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
		{name: "when Effect with values that fell then returns improved", before: slices.Repeat([]float64{1}, 10), after: slices.Repeat([]float64{0}, 10), want: []Comparison{{Before: 1, After: 0, Verdict: "improved"}}},
		{name: "when Effect with values that rose then returns worse", before: slices.Repeat([]float64{0}, 10), after: slices.Repeat([]float64{1}, 10), want: []Comparison{{Before: 0, After: 1, Verdict: "worse"}}},
		{name: "when Effect with one value on both sides then returns unchanged", before: slices.Repeat([]float64{1}, 11), after: slices.Repeat([]float64{1}, 10), want: []Comparison{{Before: 1, After: 1, Verdict: "unchanged"}}},
		{name: "when Effect with a fall just beyond three deviations then returns improved", before: append(slices.Repeat([]float64{1}, 9), make([]float64, 6)...), after: append(slices.Repeat([]float64{1}, 1), make([]float64, 9)...), want: []Comparison{{Before: 0.52, After: 0.07, Verdict: "improved"}}},
		{name: "when Effect with a fall just within three deviations then returns unchanged", before: append(slices.Repeat([]float64{1}, 8), make([]float64, 5)...), after: append(slices.Repeat([]float64{1}, 1), make([]float64, 9)...), want: []Comparison{{Before: 0.53, After: 0.07, Verdict: "unchanged"}}},
		{name: "when Effect with more values after than compared then returns that of the first", before: slices.Repeat([]float64{1}, 10), after: append(slices.Repeat([]float64{1}, 10), 0, 0, 0), want: []Comparison{{Before: 1, After: 1, Verdict: "unchanged"}}},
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
