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

func parseExit(entries map[string]string, outcomes []Outcome) (Exit, error) {
	exit := Exit{Codes: map[int]Outcome{}}
	for key, value := range entries {
		outcome, least := Outcome(value), 1
		if slices.Contains(humanReviewOutcomes, value) {
			outcome, least = Pass, 0
		} else if !slices.Contains(outcomes, outcome) {
			return Exit{}, fmt.Errorf("%w: exit outcome %q", ErrInvalid, value)
		}
		if key == "other" {
			exit.Other = outcome
			continue
		}
		code, err := strconv.Atoi(key)
		if err != nil || code < least {
			return Exit{}, fmt.Errorf("%w: exit code %q", ErrInvalid, key)
		}
		exit.Codes[code] = outcome
	}
	if exit.Other == "" {
		return Exit{}, fmt.Errorf("%w: exit has no other", ErrInvalid)
	}
	return exit, nil
}
