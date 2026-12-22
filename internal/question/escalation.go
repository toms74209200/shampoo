package question

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/toms74209200/shampoo/internal/budget"
)

const (
	maxOutput = 2000
	maxBody   = 60000
)

func Escalate(due budget.Escalate, records []Record, source string) Issue {
	body := fmt.Sprintf(`shampoo has agents review the workflow when too many merged tasks ask a human, repair the harness or cost too much. A review fails when it did not improve what it was raised for. Reviews keep failing, so a human must decide what to change. Until this issue is closed, shampoo hands no new task.

- Failed reviews in a row: %d (`+"`max-failed-attempts`"+` allows %d)
- Merged tasks counted: %d (those since the latest review, the latest %d at most)

| Merged tasks that | Count | Limit |
|---|---|---|
| asked a human | %d | at most %d (`+"`max-questions`"+`) |
| repaired the harness | %d | at most %d (`+"`max-repairs`"+`) |
| the cost check found costly | %d | at most 0 |
`, len(due.Failed), due.Limits.MaxFailedAttempts, due.Merged, due.Limits.Tasks, len(due.Asked), due.Limits.MaxQuestions, len(due.Repaired), due.Limits.MaxRepairs, len(due.Costly))
	body += fmt.Sprintf(`
## What to do

Look for what the tasks below have in common, and change it:

- `+"`.shampoo/policies/`"+`: a policy that makes agents ask too often, or that can be read in two ways
- `+"`.shampoo/checks/` and `.shampoo/rules/`"+`: a check that fails when the work is right, is slow or misbehaves
- `+"`.shampoo/settings.toml`"+`: limits too tight for this project, under `+"`[state-machine.workflow-review]`"+`
- `+"`%s`"+`, the task source: tasks cut too large, or that leave decisions open

Then close this issue: the work goes on, and the tasks are counted afresh.
`, source)
	var failed, asked, repaired, costly []string
	for _, review := range due.Failed {
		entry := fmt.Sprintf("- Workflow review %d\n", review.Line.Of)
		for _, raise := range review.Raised {
			noun := map[bool]string{true: "task", false: "tasks"}[raise.Count == 1]
			entry += fmt.Sprintf("  - raised for %s: %d %s, at most %d\n", raise.For, raise.Count, noun, raise.Limit)
		}
		for _, outcome := range review.Line.Outcomes {
			entry += fmt.Sprintf("  - %s afterwards: %s\n", outcome.For, outcome.Verdict)
		}
		var compared []string
		for _, c := range review.Line.Effect {
			compared = append(compared, fmt.Sprintf("`%s` %s to %s, %s", c.Measure, strconv.FormatFloat(c.Before, 'f', -1, 64), strconv.FormatFloat(c.After, 'f', -1, 64), c.Verdict))
		}
		if len(compared) == 0 {
			compared = []string{"not known, since fewer than 10 tasks were merged before it or after it with no other review between"}
		}
		failed = append(failed, entry+"  - effect: "+strings.Join(compared, "; ")+"\n")
	}
	for _, task := range due.Asked {
		entry := fmt.Sprintf("- `%s`, questions: %d\n", task.Task, task.Questions)
		for _, record := range records {
			if record.Kind == Asked && record.Task == task.Task {
				entry += "  - " + record.Issue + "\n"
			}
		}
		asked = append(asked, entry)
	}
	for _, task := range due.Repaired {
		entry := fmt.Sprintf("- `%s`, repairs: %d\n", task.Task, task.Repairs)
		if len(task.Violations)+len(task.Findings) == 0 {
			entry += "  - no violation or finding recorded, so a check was slow or misbehaved\n"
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
				entry += "  - " + evidence.what + ": " + strings.Join(counted, ", ") + "\n"
			}
		}
		repaired = append(repaired, entry)
	}
	for _, found := range due.Costly {
		entry := fmt.Sprintf("### `%s`\n\n", found.Task.Task)
		switch spent := found.Task.Spent.(type) {
		case budget.Measured:
			entry += fmt.Sprintf("- Changed lines: %d\n- Tokens: %d input, %d cache creation, %d cache read, %d output\n", spent.Changed, spent.Tokens.Input, spent.Tokens.CacheCreation, spent.Tokens.CacheRead, spent.Tokens.Output)
		case budget.Unmeasured:
			entry += "- Changed lines and tokens: not recorded\n"
		}
		output := strings.TrimSpace(strings.ReplaceAll(found.Output, "\x00", ""))
		if output == "" {
			costly = append(costly, entry+fmt.Sprintf("- Check: `%s`, which printed nothing\n\n", found.Check))
			continue
		}
		cut := map[bool]string{true: fmt.Sprintf(" (the first %d of %d bytes)", maxOutput, len(output))}[len(output) > maxOutput]
		output = strings.ToValidUTF8(output[:min(len(output), maxOutput)], "")
		fence := "```"
		for strings.Contains(output, fence) {
			fence += "`"
		}
		costly = append(costly, entry+fmt.Sprintf("- Check: `%s`, which printed%s:\n\n%s\n%s\n%s\n\n", found.Check, cut, fence, output, fence))
	}
	for _, section := range []struct {
		heading string
		entries []string
	}{
		{heading: "Reviews that failed", entries: failed},
		{heading: "Tasks that asked a human", entries: asked},
		{heading: "Tasks that repaired the harness", entries: repaired},
		{heading: "Tasks the cost check found costly", entries: costly},
	} {
		if len(section.entries) == 0 {
			continue
		}
		body += "\n## " + section.heading + "\n\n"
		left := 0
		for _, entry := range section.entries {
			if len(body)+len(entry) > maxBody {
				left++
				continue
			}
			body += entry
		}
		if left > 0 {
			body += fmt.Sprintf("\nTasks left out here, since the issue would be too long: %d\n", left)
		}
	}
	return Issue{Title: fmt.Sprintf("Decide how to fix the workflow (failed reviews in a row: %d)", len(due.Failed)), Body: body}
}
