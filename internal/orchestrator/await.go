package orchestrator

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"

	"github.com/toms74209200/shampoo/internal/next"
)

func Await(dir string, limit next.WaitLimit, progress io.Writer) (next.Action, error) {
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
	return next.Schedule{Scale: scale, Limit: limit}.Await(clock, func() (next.Action, error) { return Next(dir) })
}
