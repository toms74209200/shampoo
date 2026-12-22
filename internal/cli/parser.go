package cli

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/toms74209200/shampoo/internal/next"
	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

var Exits = map[rule.Outcome]int{rule.TaskFailure: 1, rule.WorkflowFailure: 2, rule.Exceeded: 3, rule.Handed: 4}

var ErrUsage = errors.New("usage: shampoo guard <transition> | shampoo hook <transition> | shampoo next [--wait [--timeout <duration>]] | shampoo review [--resolve <id> accepted|declined | --dispute <id>] | shampoo policies [--json] | shampoo ask | shampoo init")

//sumtype:decl
type Command interface{ command() }

type Guard struct{ Transition rule.Transition }

type GuardHook struct{ Transition rule.Transition }

type Next struct{}

type NextWait struct{ Limit next.WaitLimit }

type Review struct{}

type Resolve struct {
	ID         int
	Resolution review.Resolution
}

type Dispute struct{ ID int }

type Policies struct{}

type PoliciesHook struct{}

type Ask struct{}

type Init struct{}

type Help struct{}

type PrintVersion struct{}

func (Guard) command()        {}
func (GuardHook) command()    {}
func (PoliciesHook) command() {}
func (Next) command()         {}
func (NextWait) command()     {}
func (Review) command()       {}
func (Resolve) command()      {}
func (Dispute) command()      {}
func (Policies) command()     {}
func (Ask) command()          {}
func (Init) command()         {}
func (Help) command()         {}
func (PrintVersion) command() {}

func Parse(args []string) (Command, error) {
	commands := map[string]Command{"review": Review{}, "policies": Policies{}, "ask": Ask{}, "init": Init{}, "help": Help{}, "-h": Help{}, "--help": Help{}, "version": PrintVersion{}, "-v": PrintVersion{}, "--version": PrintVersion{}}
	if len(args) == 1 {
		if command, ok := commands[args[0]]; ok {
			return command, nil
		}
	}
	if len(args) > 0 && args[0] == "next" {
		return parseNext(args[1:])
	}
	if len(args) == 4 && args[0] == "review" && args[1] == "--resolve" {
		id, err := strconv.Atoi(args[2])
		if err != nil {
			return nil, fmt.Errorf("shampoo review: finding id %q is not a number", args[2])
		}
		resolution, err := review.ParseResolution(args[3])
		if err != nil {
			return nil, fmt.Errorf("shampoo review: %w", err)
		}
		return Resolve{ID: id, Resolution: resolution}, nil
	}
	if len(args) == 3 && args[0] == "review" && args[1] == "--dispute" {
		id, err := strconv.Atoi(args[2])
		if err != nil {
			return nil, fmt.Errorf("shampoo review: finding id %q is not a number", args[2])
		}
		return Dispute{ID: id}, nil
	}
	if len(args) == 2 && args[0] == "policies" && args[1] == "--json" {
		return PoliciesHook{}, nil
	}
	if len(args) != 2 || (args[0] != "guard" && args[0] != "hook") {
		return nil, ErrUsage
	}
	transition, err := rule.ParseTransition(args[1])
	if err != nil {
		return nil, fmt.Errorf("shampoo %s: %w", args[0], err)
	}
	if transition != rule.Edit && transition != rule.Task {
		return nil, fmt.Errorf("shampoo %s: %s is checked by the repository's CI, not by shampoo", args[0], transition)
	}
	if args[0] == "hook" {
		return GuardHook{Transition: transition}, nil
	}
	return Guard{Transition: transition}, nil
}
