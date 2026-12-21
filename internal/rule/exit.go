package rule

import (
	"fmt"
	"slices"
	"strconv"
)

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

//sumtype:decl
type parsedExit interface{ parsedExit() }

type Exit struct {
	Codes map[int]Outcome
	Other Outcome
}

type humanReviewExit struct{}

func (Exit) parsedExit()            {}
func (humanReviewExit) parsedExit() {}

func (e Exit) Outcome(code int) Outcome {
	if code == 0 {
		return Pass
	}
	if outcome, ok := e.Codes[code]; ok {
		return outcome
	}
	return e.Other
}

func parseExit(entries map[string]string, outcomes []Outcome) (parsedExit, error) {
	exit := Exit{Codes: map[int]Outcome{}}
	humanReview, failure := false, false
	for key, value := range entries {
		outcome, least := Outcome(value), 1
		if slices.Contains(humanReviewOutcomes, value) {
			outcome, least, humanReview = Pass, 0, true
		} else if !slices.Contains(outcomes, outcome) {
			return nil, fmt.Errorf("%w: exit outcome %q", ErrInvalid, value)
		}
		failure = failure || outcome == TaskFailure || outcome == Budget
		if key == "other" {
			exit.Other = outcome
			continue
		}
		code, err := strconv.Atoi(key)
		if err != nil || code < least {
			return nil, fmt.Errorf("%w: exit code %q", ErrInvalid, key)
		}
		exit.Codes[code] = outcome
	}
	if exit.Other == "" {
		return nil, fmt.Errorf("%w: exit has no other", ErrInvalid)
	}
	if humanReview && !failure {
		return humanReviewExit{}, nil
	}
	return exit, nil
}
