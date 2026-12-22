package budget

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

var ErrUnknown = errors.New("not known to this version")

//sumtype:decl
type Reason interface {
	reason()
	String() string
}

type ForAsked struct{}

type ForRepaired struct{}

type ForCostly struct{}

func (ForAsked) reason()    {}
func (ForRepaired) reason() {}
func (ForCostly) reason()   {}

func (ForAsked) String() string    { return "asked" }
func (ForRepaired) String() string { return "repaired" }
func (ForCostly) String() string   { return "costly" }

func (ForAsked) MarshalText() ([]byte, error)    { return []byte("asked"), nil }
func (ForRepaired) MarshalText() ([]byte, error) { return []byte("repaired"), nil }
func (ForCostly) MarshalText() ([]byte, error)   { return []byte("costly"), nil }

type Raise struct {
	For   Reason   `json:"for"`
	Tasks []string `json:"tasks"`
	Count int      `json:"count"`
	Limit int      `json:"limit"`
}

type raiseLine struct {
	For   string   `json:"for"`
	Tasks []string `json:"tasks"`
	Count int      `json:"count"`
	Limit int      `json:"limit"`
}

func (r *Raise) UnmarshalJSON(data []byte) error {
	var line raiseLine
	if err := json.Unmarshal(data, &line); err != nil {
		return err
	}
	reasons := []Reason{ForAsked{}, ForRepaired{}, ForCostly{}}
	at := slices.IndexFunc(reasons, func(reason Reason) bool { return reason.String() == line.For })
	if at < 0 {
		return fmt.Errorf("%w: a review raised for %q", ErrUnknown, line.For)
	}
	*r = Raise{For: reasons[at], Tasks: line.Tasks, Count: line.Count, Limit: line.Limit}
	return nil
}
