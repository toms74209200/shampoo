package judgment

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/toms74209200/shampoo/internal/budget"
	"github.com/toms74209200/shampoo/internal/rule"
	"github.com/toms74209200/shampoo/internal/settings"
)

type Result struct {
	Code   int
	Output []byte
	Millis int64
}

type World struct {
	Run    func(command string) (Result, error)
	Remove func(path string) error
	Read   func(path string) ([]byte, error)
	Append func(line budget.Line) error
	Pass   func() error
}

type Session struct {
	Run        string
	Task       string
	Transition rule.Transition
	Selected   []rule.Checked
	Order      []rule.Check
	Lines      []budget.Line
	Options    settings.Settings
}

//sumtype:decl
type Failure interface{ failure() }

type Charged struct {
	Check string
}

type Uncharged struct {
	Check   string
	Command string
	Code    int
}

func (Charged) failure()   {}
func (Uncharged) failure() {}

//sumtype:decl
type Step interface{ step() }

type Runs struct{}

type SkippedOnly struct {
	Causes []Failure
}

type SkippedFailing struct {
	Causes  []Failure
	Cause   Uncharged
	Outcome rule.Outcome
}

func (Runs) step()           {}
func (SkippedOnly) step()    {}
func (SkippedFailing) step() {}

func parseStep(check rule.Check, failed map[string][]Failure) (Step, string) {
	var causes []Failure
	var uncharged []Uncharged
	report := ""
	for _, need := range check.Needs {
		for _, cause := range failed[need] {
			if slices.Contains(causes, cause) {
				continue
			}
			causes = append(causes, cause)
			var name string
			switch cause := cause.(type) {
			case Charged:
				name = cause.Check
			case Uncharged:
				name = cause.Check
				uncharged = append(uncharged, cause)
			}
			report += fmt.Sprintf("check %s is skipped: check %s failed\n", check.ID, name)
		}
	}
	if len(causes) == 0 {
		return Runs{}, report
	}
	if len(uncharged) < len(causes) {
		return SkippedOnly{Causes: causes}, report
	}
	if misbehaved := slices.IndexFunc(uncharged, func(cause Uncharged) bool { return cause.Code != 1 }); misbehaved >= 0 {
		return SkippedFailing{Causes: causes, Cause: uncharged[misbehaved], Outcome: rule.WorkflowFailure}, report
	}
	return SkippedFailing{Causes: causes, Cause: uncharged[0], Outcome: rule.TaskFailure}, report
}

func Judge(s Session, w World) (rule.Outcome, string, error) {
	lines := s.Lines
	var outcomes []rule.Outcome
	report := ""
	failures := budget.Limits{Budget: s.Options.FailureBudget, Stop: s.Options.FailureStop}
	time := budget.Limits{Budget: s.Options.TimeBudget, Stop: s.Options.TimeStop}
	failed := map[string][]Failure{}
	for _, check := range s.Order {
		var judged []rule.Checked
		for _, checked := range s.Selected {
			if checked.Check == check.ID {
				judged = append(judged, checked)
			}
		}
		exceeded := false
		next, skips := parseStep(check, failed)
		report += skips
		switch step := next.(type) {
		case SkippedOnly:
			failed[check.ID] = step.Causes
		case SkippedFailing:
			failed[check.ID] = step.Causes
			detail := fmt.Sprintf("check %s: %s exited %d\n", step.Cause.Check, step.Cause.Command, step.Cause.Code)
			for _, checked := range judged {
				line := budget.Line{Run: s.Run, Task: s.Task, Transition: string(s.Transition), Rule: checked.ID, Check: check.ID, Outcome: step.Outcome, Skipped: true}
				if err := w.Append(line); err != nil {
					return rule.WorkflowFailure, report, err
				}
				lines = append(lines, line)
				outcomes = append(outcomes, step.Outcome)
				charge := budget.ChargeRule(lines, checked, s.Transition, step.Outcome, nil, failures)
				report += fmt.Sprintf("%s: %s\n%s, %s%s", checked.ID, checked.Statement, step.Outcome, detail, charge.Report)
				exceeded = exceeded || charge.Exceeded
			}
		case Runs:
			for _, checked := range judged {
				if checked.Exceptions == nil {
					continue
				}
				if err := w.Remove(checked.Exceptions.File); err != nil {
					return rule.WorkflowFailure, report, err
				}
			}
			result, err := w.Run(check.Command)
			if err != nil {
				return rule.WorkflowFailure, report, fmt.Errorf("check %s: %w", check.ID, err)
			}
			var exits, given []rule.Outcome
			for _, checked := range judged {
				var outcome rule.Outcome
				var detail string
				switch judge := checked.Judge.(type) {
				case rule.ByExit:
					outcome = judge.Exit.Outcome(result.Code)
					detail = fmt.Sprintf("check %s: %s exited %d\n", check.ID, check.Command, result.Code)
					exits = append(exits, outcome)
				case rule.ByCommand:
					judgment, err := w.Run(judge.Command)
					if err != nil {
						return rule.WorkflowFailure, report, fmt.Errorf("%s: judge: %w", checked.ID, err)
					}
					outcome = judge.Exit.Outcome(judgment.Code)
					detail = fmt.Sprintf("judge: %s exited %d\n%s", judge.Command, judgment.Code, judgment.Output)
				}
				var exceptions *int
				if checked.Exceptions != nil {
					data, err := w.Read(checked.Exceptions.File)
					count := len(strings.FieldsFunc(string(data), func(r rune) bool { return r == '\n' }))
					exceptions = &count
					if err != nil {
						outcome = rule.WorkflowFailure
						detail = fmt.Sprintf("check %s did not write its exceptions to %s: %v\n", check.ID, checked.Exceptions.File, err)
						exceptions = nil
					}
				}
				line := budget.Line{Run: s.Run, Task: s.Task, Transition: string(s.Transition), Rule: checked.ID, Check: check.ID, Outcome: outcome, Millis: result.Millis, Exceptions: exceptions}
				if err := w.Append(line); err != nil {
					return rule.WorkflowFailure, report, err
				}
				lines = append(lines, line)
				if outcome != rule.Pass {
					report += fmt.Sprintf("%s: %s\n%s, %s", checked.ID, checked.Statement, outcome, detail)
				}
				given = append(given, outcome)
				outcomes = append(outcomes, outcome)
				charge := budget.ChargeRule(lines, checked, s.Transition, outcome, exceptions, failures)
				report += charge.Report
				exceeded = exceeded || charge.Exceeded
			}
			charge := budget.ChargeTime(lines, check, s.Options.MaxSeconds[string(check.Size)], time)
			report += charge.Report
			exceeded = exceeded || charge.Exceeded
			if slices.ContainsFunc(exits, func(outcome rule.Outcome) bool { return outcome != rule.Pass }) {
				report += fmt.Sprintf("output of check %s:\n%s", check.ID, result.Output)
			}
			if len(exits) == 0 && result.Code != 0 && slices.ContainsFunc(s.Order, func(other rule.Check) bool { return slices.Contains(other.Needs, check.ID) }) {
				report += fmt.Sprintf("check %s: %s exited %d\noutput of check %s:\n%s", check.ID, check.Command, result.Code, check.ID, result.Output)
			}
			switch {
			case slices.Contains(exits, rule.TaskFailure), slices.Contains(exits, rule.WorkflowFailure):
				failed[check.ID] = []Failure{Charged{Check: check.ID}}
			case len(exits) > 0, result.Code == 0:
			case slices.Contains(given, rule.TaskFailure), slices.Contains(given, rule.WorkflowFailure):
				failed[check.ID] = []Failure{Charged{Check: check.ID}}
			default:
				failed[check.ID] = []Failure{Uncharged{Check: check.ID, Command: check.Command, Code: result.Code}}
			}
		}
		if !exceeded {
			continue
		}
		repair := budget.Line{Run: s.Run, Task: s.Task, Transition: string(s.Transition), Outcome: rule.Exceeded}
		if err := w.Append(repair); err != nil {
			return rule.WorkflowFailure, report, err
		}
		lines = append(lines, repair)
		report += "repair the harness: find whether the work or the check causes the repeated violations, before going on with the task\n"
		if repairs := budget.Repairs(lines, s.Task); repairs > s.Options.RepairAttempts {
			report += fmt.Sprintf("failed repairs in %s exceed their limit of %d: hand the task to a human\n", s.Task, s.Options.RepairAttempts)
			return rule.Handed, report, nil
		}
		return rule.Exceeded, report, nil
	}
	verdict := rule.Pass
	switch {
	case slices.Contains(outcomes, rule.WorkflowFailure):
		verdict = rule.WorkflowFailure
	case slices.Contains(outcomes, rule.TaskFailure):
		verdict = rule.TaskFailure
	}
	if verdict == rule.Pass {
		if err := w.Pass(); err != nil {
			return rule.WorkflowFailure, report, err
		}
	}
	return verdict, report, nil
}

type Attempt struct {
	Tree    string       `json:"tree"`
	Verdict rule.Outcome `json:"verdict"`
	Report  string       `json:"report"`
}

//sumtype:decl
type Earlier interface{ earlier() }

type Cached struct {
	Verdict rule.Outcome
	Report  string
}

type Fresh struct{}

func (Cached) earlier() {}
func (Fresh) earlier()  {}

func ParseAttempt(data []byte, tree string) Earlier {
	var last Attempt
	if err := json.Unmarshal(data, &last); err != nil || last.Tree != tree {
		return Fresh{}
	}
	return Cached{Verdict: last.Verdict, Report: last.Report}
}
