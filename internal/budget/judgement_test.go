//go:build small

package budget

import (
	mathrand "math/rand/v2"
	"reflect"
	"testing"
)

func TestConclude(t *testing.T) {
	number, at := mathrand.Int(), mathrand.IntN(mathrand.Int())
	tests := []struct {
		name   string
		raised []Raise
		effect []Comparison
		later  []Raising
		window int
		want   Conclusion
	}{
		{name: "when Conclude with what it was raised for improved then returns held", raised: []Raise{{For: "asked"}}, effect: []Comparison{{Measure: "repairs", Verdict: "worse"}, {Measure: "questions", Verdict: "improved"}}, later: []Raising{{At: at + 10, Raised: []Raise{{For: "asked"}}}}, window: 20, want: Held{Line: StatLine{Review: "judged", Of: number, Outcomes: []Outcome{{For: "asked", Verdict: "improved"}}, Effect: []Comparison{{Measure: "repairs", Verdict: "worse"}, {Measure: "questions", Verdict: "improved"}}}}},
		{name: "when Conclude with repairs unchanged then returns failed", raised: []Raise{{For: "repaired"}}, effect: []Comparison{{Measure: "questions", Verdict: "improved"}, {Measure: "repairs", Verdict: "unchanged"}}, later: []Raising{{At: at + 10}}, window: 20, want: Failed{Line: StatLine{Review: "judged", Of: number, Failed: true, Outcomes: []Outcome{{For: "repaired", Verdict: "unchanged"}}, Effect: []Comparison{{Measure: "questions", Verdict: "improved"}, {Measure: "repairs", Verdict: "unchanged"}}}}},
		{name: "when Conclude with one of two reasons worse then returns failed", raised: []Raise{{For: "asked"}, {For: "repaired"}}, effect: []Comparison{{Measure: "questions", Verdict: "worse"}, {Measure: "repairs", Verdict: "improved"}}, later: []Raising{{At: at + 10}}, window: 20, want: Failed{Line: StatLine{Review: "judged", Of: number, Failed: true, Outcomes: []Outcome{{For: "asked", Verdict: "worse"}, {For: "repaired", Verdict: "improved"}}, Effect: []Comparison{{Measure: "questions", Verdict: "worse"}, {Measure: "repairs", Verdict: "improved"}}}}},
		{name: "when Conclude with the same raised again at the end of the window then returns failed", raised: []Raise{{For: "costly"}}, later: []Raising{{At: at + 1, Raised: []Raise{{For: "asked"}}}, {At: at + 20, Raised: []Raise{{For: "asked"}, {For: "costly"}}}}, window: 20, want: Failed{Line: StatLine{Review: "judged", Of: number, Failed: true, Outcomes: []Outcome{{For: "costly", Verdict: "raised again"}}}}},
		{name: "when Conclude with the same raised again after the window then returns held", raised: []Raise{{For: "costly"}}, later: []Raising{{At: at + 21, Raised: []Raise{{For: "costly"}}}}, window: 20, want: Held{Line: StatLine{Review: "judged", Of: number, Outcomes: []Outcome{{For: "costly", Verdict: "not raised again"}}}}},
		{name: "when Conclude with something else raised within the window then returns pending", raised: []Raise{{For: "asked"}}, later: []Raising{{At: at + 20, Raised: []Raise{{For: "costly"}}}}, window: 20, want: Pending{}},
		{name: "when Conclude with one reason improved and the other not told yet then returns pending", raised: []Raise{{For: "asked"}, {For: "costly"}}, effect: []Comparison{{Measure: "questions", Verdict: "improved"}}, later: []Raising{{At: at + 10}}, window: 20, want: Pending{}},
		{name: "when Conclude with one reason not told yet and the other raised again then returns failed", raised: []Raise{{For: "asked"}, {For: "costly"}}, later: []Raising{{At: at + 3, Raised: []Raise{{For: "costly"}}}}, window: 20, want: Failed{Line: StatLine{Review: "judged", Of: number, Failed: true, Outcomes: []Outcome{{For: "costly", Verdict: "raised again"}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Conclude(Raising{Number: number, At: at, Raised: tt.raised}, tt.effect, tt.later, tt.window)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
