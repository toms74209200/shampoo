package budget

import "slices"

type Outcome struct {
	For     string `json:"for"`
	Verdict string `json:"verdict"`
}

type Raising struct {
	Number  int
	At      int
	Between int
	Raised  []Raise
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
	pending, failed := false, false
	for _, raise := range review.Raised {
		measured := slices.IndexFunc(effect, func(c Comparison) bool {
			switch raise.For.(type) {
			case ForAsked:
				return c.Measure == "questions"
			case ForRepaired:
				return c.Measure == "repairs"
			case ForCostly:
			}
			return false
		})
		again := slices.ContainsFunc(later, func(next Raising) bool {
			return next.At-review.At <= window && slices.ContainsFunc(next.Raised, func(r Raise) bool { return r.For == raise.For })
		})
		passed := slices.ContainsFunc(later, func(next Raising) bool { return next.At-review.At > window })
		outcome := Outcome{For: raise.For.String()}
		switch {
		case measured >= 0:
			_, improved := effect[measured].Verdict.(Improved)
			failed = failed || !improved
			outcome.Verdict = effect[measured].Verdict.String()
		case again:
			failed = true
			outcome.Verdict = "raised again"
		case passed:
			outcome.Verdict = "not raised again"
		default:
			pending = true
			continue
		}
		line.Outcomes = append(line.Outcomes, outcome)
	}
	switch {
	case failed:
		line.Failed = true
		return Failed{Line: line}
	case pending:
		return Pending{}
	}
	return Held{Line: line}
}
