package settings

import (
	"errors"
	"fmt"
	"slices"

	"github.com/BurntSushi/toml"

	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

var ErrInvalid = errors.New("invalid settings")

type Settings struct {
	RepairAttempts   int
	ReviewAttempts   int
	MaxReviews       int
	MaxCommentLength int
	NoLateMust       bool
	Severities       []review.Severity
	Tasks            string
	MaxWaitMinutes   int
	Merge            string
	Requirements     map[string]any
	MaxSeconds       map[string]int
	TimeBudget       rule.Count
	TimeStop         rule.Count
	FailureBudget    rule.Count
	FailureStop      rule.Count
	MaxOpen          int
	WorkflowReview   WorkflowReview
}

type WorkflowReview struct {
	Tasks             int       `toml:"tasks"`
	MaxQuestions      int       `toml:"max-questions"`
	MaxRepairs        int       `toml:"max-repairs"`
	MaxFailedAttempts int       `toml:"max-failed-attempts"`
	CostJudge         CostJudge `toml:"-"`
}

//sumtype:decl
type CostJudge interface{ costJudge() }

type NoCostCheck struct{}

type CostCheck struct{ ID string }

func (NoCostCheck) costJudge() {}
func (CostCheck) costJudge()   {}

func Parse(data []byte) (Settings, error) {
	var file struct {
		StateMachine struct {
			HarnessRepair struct {
				MaxFailedAttempts int `toml:"max-failed-attempts"`
			} `toml:"harness-repair"`
			Review struct {
				Requirements      map[string]any `toml:"requirements"`
				MaxFailedAttempts int            `toml:"max-failed-attempts"`
				MaxReviews        int            `toml:"max-reviews"`
				Severities        []string       `toml:"severities"`
				Findings          struct {
					MaxCommentLength int  `toml:"max-comment-length"`
					NoLateMust       bool `toml:"no-late-must"`
				} `toml:"findings"`
			} `toml:"review"`
			WorkflowReview struct {
				WorkflowReview
				CostCheck *string `toml:"cost-check"`
			} `toml:"workflow-review"`
		} `toml:"state-machine"`
		Orchestrator struct {
			Tasks          string `toml:"tasks"`
			MaxWaitMinutes int    `toml:"max-wait-minutes"`
			Merge          string `toml:"merge"`
		} `toml:"orchestrator"`
		TestSizes map[string]struct {
			MaxSeconds int `toml:"max-seconds"`
		} `toml:"test-sizes"`
		TimeBudget struct {
			Budget rule.Count `toml:"budget"`
			Stop   rule.Count `toml:"stop"`
		} `toml:"time-budget"`
		WorkflowFailure struct {
			Budget rule.Count `toml:"budget"`
			Stop   rule.Count `toml:"stop"`
		} `toml:"workflow-failure"`
		HumanReview struct {
			MaxOpen int `toml:"max-open"`
		} `toml:"human-review"`
	}
	file.StateMachine.HarnessRepair.MaxFailedAttempts = 3
	file.StateMachine.Review.MaxFailedAttempts = 2
	file.StateMachine.Review.MaxReviews = 5
	file.StateMachine.Review.Severities = []string{"must", "task", "imo", "nit"}
	file.StateMachine.Review.Findings.MaxCommentLength = 500
	file.StateMachine.Review.Findings.NoLateMust = true
	file.Orchestrator.MaxWaitMinutes = 60
	file.Orchestrator.Merge = "merge"
	file.TimeBudget.Budget = rule.Count{Violations: 2, Runs: 20}
	file.TimeBudget.Stop = rule.Count{Violations: 2, Runs: 5}
	file.WorkflowFailure.Budget = rule.Count{Violations: 2, Runs: 20}
	file.WorkflowFailure.Stop = rule.Count{Violations: 2, Runs: 5}
	file.HumanReview.MaxOpen = 3
	file.StateMachine.WorkflowReview.WorkflowReview = WorkflowReview{Tasks: 20, MaxQuestions: 10, MaxRepairs: 10, MaxFailedAttempts: 3, CostJudge: NoCostCheck{}}
	meta, err := toml.Decode(string(data), &file)
	if err != nil {
		return Settings{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	undecoded := slices.DeleteFunc(meta.Undecoded(), func(key toml.Key) bool {
		return len(key) > 1 && key[0] == "state-machine" && key[1] == "human-review"
	})
	if len(undecoded) > 0 {
		return Settings{}, fmt.Errorf("%w: unknown fields %v", ErrInvalid, undecoded)
	}
	if file.StateMachine.Review.MaxFailedAttempts < 0 {
		return Settings{}, fmt.Errorf("%w: max-failed-attempts %d of the review is negative", ErrInvalid, file.StateMachine.Review.MaxFailedAttempts)
	}
	if file.StateMachine.Review.MaxReviews < 1 {
		return Settings{}, fmt.Errorf("%w: max-reviews %d of the review is less than one", ErrInvalid, file.StateMachine.Review.MaxReviews)
	}
	if severities := file.StateMachine.Review.Severities; !slices.Contains(severities, "must") || len(review.InUse(severities)) != len(severities) {
		return Settings{}, fmt.Errorf("%w: severities %v of the review are not some of must, task, imo and nit, once each and with must", ErrInvalid, severities)
	}
	if file.StateMachine.Review.Findings.MaxCommentLength < 1 {
		return Settings{}, fmt.Errorf("%w: max-comment-length %d of the review findings is less than one", ErrInvalid, file.StateMachine.Review.Findings.MaxCommentLength)
	}
	if file.StateMachine.HarnessRepair.MaxFailedAttempts < 0 {
		return Settings{}, fmt.Errorf("%w: max-failed-attempts %d is negative", ErrInvalid, file.StateMachine.HarnessRepair.MaxFailedAttempts)
	}
	if file.Orchestrator.MaxWaitMinutes < 0 {
		return Settings{}, fmt.Errorf("%w: max-wait-minutes %d is negative", ErrInvalid, file.Orchestrator.MaxWaitMinutes)
	}
	maxSeconds := map[string]int{"small": 60, "medium": 300, "large": 900}
	for size, limit := range file.TestSizes {
		if _, ok := maxSeconds[size]; !ok {
			return Settings{}, fmt.Errorf("%w: test size %q is not small, medium or large", ErrInvalid, size)
		}
		if limit.MaxSeconds <= 0 {
			return Settings{}, fmt.Errorf("%w: max-seconds %d of %s is not positive", ErrInvalid, limit.MaxSeconds, size)
		}
		maxSeconds[size] = limit.MaxSeconds
	}
	counts := map[string]rule.Count{
		"budget of the time budget":       file.TimeBudget.Budget,
		"stop of the time budget":         file.TimeBudget.Stop,
		"budget of the workflow failures": file.WorkflowFailure.Budget,
		"stop of the workflow failures":   file.WorkflowFailure.Stop,
	}
	for name, count := range counts {
		if count.Runs < 1 || count.Violations < 1 || count.Violations > count.Runs {
			return Settings{}, fmt.Errorf("%w: %s has violations, from 1 to all, in runs, at least one", ErrInvalid, name)
		}
	}
	if file.HumanReview.MaxOpen < 0 {
		return Settings{}, fmt.Errorf("%w: human-review has max-open of at least zero", ErrInvalid)
	}
	if review := file.StateMachine.WorkflowReview; review.Tasks < 1 || review.MaxQuestions < 0 || review.MaxRepairs < 0 || review.MaxFailedAttempts < 0 {
		return Settings{}, fmt.Errorf("%w: workflow-review has tasks of at least one, and max-questions, max-repairs and max-failed-attempts of at least zero", ErrInvalid)
	}
	if id := file.StateMachine.WorkflowReview.CostCheck; id != nil {
		if *id == "" {
			return Settings{}, fmt.Errorf("%w: cost-check of the workflow review is empty", ErrInvalid)
		}
		file.StateMachine.WorkflowReview.CostJudge = CostCheck{ID: *id}
	}
	if !slices.Contains([]string{"merge", "squash", "rebase"}, file.Orchestrator.Merge) {
		return Settings{}, fmt.Errorf("%w: merge %q is not merge, squash or rebase", ErrInvalid, file.Orchestrator.Merge)
	}
	return Settings{RepairAttempts: file.StateMachine.HarnessRepair.MaxFailedAttempts, ReviewAttempts: file.StateMachine.Review.MaxFailedAttempts, MaxReviews: file.StateMachine.Review.MaxReviews, MaxCommentLength: file.StateMachine.Review.Findings.MaxCommentLength, NoLateMust: file.StateMachine.Review.Findings.NoLateMust, Severities: review.InUse(file.StateMachine.Review.Severities), Tasks: file.Orchestrator.Tasks, MaxWaitMinutes: file.Orchestrator.MaxWaitMinutes, Merge: file.Orchestrator.Merge, Requirements: file.StateMachine.Review.Requirements, MaxSeconds: maxSeconds, TimeBudget: file.TimeBudget.Budget, TimeStop: file.TimeBudget.Stop, FailureBudget: file.WorkflowFailure.Budget, FailureStop: file.WorkflowFailure.Stop, MaxOpen: file.HumanReview.MaxOpen, WorkflowReview: file.StateMachine.WorkflowReview.WorkflowReview}, nil
}
