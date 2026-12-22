package question

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/toms74209200/shampoo/internal/budget"
)

const (
	maxOutput = 2000
	maxBody   = 60000
)

func Escalate(due budget.Escalate, records []Record, source string) Issue {
	body := fmt.Sprintf(`shampoo has agents review the workflow when too many merged tasks ask a human, repair the harness or cost too much. A review fails when the tasks merged after it exceed the limits again. Reviews keep failing, so a human must decide what to change. Until this issue is closed, shampoo hands no new task.

- Failed reviews in a row: %d (`+"`max-failed-attempts`"+` allows %d)
- Merged tasks counted: %d (those since the latest review, the latest %d at most)

| Merged tasks that | Count | Limit |
|---|---|---|
`, due.Failed, due.Limits.MaxFailedAttempts, due.Merged, due.Limits.Tasks)
	for _, row := range []struct {
		what  string
		count int
		limit int
		from  string
	}{
		{what: "asked a human", count: len(due.Asked), limit: due.Limits.MaxQuestions, from: " (`max-questions`)"},
		{what: "repaired the harness", count: len(due.Repaired), limit: due.Limits.MaxRepairs, from: " (`max-repairs`)"},
		{what: "the cost check found costly", count: len(due.Costly)},
	} {
		exceeded := map[bool]string{true: ", exceeded"}[row.count > row.limit]
		body += fmt.Sprintf("| %s | %d | %d%s%s |\n", row.what, row.count, row.limit, row.from, exceeded)
	}
	body += fmt.Sprintf(`
## What to do

Look for what the tasks below have in common, and change it:

- `+"`.shampoo/policies/`"+`: a policy that makes agents ask too often, or that can be read in two ways
- `+"`.shampoo/checks/` and `.shampoo/rules/`"+`: a check that fails when the work is right, is slow or misbehaves
- `+"`.shampoo/settings.toml`"+`: limits too tight for this project, under `+"`[state-machine.workflow-review]`"+`
- `+"`%s`"+`, the task source: tasks cut too large, or that leave decisions open

Then close this issue: the work goes on, and the tasks are counted afresh.
`, source)
	if len(due.Asked) > 0 {
		body += "\n## Tasks that asked a human\n\n"
	}
	for _, task := range due.Asked {
		body += fmt.Sprintf("- `%s`, questions: %d\n", task.Task, task.Questions)
		for _, record := range records {
			if record.Kind == Asked && record.Task == task.Task {
				body += "  - " + record.Issue + "\n"
			}
		}
	}
	if len(due.Repaired) > 0 {
		body += "\n## Tasks that repaired the harness\n\n"
	}
	for _, task := range due.Repaired {
		body += fmt.Sprintf("- `%s`, repairs: %d\n", task.Task, task.Repairs)
		if len(task.Violations)+len(task.Findings) == 0 {
			body += "  - no violation or finding recorded, so a check was slow or misbehaved\n"
		}
		for _, evidence := range []struct {
			what   string
			counts map[string]int
		}{{what: "violations by rule", counts: task.Violations}, {what: "`must` findings by policy", counts: task.Findings}} {
			var counted []string
			for _, id := range slices.Sorted(maps.Keys(evidence.counts)) {
				counted = append(counted, fmt.Sprintf("`%s` %d", id, evidence.counts[id]))
			}
			if len(counted) > 0 {
				body += "  - " + evidence.what + ": " + strings.Join(counted, ", ") + "\n"
			}
		}
	}
	if len(due.Costly) > 0 {
		body += "\n## Tasks the cost check found costly\n"
	}
	for _, costly := range due.Costly {
		body += fmt.Sprintf("\n### `%s`\n\n- Changed lines: %d\n", costly.Task.Task, costly.Task.Changed)
		if tokens := costly.Task.Tokens; tokens != nil {
			body += fmt.Sprintf("- Tokens: %d input, %d cache creation, %d cache read, %d output\n", tokens.Input, tokens.CacheCreation, tokens.CacheRead, tokens.Output)
		}
		output := strings.TrimSpace(strings.ReplaceAll(costly.Output, "\x00", ""))
		if output == "" {
			body += fmt.Sprintf("- Check: `%s`, which printed nothing\n", costly.Check)
			continue
		}
		cut := map[bool]string{true: fmt.Sprintf(" (the first %d of %d bytes)", maxOutput, len(output))}[len(output) > maxOutput]
		output = strings.ToValidUTF8(output[:min(len(output), maxOutput)], "")
		fence := "```"
		for strings.Contains(output, fence) {
			fence += "`"
		}
		body += fmt.Sprintf("- Check: `%s`, which printed%s:\n\n%s\n%s\n%s\n", costly.Check, cut, fence, output, fence)
	}
	if len(body) > maxBody {
		body = strings.ToValidUTF8(body[:maxBody], "") + "\n\nThe rest is cut: it is longer than an issue holds.\n"
	}
	return Issue{Title: fmt.Sprintf("Decide how to fix the workflow (failed reviews in a row: %d)", due.Failed), Body: body}
}
