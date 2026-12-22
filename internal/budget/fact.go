package budget

import (
	"encoding/json"
	"time"

	"github.com/toms74209200/shampoo/internal/review"
)

const Observed = "observed"

//sumtype:decl
type Fact interface{ fact() }

type ReviewAsked struct {
	Tree string
	At   time.Time
}

type Found struct {
	ID       int    `json:"id"`
	Severity string `json:"severity"`
	Policy   string `json:"policy,omitempty"`
	Repeats  int    `json:"repeats,omitempty"`
}

type ReviewRecorded struct {
	Took  Took
	Found []Found
}

type FindingResolved struct {
	ID         int
	Resolution review.Resolution
}

type FindingDisputed struct{ ID int }

type RunFailed struct {
	Workflow string
	URL      string
}

type TaskMerged struct {
	Lead Took
	PR   Took
	CI   Took
}

func (ReviewAsked) fact()     {}
func (ReviewRecorded) fact()  {}
func (FindingResolved) fact() {}
func (FindingDisputed) fact() {}
func (RunFailed) fact()       {}
func (TaskMerged) fact()      {}

type Facts []Fact

type told struct {
	Fact       string            `json:"fact"`
	Tree       string            `json:"tree,omitempty"`
	At         *time.Time        `json:"at,omitempty"`
	Millis     map[string]int64  `json:"millis,omitempty"`
	Found      []Found           `json:"found,omitempty"`
	ID         int               `json:"id,omitempty"`
	Resolution review.Resolution `json:"resolution,omitempty"`
	Workflow   string            `json:"workflow,omitempty"`
	URL        string            `json:"url,omitempty"`
}

func (f Facts) MarshalJSON() ([]byte, error) {
	entries := []told{}
	for _, fact := range f {
		var entry told
		times := map[string]Took{}
		switch fact := fact.(type) {
		case ReviewAsked:
			entry = told{Fact: "review-asked", Tree: fact.Tree, At: &fact.At}
		case ReviewRecorded:
			entry = told{Fact: "review-recorded", Found: fact.Found}
			times["review"] = fact.Took
		case FindingResolved:
			entry = told{Fact: "finding-resolved", ID: fact.ID, Resolution: fact.Resolution}
		case FindingDisputed:
			entry = told{Fact: "finding-disputed", ID: fact.ID}
		case RunFailed:
			entry = told{Fact: "run-failed", Workflow: fact.Workflow, URL: fact.URL}
		case TaskMerged:
			entry = told{Fact: "merged"}
			times["lead"], times["pr"], times["ci"] = fact.Lead, fact.PR, fact.CI
		}
		entry.Millis = map[string]int64{}
		for name, took := range times {
			if known, ok := took.(Known); ok {
				entry.Millis[name] = known.Time.Milliseconds()
			}
		}
		entries = append(entries, entry)
	}
	return json.Marshal(entries)
}

func (f *Facts) UnmarshalJSON(data []byte) error {
	var entries []told
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	var facts Facts
	for _, entry := range entries {
		times := map[string]Took{"review": Unknown{}, "lead": Unknown{}, "pr": Unknown{}, "ci": Unknown{}}
		for name, millis := range entry.Millis {
			times[name] = Known{Time: time.Duration(millis) * time.Millisecond}
		}
		switch entry.Fact {
		case "review-asked":
			if entry.At != nil {
				facts = append(facts, ReviewAsked{Tree: entry.Tree, At: *entry.At})
			}
		case "review-recorded":
			facts = append(facts, ReviewRecorded{Took: times["review"], Found: entry.Found})
		case "finding-resolved":
			facts = append(facts, FindingResolved{ID: entry.ID, Resolution: entry.Resolution})
		case "finding-disputed":
			facts = append(facts, FindingDisputed{ID: entry.ID})
		case "run-failed":
			facts = append(facts, RunFailed{Workflow: entry.Workflow, URL: entry.URL})
		case "merged":
			facts = append(facts, TaskMerged{Lead: times["lead"], PR: times["pr"], CI: times["ci"]})
		}
	}
	*f = facts
	return nil
}

//sumtype:decl
type Asking interface{ asking() }

type Asked struct {
	Tree string
	At   time.Time
}

type Unasked struct{}

func (Asked) asking()   {}
func (Unasked) asking() {}

func ParseAsking(lines []Line, task string) Asking {
	var asking Asking = Unasked{}
	for _, line := range lines {
		if line.Task != task {
			continue
		}
		if line.Transition == "review" {
			asking = Unasked{}
		}
		for _, fact := range line.Facts {
			if asked, ok := fact.(ReviewAsked); ok {
				asking = Asked(asked)
			}
		}
	}
	return asking
}
