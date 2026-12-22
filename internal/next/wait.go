package next

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type WaitScale float64

func ParseWaitScale(value string, set bool) (WaitScale, error) {
	if !set {
		return 1, nil
	}
	scale, err := strconv.ParseFloat(value, 64)
	if err != nil || !(scale > 0) || math.IsInf(scale, 1) {
		return 0, fmt.Errorf("SHAMPOO_WAIT_SCALE is %q, not a positive number", value)
	}
	return WaitScale(scale), nil
}

//sumtype:decl
type WaitLimit interface{ waitLimit() }

type Unlimited struct{}

type Within struct{ Timeout time.Duration }

func (Unlimited) waitLimit() {}
func (Within) waitLimit()    {}

type Pause struct {
	For       time.Duration
	Workflows []string
}

func (p Pause) String() string {
	return "waiting for the expected workflows that have not completed: " + strings.Join(p.Workflows, ", ") + "; checking again in " + p.For.String()
}

type Clock struct {
	Now    func() time.Time
	Jitter func() float64
	Sleep  func(Pause) error
}

type Schedule struct {
	Scale WaitScale
	Limit WaitLimit
}

func (s Schedule) Await(clock Clock, check func() (Action, error)) (Action, error) {
	start := clock.Now()
	for round := 0; ; round++ {
		action, err := check()
		if err != nil {
			return Action{}, err
		}
		if action.Awaited == nil {
			return action, nil
		}
		now := clock.Now()
		nominal := min(30*time.Second<<min(round, 5), 10*time.Minute)
		interval := float64(nominal) * float64(s.Scale) * (1 + clock.Jitter()) / 2
		pause := Pause{For: max(0, time.Duration(min(interval, float64(action.Awaited.Until.Sub(now))))), Workflows: action.Awaited.Workflows}
		switch limit := s.Limit.(type) {
		case Within:
			left := limit.Timeout - now.Sub(start)
			if left <= 0 {
				return action, nil
			}
			pause.For = min(pause.For, left)
		case Unlimited:
		}
		if err := clock.Sleep(pause); err != nil {
			return Action{}, err
		}
	}
}
