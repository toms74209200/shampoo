package budget

import (
	"encoding/json"
	"slices"
)

type Announced struct {
	Kind  string   `json:"kind"`
	Known []string `json:"known"`
}

//sumtype:decl
type Opening interface{ opening() }

type Opened struct{ Line Line }

type Unopened struct{}

func (Opened) opening()   {}
func (Unopened) opening() {}

func Open(announced []byte, branch string) Opening {
	var review Announced
	if err := json.Unmarshal(announced, &review); err != nil || slices.Contains(append(review.Known, "HEAD"), branch) {
		return Unopened{}
	}
	return Opened{Line: Line{Task: branch, Transition: "open", Kind: review.Kind}}
}
