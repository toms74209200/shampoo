package budget

import "slices"

type Reason string

const (
	ForAsked    Reason = "asked"
	ForRepaired Reason = "repaired"
	ForCostly   Reason = "costly"
)

type Raise struct {
	For   Reason   `json:"for"`
	Tasks []string `json:"tasks"`
	Count int      `json:"count"`
	Limit int      `json:"limit"`
}

type Outcome struct {
	For     Reason  `json:"for"`
	Verdict Verdict `json:"verdict"`
}

type Raising struct {
	Number int
	At     int
	Raised []Raise
}

//sumtype:decl
type Conclusion interface {
	conclusion()
	Lines() []StatLine
}

type Pending struct{}

type Held struct{ Line StatLine }

type Failed struct{ Line StatLine }

func (Pending) conclusion() {}
func (Held) conclusion()    {}
func (Failed) conclusion()  {}

func (Pending) Lines() []StatLine  { return nil }
func (h Held) Lines() []StatLine   { return []StatLine{h.Line} }
func (f Failed) Lines() []StatLine { return []StatLine{f.Line} }

func Conclude(review Raising, effect []Comparison, later []Raising, window int) Conclusion {
	line := StatLine{Review: "judged", Of: review.Number, Effect: effect}
	pending := false
	for _, raise := range review.Raised {
		measure := map[Reason]string{ForAsked: "questions", ForRepaired: "repairs"}[raise.For]
		measured := slices.IndexFunc(effect, func(c Comparison) bool { return c.Measure == measure })
		again := slices.ContainsFunc(later, func(next Raising) bool {
			return next.At-review.At <= window && slices.ContainsFunc(next.Raised, func(r Raise) bool { return r.For == raise.For })
		})
		passed := slices.ContainsFunc(later, func(next Raising) bool { return next.At-review.At > window })
		var verdict Verdict
		switch {
		case measured >= 0:
			verdict = effect[measured].Verdict
		case again:
			verdict = RaisedAgain
		case passed:
			verdict = NotRaisedAgain
		default:
			pending = true
			continue
		}
		line.Outcomes = append(line.Outcomes, Outcome{For: raise.For, Verdict: verdict})
		line.Failed = line.Failed || !slices.Contains([]Verdict{Improved, NotRaisedAgain}, verdict)
	}
	switch {
	case line.Failed:
		return Failed{Line: line}
	case pending:
		return Pending{}
	}
	return Held{Line: line}
}
