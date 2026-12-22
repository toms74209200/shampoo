package orchestrator

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"

	"github.com/toms74209200/shampoo/internal/next"
)

func Next(dir string, asking next.Asking, progress io.Writer) (next.Action, error) {
	var state next.State
	switch a := asking.(type) {
	case next.Once:
		settled, err := settle(dir)
		if err != nil {
			return next.Action{}, err
		}
		state = settled
	case next.Repeatedly:
		value, set := os.LookupEnv("SHAMPOO_WAIT_SCALE")
		scale, err := next.ParseWaitScale(value, set)
		if err != nil {
			return next.Action{}, err
		}
		clock := next.Clock{Now: time.Now, Jitter: rand.Float64, Sleep: func(pause next.Pause) error {
			if _, err := fmt.Fprintln(progress, pause); err != nil {
				return err
			}
			time.Sleep(pause.For)
			return nil
		}}
		settled, err := next.Schedule{Scale: scale, Limit: a.Limit}.Await(clock, func() (next.State, error) { return settle(dir) })
		if err != nil {
			return next.Action{}, err
		}
		state = settled
	}
	return next.Decide(state), nil
}
