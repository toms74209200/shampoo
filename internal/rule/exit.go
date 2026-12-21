package rule

type Outcome string

const (
	Pass            Outcome = "pass"
	TaskFailure     Outcome = "task-failure"
	WorkflowFailure Outcome = "workflow-failure"
	Budget          Outcome = "budget"
	Exceeded        Outcome = "budget-exceeded"
	Handed          Outcome = "repair-exceeded"
	Finding         Outcome = "finding"
	Question        Outcome = "question"
)

var humanReviewOutcomes = []string{"applies", "not-applies"}

type Exit struct {
	Codes map[int]Outcome
	Other Outcome
}

func (e Exit) Outcome(code int) Outcome {
	if code == 0 {
		return Pass
	}
	if outcome, ok := e.Codes[code]; ok {
		return outcome
	}
	return e.Other
}
