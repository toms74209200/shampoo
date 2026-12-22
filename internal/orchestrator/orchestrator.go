package orchestrator

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/toms74209200/shampoo/internal/budget"
	"github.com/toms74209200/shampoo/internal/files"
	"github.com/toms74209200/shampoo/internal/git"
	"github.com/toms74209200/shampoo/internal/guard"
	"github.com/toms74209200/shampoo/internal/next"
	"github.com/toms74209200/shampoo/internal/policy"
	"github.com/toms74209200/shampoo/internal/question"
	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
	"github.com/toms74209200/shampoo/internal/settings"
	"github.com/toms74209200/shampoo/internal/setup"
	"github.com/toms74209200/shampoo/internal/shell"
	"github.com/toms74209200/shampoo/internal/workflow"
)

func settle(dir string) (next.State, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return nil, err
	}
	data, err := files.Optional(filepath.Join(repo.Root, ".shampoo", "settings.toml"))
	if err != nil {
		return nil, err
	}
	options, err := settings.Parse(data)
	if err != nil {
		return nil, err
	}
	branch, err := repo.Branch()
	if err != nil {
		return nil, err
	}
	defaultBranch, err := repo.DefaultBranch()
	if err != nil {
		return nil, err
	}
	verdict, err := guard.Last(repo.Root, rule.Task)
	if err != nil {
		return nil, err
	}
	_, missing := os.Stat(filepath.Join(repo.Root, options.Tasks))
	state := next.Observation{Source: options.Tasks, SourceFound: missing == nil, Branch: branch, Default: branch == defaultBranch, Verdict: verdict, MaxOpen: options.MaxOpen, Requirements: options.Requirements, Severities: options.Severities}
	gh := func(args ...string) ([]byte, error) {
		cmd := exec.Command("gh", args...)
		cmd.Dir = repo.Root
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
		}
		return out, nil
	}
	issuesPath := filepath.Join(repo.CommonDir, "shampoo", "issues.jsonl")
	openingPath := filepath.Join(repo.GitDir, "shampoo", "opening")
	statsPath := filepath.Join(repo.CommonDir, "shampoo", "stats.jsonl")
	stats, err := files.Optional(statsPath)
	if err != nil {
		return nil, err
	}
	merged := budget.ParseStats(stats)
	state.Standing, state.Costs = budget.Reviewing(merged, options.WorkflowReview), budget.Uncosted(merged, options.WorkflowReview)
	state.Policies, err = Policies(repo.Root)
	if err != nil {
		return nil, err
	}
	reviewed, err := files.Optional(filepath.Join(repo.GitDir, "shampoo", "review.json"))
	if err != nil {
		return nil, err
	}
	state.Record, err = next.ParseRecord(reviewed)
	if err != nil {
		return nil, fmt.Errorf("next: %w", err)
	}
	ledgerPath := filepath.Join(repo.CommonDir, "shampoo", "ledger.jsonl")
	ledger, err := files.Optional(ledgerPath)
	if err != nil {
		return nil, err
	}
	lines := budget.ParseLedger(ledger)
	state.Convergence = budget.Converge(lines, branch, budget.Reviews{Attempts: options.ReviewAttempts, Max: options.MaxReviews}, options.RepairAttempts)
	state.Tree, err = repo.Snapshot()
	if err != nil {
		return nil, err
	}
	state.Head, err = repo.Head()
	if err != nil {
		return nil, err
	}
	state.Base, err = repo.Base()
	if err != nil {
		return nil, err
	}
	reflog, err := repo.Reflog(branch)
	if err != nil {
		return nil, err
	}
	state.Created = budget.ParseCreation(reflog)
	var pr struct {
		Number      int    `json:"number"`
		State       string `json:"state"`
		BaseRefName string `json:"baseRefName"`
		CreatedAt   string `json:"createdAt"`
		MergedAt    string `json:"mergedAt"`
		Commits     []struct {
			Oid           string    `json:"oid"`
			CommittedDate time.Time `json:"committedDate"`
		} `json:"commits"`
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	listed, err := gh("pr", "list", "--head", branch, "--state", "all", "--limit", "100", "--json", "number,state,isCrossRepository")
	if err != nil {
		return nil, fmt.Errorf("next: %w", err)
	}
	found, err := next.FindPullRequest(listed)
	if err != nil {
		return nil, fmt.Errorf("next: gh pr list: %w", err)
	}
	switch p := found.(type) {
	case next.Unopened:
	case next.Opened:
		view, err := gh("pr", "view", strconv.Itoa(p.Number), "--json", "number,state,baseRefName,createdAt,mergedAt,commits,files")
		if err != nil {
			return nil, fmt.Errorf("next: %w", err)
		}
		if err := json.Unmarshal(view, &pr); err != nil {
			return nil, fmt.Errorf("next: gh pr view: %w", err)
		}
		state.PullRequest = &next.PullRequest{State: pr.State, Opened: budget.ParseMoment(pr.CreatedAt), Merged: budget.ParseMoment(pr.MergedAt)}
		for _, commit := range pr.Commits {
			state.PullRequest.Commits = append(state.PullRequest.Commits, commit.Oid)
			state.PullRequest.Latest = commit.CommittedDate
		}
		state.PullRequest.Pushed = slices.Contains(state.PullRequest.Commits, state.Head)
		var changed []string
		for _, file := range pr.Files {
			changed = append(changed, file.Path)
		}
		var sources []workflow.Source
		for _, suffix := range []string{".yml", ".yaml"} {
			found, err := files.Read(filepath.Join(repo.Root, ".github", "workflows"), suffix)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
			for _, file := range found {
				sources = append(sources, workflow.Source{Path: ".github/workflows/" + file.Name + suffix, Data: file.Data})
			}
		}
		state.PullRequest.Expected, err = workflow.Expected(sources, pr.BaseRefName, changed)
		if err != nil {
			return nil, err
		}
		list, err := gh("run", "list", "--branch", branch, "--limit", "200", "--json", "workflowName,headSha,status,conclusion,url,createdAt,updatedAt")
		if err != nil {
			return nil, fmt.Errorf("next: %w", err)
		}
		var runs []struct {
			WorkflowName string    `json:"workflowName"`
			HeadSha      string    `json:"headSha"`
			Status       string    `json:"status"`
			Conclusion   string    `json:"conclusion"`
			URL          string    `json:"url"`
			CreatedAt    time.Time `json:"createdAt"`
			UpdatedAt    time.Time `json:"updatedAt"`
		}
		if err := json.Unmarshal(list, &runs); err != nil {
			return nil, fmt.Errorf("next: gh run list: %w", err)
		}
		for _, run := range runs {
			state.PullRequest.Runs = append(state.PullRequest.Runs, next.Run{Workflow: run.WorkflowName, Commit: run.HeadSha, Status: run.Status, Conclusion: run.Conclusion, URL: run.URL, Created: run.CreatedAt, Updated: run.UpdatedAt})
		}
	}
	state.Now = time.Now()
	state.MaxWait = time.Duration(options.MaxWaitMinutes) * time.Minute
	var act func(next.Observed) (next.State, error)
	act = func(observed next.Observed) (settled next.State, failure error) {
		switch s := observed.(type) {
		case next.Starting:
			if err := files.Update(openingPath, func([]byte) ([]byte, error) { return nil, nil }); err != nil {
				return nil, err
			}
			recorded, err := files.Optional(issuesPath)
			if err != nil {
				return nil, err
			}
			records := question.Records(recorded)
			response, err := gh("api", "graphql", "-f", "query="+question.Query(records))
			if err != nil {
				return nil, fmt.Errorf("next: %w", err)
			}
			opened, err := question.Opened(records, response)
			if err != nil {
				return nil, fmt.Errorf("next: %w", err)
			}
			return act(next.Start(state, opened))
		case next.Judging:
			source, err := os.ReadFile(filepath.Join(repo.Root, ".shampoo", "checks", s.Check+".toml"))
			if err != nil {
				return nil, fmt.Errorf("next: [state-machine.workflow-review] cost-check %q: %w", s.Check, err)
			}
			check, err := rule.ParseCheck(s.Check, source)
			if err != nil {
				return nil, fmt.Errorf("next: %w", err)
			}
			dir, err := os.MkdirTemp("", "shampoo-records-")
			if err != nil {
				return nil, err
			}
			defer func() { failure = errors.Join(failure, os.RemoveAll(dir)) }()
			records := filepath.Join(dir, "records.jsonl")
			for _, costing := range s.Costings {
				if err := os.WriteFile(records, costing.Records, 0o600); err != nil {
					return nil, err
				}
				code, output, err := shell.Run(repo.Root, strings.ReplaceAll(check.Command, "<records>", records))
				if err != nil {
					return nil, fmt.Errorf("next: check %s: %w", s.Check, err)
				}
				line, err := budget.ParseCost(costing.Task, s.Check, code, output)
				if err != nil {
					return nil, fmt.Errorf("next: %w", err)
				}
				encoded, err := json.Marshal(line)
				if err != nil {
					return nil, err
				}
				if err := files.Update(statsPath, func(data []byte) ([]byte, error) { return append(append(data, encoded...), '\n'), nil }); err != nil {
					return nil, err
				}
			}
			judged, err := files.Optional(statsPath)
			if err != nil {
				return nil, err
			}
			state.Standing, state.Costs = budget.Reviewing(budget.ParseStats(judged), options.WorkflowReview), budget.Judged{}
			return act(next.Start(state, s.Opened))
		case next.Settled:
			return s.State, nil
		case next.Passed:
			if _, err := gh("pr", "merge", strconv.Itoa(pr.Number), "--"+options.Merge); err != nil {
				return nil, fmt.Errorf("next: %w", err)
			}
			merged := budget.At{Time: time.Now()}
			return next.Merged{Branch: s.Branch, Times: budget.TaskMerged{Lead: budget.Elapsed(s.Created, merged), PR: budget.Elapsed(s.Opened, merged), CI: s.CI}}, nil
		case next.Concluding:
			for _, line := range s.Judged {
				encoded, err := json.Marshal(line)
				if err != nil {
					return nil, err
				}
				if err := files.Update(statsPath, func(data []byte) ([]byte, error) { return append(append(data, encoded...), '\n'), nil }); err != nil {
					return nil, err
				}
			}
			return act(s.Then)
		case next.DueReview:
			encoded, err := json.Marshal(budget.StatLine{Review: "workflow", Raised: s.Raised})
			if err != nil {
				return nil, err
			}
			if err := files.Update(statsPath, func(data []byte) ([]byte, error) { return append(append(data, encoded...), '\n'), nil }); err != nil {
				return nil, err
			}
			branches, err := repo.Branches()
			if err != nil {
				return nil, err
			}
			announced, err := json.Marshal(budget.Announced{Kind: "workflow", Known: branches})
			if err != nil {
				return nil, err
			}
			if err := files.Update(openingPath, func([]byte) ([]byte, error) { return announced, nil }); err != nil {
				return nil, err
			}
			return s.Review, nil
		case next.Escalating:
			recorded, err := files.Optional(issuesPath)
			if err != nil {
				return nil, err
			}
			handed := question.Escalate(s.Due, question.Records(recorded), state.Source)
			created, err := gh("issue", "create", "--title", handed.Title, "--body", handed.Body)
			if err != nil {
				return nil, fmt.Errorf("next: %w", err)
			}
			issue := strings.TrimSpace(string(created))
			entry, err := json.Marshal(question.Record{Issue: issue, Kind: question.Escalated, Task: branch})
			if err != nil {
				return nil, err
			}
			if err := files.Update(issuesPath, func(data []byte) ([]byte, error) { return append(append(data, entry...), '\n'), nil }); err != nil {
				return nil, err
			}
			encoded, err := json.Marshal(budget.StatLine{Review: "human", Raised: s.Due.Raised, Issue: issue})
			if err != nil {
				return nil, err
			}
			if err := files.Update(statsPath, func(data []byte) ([]byte, error) { return append(append(data, encoded...), '\n'), nil }); err != nil {
				return nil, err
			}
			return next.Blocked{Questions: []string{issue}}, nil
		case next.NoSource:
			return nil, fmt.Errorf("next: the task source %q is not set or not found; set [orchestrator] tasks in .shampoo/settings.toml", s.Source)
		case next.Stalled:
			return nil, fmt.Errorf("next: %s has waited for its checks since %s, longer than [orchestrator] max-wait-minutes (%d)", s.Branch, s.Since.Format(time.RFC3339), int(s.MaxWait.Minutes()))
		}
		return nil, fmt.Errorf("next: unknown observation %T", observed)
	}
	settled, err := act(next.Parse(state))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	switch next.ParseNews(lines, branch, settled, now).(type) {
	case next.Nothing:
	case next.Noted:
		err := files.Update(ledgerPath, func(data []byte) ([]byte, error) {
			switch news := next.ParseNews(budget.ParseLedger(data), branch, settled, now).(type) {
			case next.Nothing:
			case next.Noted:
				encoded, err := json.Marshal(budget.Line{Task: branch, Transition: budget.Observed, Facts: news.Facts})
				if err != nil {
					return nil, err
				}
				return append(append(data, encoded...), '\n'), nil
			}
			return data, nil
		})
		if err != nil {
			return nil, err
		}
	}
	return settled, nil
}

func Policies(dir string) ([]policy.Policy, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return nil, err
	}
	sources, err := files.Read(filepath.Join(repo.Root, ".shampoo", "policies"), ".toml")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var policies []policy.Policy
	for _, source := range sources {
		parsed, err := policy.Parse(source.Name, source.Data)
		if err != nil {
			return nil, err
		}
		policies = append(policies, parsed)
	}
	return policies, nil
}

func Ask(dir string, input io.Reader) (string, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(input)
	if err != nil {
		return "", err
	}
	asked, err := question.Parse(data)
	if err != nil {
		return "", err
	}
	branch, err := repo.Branch()
	if err != nil {
		return "", err
	}
	commit, err := repo.Head()
	if err != nil {
		return "", err
	}
	base, err := repo.Base()
	if err != nil {
		return "", err
	}
	tree, err := repo.Snapshot()
	if err != nil {
		return "", err
	}
	changed, err := repo.Changed(base, tree)
	if err != nil {
		return "", err
	}
	issue := question.Ask(asked, question.Work{Branch: branch, Commit: commit, Changed: changed})
	cmd := exec.Command("gh", "issue", "create", "--title", issue.Title, "--body", issue.Body)
	cmd.Dir = repo.Root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gh issue create: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	url := strings.TrimSpace(string(out))
	entry, err := json.Marshal(question.Record{Issue: url, Kind: question.Asked, Task: branch})
	if err != nil {
		return "", err
	}
	if err := files.Update(filepath.Join(repo.CommonDir, "shampoo", "issues.jsonl"), func(data []byte) ([]byte, error) { return append(append(data, entry...), '\n'), nil }); err != nil {
		return "", err
	}
	encoded, err := json.Marshal(budget.Line{Run: rand.Text(), Task: branch, Transition: "ask", Outcome: rule.Question})
	if err != nil {
		return "", err
	}
	err = files.Update(filepath.Join(repo.CommonDir, "shampoo", "ledger.jsonl"), func(ledger []byte) ([]byte, error) {
		return append(append(ledger, encoded...), '\n'), nil
	})
	return url, err
}

func Review(dir string, input io.Reader) (rule.Outcome, string, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	policies, err := Policies(repo.Root)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	data, err := io.ReadAll(input)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	configured, err := files.Optional(filepath.Join(repo.Root, ".shampoo", "settings.toml"))
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	options, err := settings.Parse(configured)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	base, err := repo.Base()
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	tree, err := repo.Snapshot()
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	patch, err := repo.Patch(base, tree)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	commits, err := repo.Commits()
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	branch, err := repo.Branch()
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	reviewed, err := files.Optional(filepath.Join(repo.GitDir, "shampoo", "review.json"))
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	previous, err := next.ParseRecord(reviewed)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	spans := previous.Spans(branch, base, tree)
	before, err := repo.Patch(spans.Before.From, spans.Before.To)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	since, err := repo.Patch(spans.Since.From, spans.Since.To)
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	checks := map[bool][]review.Check{true: {review.Late(review.ParseChange(before, nil), review.ParseChange(since, nil))}}[options.NoLateMust]
	findings, err := review.Parse(data, review.Rules{Policies: policies, MaxLength: options.MaxCommentLength, Change: review.ParseChange(patch, commits), Checks: checks, Severities: options.Severities, Previous: spans.Findings})
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	commit, err := repo.Head()
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	encoded, err := json.Marshal(next.Record{Branch: branch, Tree: tree, Commit: commit, Findings: findings})
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	if err := files.Update(filepath.Join(repo.GitDir, "shampoo", "review.json"), func([]byte) ([]byte, error) { return encoded, nil }); err != nil {
		return rule.WorkflowFailure, "", err
	}
	run := rand.Text()
	limit := budget.Reviews{Attempts: options.ReviewAttempts, Max: options.MaxReviews}
	var lines []budget.Line
	err = files.Update(filepath.Join(repo.CommonDir, "shampoo", "ledger.jsonl"), func(ledger []byte) ([]byte, error) {
		for _, line := range budget.Reviewed(ledger, run, branch, findings, limit, time.Now()) {
			encoded, err := json.Marshal(line)
			if err != nil {
				return nil, err
			}
			ledger = append(append(ledger, encoded...), '\n')
		}
		lines = budget.ParseLedger(ledger)
		return ledger, nil
	})
	if err != nil {
		return rule.WorkflowFailure, "", err
	}
	return next.Reviewed(branch, findings, budget.Converge(lines, branch, limit, options.RepairAttempts))
}

func Resolve(dir string, id int, resolution review.Resolution) error {
	repo, err := git.Open(dir)
	if err != nil {
		return err
	}
	branch, err := repo.Branch()
	if err != nil {
		return err
	}
	err = files.Update(filepath.Join(repo.GitDir, "shampoo", "review.json"), func(data []byte) ([]byte, error) {
		record, err := next.ParseRecord(data)
		if err != nil {
			return nil, err
		}
		resolved, err := record.Resolved(branch, id, resolution)
		if err != nil {
			return nil, err
		}
		return json.Marshal(resolved)
	})
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(budget.Line{Task: branch, Transition: budget.Observed, Facts: budget.Facts{budget.FindingResolved{ID: id, Resolution: resolution}}})
	if err != nil {
		return err
	}
	return files.Update(filepath.Join(repo.CommonDir, "shampoo", "ledger.jsonl"), func(ledger []byte) ([]byte, error) {
		return append(append(ledger, encoded...), '\n'), nil
	})
}

func Dispute(dir string, id int, stdin io.Reader) error {
	repo, err := git.Open(dir)
	if err != nil {
		return err
	}
	data, err := files.Optional(filepath.Join(repo.Root, ".shampoo", "settings.toml"))
	if err != nil {
		return err
	}
	options, err := settings.Parse(data)
	if err != nil {
		return err
	}
	input, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	dispute, err := review.ParseDispute(input, options.MaxCommentLength)
	if err != nil {
		return err
	}
	branch, err := repo.Branch()
	if err != nil {
		return err
	}
	err = files.Update(filepath.Join(repo.GitDir, "shampoo", "review.json"), func(data []byte) ([]byte, error) {
		record, err := next.ParseRecord(data)
		if err != nil {
			return nil, err
		}
		disputed, err := record.Disputed(branch, id, dispute)
		if err != nil {
			return nil, err
		}
		return json.Marshal(disputed)
	})
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(budget.Line{Task: branch, Transition: budget.Observed, Facts: budget.Facts{budget.FindingDisputed{ID: id}}})
	if err != nil {
		return err
	}
	return files.Update(filepath.Join(repo.CommonDir, "shampoo", "ledger.jsonl"), func(ledger []byte) ([]byte, error) {
		return append(append(ledger, encoded...), '\n'), nil
	})
}

type Setup struct {
	Written []string `json:"written"`
	Kept    []string `json:"kept"`
}

func Init(dir string, input io.Reader) (Setup, string, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return Setup{}, "", err
	}
	data, err := io.ReadAll(input)
	if err != nil {
		return Setup{}, "", err
	}
	plan, err := setup.Parse(data)
	if err != nil {
		return Setup{}, "", err
	}
	written, err := setup.Files(plan)
	if err != nil {
		return Setup{}, "", err
	}
	report := Setup{Written: []string{}, Kept: []string{}}
	for _, file := range written {
		path := filepath.Join(repo.Root, file.Path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return report, "", err
		}
		created, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, fs.ErrExist) {
			report.Kept = append(report.Kept, file.Path)
			continue
		}
		if err != nil {
			return report, "", err
		}
		_, err = created.Write(file.Data)
		if err := errors.Join(err, created.Close()); err != nil {
			return report, "", err
		}
		report.Written = append(report.Written, file.Path)
	}
	policies, err := Policies(repo.Root)
	if err != nil {
		return report, "", err
	}
	return report, setup.Notice(policies), nil
}
