package cli

import (
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/toms74209200/shampoo/internal/next"
)

const nextUsage = "usage: shampoo next [--wait [--timeout <duration>]]"

func parseNext(args []string) (Command, error) {
	flags := flag.NewFlagSet("shampoo next", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	wait := flags.Bool("wait", false, "")
	var limit next.WaitLimit = next.Unlimited{}
	flags.Func("timeout", "", func(value string) error {
		timeout, err := time.ParseDuration(value)
		if err != nil {
			return err
		}
		if timeout <= 0 {
			return fmt.Errorf("%s is not longer than zero", value)
		}
		limit = next.Within{Timeout: timeout}
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("%s: %w", nextUsage, err)
	}
	if flags.NArg() > 0 {
		return nil, fmt.Errorf("%s: unexpected argument %q", nextUsage, flags.Arg(0))
	}
	if *wait {
		return Next{Asking: next.Repeatedly{Limit: limit}}, nil
	}
	switch limit.(type) {
	case next.Within:
		return nil, fmt.Errorf("%s: --timeout bounds --wait, and is given without --wait", nextUsage)
	case next.Unlimited:
	}
	return Next{Asking: next.Once{}}, nil
}
