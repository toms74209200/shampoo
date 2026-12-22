package next

import (
	"encoding/json"
	"fmt"
)

//sumtype:decl
type Found interface{ found() }

type Unopened struct{}

type Opened struct{ Number int }

func (Unopened) found() {}
func (Opened) found()   {}

func FindPullRequest(listed []byte) (Found, error) {
	var requests []struct {
		Number            int    `json:"number"`
		State             string `json:"state"`
		IsCrossRepository bool   `json:"isCrossRepository"`
	}
	if err := json.Unmarshal(listed, &requests); err != nil {
		return nil, fmt.Errorf("the pull requests of the branch: %w", err)
	}
	var latest Found = Unopened{}
	for _, request := range requests {
		if request.IsCrossRepository {
			continue
		}
		if request.State == "OPEN" {
			return Opened{Number: request.Number}, nil
		}
		if latest == (Unopened{}) {
			latest = Opened{Number: request.Number}
		}
	}
	return latest, nil
}
