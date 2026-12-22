package next

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
	"github.com/toms74209200/shampoo/internal/policy"
	"github.com/toms74209200/shampoo/internal/question"
	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

type Observation struct {
	Source       string
	SourceFound  bool
	Branch       string
	Default      bool
	MaxOpen      int
	Standing     budget.Standing
	Costs        budget.Costs
	Verdict      rule.Outcome
	Base         string
	Tree         string
	Head         string
	Policies     []policy.Policy
	Requirements map[string]any
	Severities   []review.Severity
	Record       *Record
	Convergence  budget.Convergence
	PullRequest  *PullRequest
	Created      budget.Moment
	Now          time.Time
	MaxWait      time.Duration
}

type Record struct {
	Branch   string          `json:"branch"`
	Tree     string          `json:"tree"`
	Commit   string          `json:"commit,omitempty"`
	Findings review.Findings `json:"findings"`
}

type PullRequest struct {
	State    string
	Opened   budget.Moment
	Merged   budget.Moment
	Pushed   bool
	Commits  []string
	Latest   time.Time
	Expected []string
	Runs     []Run
}

type Run struct {
	Workflow   string
	Commit     string
	Status     string
	Conclusion string
	URL        string
	Created    time.Time
	Updated    time.Time
}

//sumtype:decl
type Observed interface{ observed() }

//sumtype:decl
type State interface{ state() }

type Settled struct{ State State }

type Starting struct{}

type DueReview struct {
	Raised []budget.Raise
	Review ReviewingWorkflow
}

type Concluding struct {
	Judged []budget.StatLine
	Then   Observed
}

type Judging struct {
	Check    string
	Costings []budget.Costing
	Opened   question.Open
}

type NoSource struct{ Source string }

type Idle struct {
	Source string
	Effect []budget.Comparison
}

type Blocked struct{ Questions []string }

type ReviewingWorkflow struct {
	Asked    []string
	Repaired []string
	Costly   []budget.Costly
	Effect   []budget.Comparison
}

type Escalating struct{ Due budget.Escalate }

type Editing struct {
	Branch   string
	Findings review.Findings
}

type Repairing struct {
	Branch   string
	Policies []string
}

type Handed struct{ Branch string }

type Done struct {
	Branch       string
	Policies     []string
	Requirements map[string]any
	Severities   []review.Severity
	Change       Span
	Findings     review.Findings
}

type Ready struct{ Branch string }

type Failing struct {
	Branch   string
	Failures []Failure
}

type Waiting struct {
	Branch    string
	Workflows []string
	Until     time.Time
}

type Stalled struct {
	Branch  string
	Since   time.Time
	MaxWait time.Duration
}

type Passed struct {
	Branch  string
	Created budget.Moment
	Opened  budget.Moment
	CI      budget.Took
}

type Merged struct {
	Branch string
	Times  budget.TaskMerged
}

func (Idle) state()              {}
func (Blocked) state()           {}
func (ReviewingWorkflow) state() {}
func (Editing) state()           {}
func (Repairing) state()         {}
func (Handed) state()            {}
func (Done) state()              {}
func (Ready) state()             {}
func (Failing) state()           {}
func (Waiting) state()           {}
func (Merged) state()            {}

func (Settled) observed()    {}
func (Starting) observed()   {}
func (Judging) observed()    {}
func (NoSource) observed()   {}
func (DueReview) observed()  {}
func (Concluding) observed() {}
func (Escalating) observed() {}
func (Stalled) observed()    {}
func (Passed) observed()     {}

type Action struct {
	Action       string              `json:"action"`
	Source       string              `json:"source,omitempty"`
	Branch       string              `json:"branch,omitempty"`
	Failures     []Failure           `json:"failures,omitempty"`
	Policies     []string            `json:"policies,omitempty"`
	Requirements map[string]any      `json:"requirements,omitempty"`
	Severities   []review.Severity   `json:"severities,omitempty"`
	Findings     review.Findings     `json:"findings,omitempty"`
	Change       *Span               `json:"change,omitempty"`
	Prompt       string              `json:"prompt,omitempty"`
	Questions    []string            `json:"questions,omitempty"`
	Asked        []string            `json:"asked,omitempty"`
	Repaired     []string            `json:"repaired,omitempty"`
	Costly       []budget.Costly     `json:"costly,omitempty"`
	Effect       []budget.Comparison `json:"effect,omitempty"`
}

type Failure struct {
	Workflow string `json:"workflow"`
	URL      string `json:"url"`
}

func ParseRecord(data []byte) (*Record, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("review record: %w", err)
	}
	return &record, nil
}

type Span struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type Spans struct {
	Before   Span
	Since    Span
	Findings review.Findings
}

func (r *Record) Spans(branch, base, tree string) Spans {
	previous := base
	var findings review.Findings
	if r != nil && r.Branch == branch {
		previous, findings = r.Tree, r.Findings
	}
	return Spans{Before: Span{From: base, To: previous}, Since: Span{From: previous, To: tree}, Findings: findings}
}

func (r *Record) Disputed(branch string, id int, dispute review.Dispute) (Record, error) {
	if r == nil || r.Branch != branch {
		return Record{}, fmt.Errorf("%w: branch %s has no review to dispute", review.ErrInvalid, branch)
	}
	disputed := *r
	disputed.Findings = slices.Clone(r.Findings)
	for i, finding := range disputed.Findings {
		must, ok := finding.(review.Must)
		if !ok || must.ID != id {
			continue
		}
		switch must.Status.(type) {
		case review.Disputed:
			return Record{}, fmt.Errorf("%w: finding %d is disputed already; the next review settles it", review.ErrInvalid, id)
		case review.Kept:
			return Record{}, fmt.Errorf("%w: finding %d was kept after a dispute; it is fixed, not disputed again", review.ErrInvalid, id)
		}
		must.Status = review.Disputed{Reason: dispute}
		disputed.Findings[i] = must
		return disputed, nil
	}
	return Record{}, fmt.Errorf("%w: the latest review of branch %s has no must finding %d; only a must finding is disputed", review.ErrInvalid, branch, id)
}

func (r *Record) Resolved(branch string, id int, resolution review.Resolution) (Record, error) {
	if r == nil || r.Branch != branch {
		return Record{}, fmt.Errorf("%w: branch %s has no review to resolve", review.ErrInvalid, branch)
	}
	resolved := *r
	resolved.Findings = slices.Clone(r.Findings)
	for i, finding := range resolved.Findings {
		switch finding := finding.(type) {
		case review.Must:
			if finding.ID == id {
				return Record{}, fmt.Errorf("%w: finding %d is a must finding, settled by another review rather than resolved", review.ErrInvalid, id)
			}
		case review.Task:
			if finding.ID == id {
				finding.Resolution = resolution
				resolved.Findings[i] = finding
				return resolved, nil
			}
		case review.Imo:
			if finding.ID == id {
				finding.Resolution = resolution
				resolved.Findings[i] = finding
				return resolved, nil
			}
		case review.Nit:
			if finding.ID == id {
				finding.Resolution = resolution
				resolved.Findings[i] = finding
				return resolved, nil
			}
		}
	}
	return Record{}, fmt.Errorf("%w: the latest review of branch %s has no finding %d", review.ErrInvalid, branch, id)
}

func Parse(o Observation) Observed {
	if o.Source == "" || (!strings.Contains(o.Source, "://") && !o.SourceFound) {
		return NoSource{Source: o.Source}
	}
	if o.Default {
		return Starting{}
	}
	pr := o.PullRequest
	if pr != nil && pr.State == "MERGED" {
		return Settled{State: Merged{Branch: o.Branch, Times: budget.TaskMerged{Lead: budget.Elapsed(o.Created, pr.Merged), PR: budget.Elapsed(pr.Opened, pr.Merged), CI: budget.Unknown{}}}}
	}
	if pr != nil && pr.State == "CLOSED" {
		return Settled{State: Handed{Branch: o.Branch}}
	}
	switch o.Verdict {
	case rule.Exceeded:
		return Settled{State: Repairing{Branch: o.Branch}}
	case rule.Handed:
		return Settled{State: Handed{Branch: o.Branch}}
	}
	if o.Verdict != rule.Pass {
		return Settled{State: Editing{Branch: o.Branch}}
	}
	if pr == nil || !pr.Pushed {
		var marked []string
		for _, p := range o.Policies {
			if p.Review {
				marked = append(marked, p.ID)
			}
		}
		mine := o.Record != nil && o.Record.Branch == o.Branch
		var recorded, open review.Findings
		var musts []review.Must
		if mine {
			recorded = o.Record.Findings
		}
		for _, finding := range recorded {
			resolution := review.Unresolved
			switch finding := finding.(type) {
			case review.Must:
				musts = append(musts, finding)
			case review.Task:
				resolution = finding.Resolution
			case review.Imo:
				resolution = finding.Resolution
			case review.Nit:
				resolution = finding.Resolution
			}
			if resolution == review.Unresolved {
				open = append(open, finding)
			}
		}
		changed := mine && (o.Record.Tree != o.Tree || o.Record.Commit != o.Head)
		disputed := slices.ContainsFunc(musts, func(must review.Must) bool {
			_, ok := must.Status.(review.Disputed)
			return ok
		})
		switch {
		case !mine && len(marked) > 0, len(musts) > 0 && len(open) == len(musts) && (changed || disputed):
			return Settled{State: Done{Branch: o.Branch, Policies: marked, Requirements: o.Requirements, Severities: o.Severities, Change: o.Record.Spans(o.Branch, o.Base, o.Tree).Since, Findings: recorded}}
		case len(musts) > 0:
			state, _ := Converged(o.Branch, open, o.Convergence)
			return Settled{State: state}
		case len(open) > 0:
			return Settled{State: Editing{Branch: o.Branch, Findings: open}}
		}
		return Settled{State: Ready{Branch: o.Branch}}
	}
	var failures []Failure
	var running []string
	for _, workflow := range pr.Expected {
		var latest *Run
		for i, run := range pr.Runs {
			if run.Workflow == workflow && slices.Contains(pr.Commits, run.Commit) && run.Conclusion != "action_required" && (latest == nil || run.Created.After(latest.Created)) {
				latest = &pr.Runs[i]
			}
		}
		switch {
		case latest == nil || latest.Status != "completed":
			running = append(running, workflow)
		case !slices.Contains([]string{"success", "neutral", "skipped"}, latest.Conclusion):
			failures = append(failures, Failure{Workflow: workflow, URL: latest.URL})
		}
	}
	switch {
	case len(failures) > 0:
		return Settled{State: Failing{Branch: o.Branch, Failures: failures}}
	case len(running) > 0 && o.Now.Sub(pr.Latest) >= o.MaxWait:
		return Stalled{Branch: o.Branch, Since: pr.Latest, MaxWait: o.MaxWait}
	case len(running) > 0:
		return Settled{State: Waiting{Branch: o.Branch, Workflows: running, Until: pr.Latest.Add(o.MaxWait)}}
	}
	var began, ended budget.Moment = budget.Unknown{}, budget.Unknown{}
	for _, run := range pr.Runs {
		if !slices.Contains(pr.Commits[max(0, len(pr.Commits)-1):], run.Commit) {
			continue
		}
		if first, ok := began.(budget.At); !ok || run.Created.Before(first.Time) {
			began = budget.At{Time: run.Created}
		}
		if last, ok := ended.(budget.At); !ok || run.Updated.After(last.Time) {
			ended = budget.At{Time: run.Updated}
		}
	}
	return Passed{Branch: o.Branch, Created: o.Created, Opened: pr.Opened, CI: budget.Elapsed(began, ended)}
}

func Converged(branch string, findings review.Findings, c budget.Convergence) (State, rule.Outcome) {
	switch c.(type) {
	case budget.Exhausted:
		return Handed{Branch: branch}, rule.Handed
	case budget.Diverging:
		var policies []string
		for _, finding := range findings {
			switch finding := finding.(type) {
			case review.Must:
				if !slices.Contains(policies, finding.Policy) {
					policies = append(policies, finding.Policy)
				}
			case review.Task, review.Imo, review.Nit:
			}
		}
		return Repairing{Branch: branch, Policies: policies}, rule.Exceeded
	case budget.Converging:
	}
	return Editing{Branch: branch, Findings: findings}, rule.Pass
}

func Reviewed(branch string, findings review.Findings, c budget.Convergence) (rule.Outcome, string, error) {
	state, outcome := Converged(branch, findings, c)
	if outcome == rule.Pass {
		return outcome, "", nil
	}
	encoded, err := json.Marshal(Decide(state))
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	return outcome, string(encoded) + "\n", nil
}

func Start(o Observation, opened question.Open) Observed {
	if len(opened.Workflows) > 0 {
		return Settled{State: Blocked{Questions: opened.Workflows}}
	}
	if len(opened.Questions) > o.MaxOpen {
		return Settled{State: Blocked{Questions: opened.Questions}}
	}
	switch costs := o.Costs.(type) {
	case budget.Unjudged:
		return Judging{Check: costs.Check, Costings: costs.Costings, Opened: opened}
	case budget.Judged:
	}
	var then Observed = Settled{State: Idle{Source: o.Source, Effect: o.Standing.Effect}}
	switch due := o.Standing.Due.(type) {
	case budget.Review:
		then = DueReview{Raised: due.Raised, Review: ReviewingWorkflow{Asked: due.Asked, Repaired: due.Repaired, Costly: due.Costly, Effect: o.Standing.Effect}}
	case budget.Escalate:
		then = Escalating{Due: due}
	case budget.Steady:
	}
	return Concluding{Judged: o.Standing.Judged, Then: then}
}

func Decide(s State) Action {
	switch s := s.(type) {
	case Idle:
		return Action{Action: "take-task", Source: s.Source, Effect: s.Effect}
	case Blocked:
		return Action{Action: "wait-for-human", Questions: s.Questions}
	case ReviewingWorkflow:
		return Action{Action: "review-workflow", Asked: s.Asked, Repaired: s.Repaired, Costly: s.Costly, Effect: s.Effect}
	case Editing:
		return Action{Action: "continue", Branch: s.Branch, Findings: s.Findings}
	case Repairing:
		return Action{Action: "repair-harness", Branch: s.Branch, Policies: s.Policies}
	case Handed:
		return Action{Action: "hand-to-human", Branch: s.Branch}
	case Done:
		meanings := map[string]string{
			"must": "the change breaks a policy. `at` lists where in the change: lines of a file, {\"file\": \"<path>\", \"line\": <n>} (with \"side\": \"old\" for a removed line), or commits, {\"commit\": \"<sha>\"} (with \"body-line\": <n> for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`",
			"task": "a case outside what makes the task done",
			"imo":  "another design",
			"nit":  "wording or layout",
		}
		var prompt strings.Builder
		fmt.Fprintf(&prompt, "Review the change on branch %s against the policies %s, which `shampoo policies` prints.\n\n", s.Branch, strings.Join(s.Policies, ", "))
		fmt.Fprintf(&prompt, "The change to review is `git diff %s %s`.", s.Change.From, s.Change.To)
		if len(s.Findings) > 0 {
			previous, _ := json.Marshal(s.Findings)
			fmt.Fprintf(&prompt, " It is the change since the previous review, whose findings follow: review whether its must findings are fixed, and what the change does. A must finding at a line this change does not touch was there to find in the previous review. Record a must finding of the previous review that is left unfixed again, with \"repeats\": <its id>. For each finding with a dispute, read its reason: keep the finding by recording it again with \"repeats\": <its id>, or withdraw it by leaving it out.\n\nThe previous review's findings: %s", previous)
		}
		prompt.WriteString("\n\nGive each finding one of these severities, with exactly its fields:\n")
		for _, severity := range s.Severities {
			fmt.Fprintf(&prompt, "- %s (%s): %s\n", severity.Name, strings.Join(severity.Fields, ", "), meanings[severity.Name])
		}
		prompt.WriteString("\nRecord all the findings at once yourself, `{\"findings\": []}` when nothing is found: `echo '{\"findings\": [{\"severity\": \"...\", ...}]}' | shampoo review`. When it rejects them, fix what it names and record them again. Do not hand the findings to the agent that launched you.\n")
		return Action{Action: "review", Branch: s.Branch, Policies: s.Policies, Requirements: s.Requirements, Severities: s.Severities, Findings: s.Findings, Change: &s.Change, Prompt: prompt.String()}
	case Ready:
		return Action{Action: "open-pr", Branch: s.Branch}
	case Failing:
		return Action{Action: "fix-pr", Branch: s.Branch, Failures: s.Failures}
	case Waiting:
		return Action{Action: "wait", Branch: s.Branch}
	case Merged:
		return Action{Action: "merged", Branch: s.Branch}
	}
	return Action{}
}
