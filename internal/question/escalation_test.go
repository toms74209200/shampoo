//go:build small

package question

import (
	"crypto/rand"
	"slices"
	"strings"
	"testing"

	"github.com/toms74209200/shampoo/internal/budget"
	"github.com/toms74209200/shampoo/internal/settings"
	"github.com/toms74209200/shampoo/internal/usage"
)

func TestEscalate(t *testing.T) {
	task, other, check, source := rand.Text(), rand.Text(), rand.Text(), rand.Text()
	first, second, third, fourth := rand.Text(), rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name    string
		due     budget.Escalate
		records []Record
		has     []string
		lacks   []string
	}{
		{
			name: "when Escalate with reviews that failed then returns the limits and what to do",
			due:  budget.Escalate{Failed: 4, Limits: settings.WorkflowReview{Tasks: 20, MaxQuestions: 1, MaxFailedAttempts: 3}, Merged: 9, Asked: []budget.MergedTask{{Task: task}, {Task: other}}},
			has:  []string{"- Failed reviews in a row: 4 (`max-failed-attempts` allows 3)\n", "- Merged tasks counted: 9 (those since the latest review, the latest 20 at most)\n", "| asked a human | 2 | at most 1 (`max-questions`) |\n", "| repaired the harness | 0 | at most 0 (`max-repairs`) |\n", "| the cost check found costly | 0 | at most 0 |\n", ".shampoo/policies/", "`" + source + "`, the task source", "close this issue"},
		},
		{
			name:    "when Escalate with a task that asked then returns its questions of the records and no other section",
			due:     budget.Escalate{Asked: []budget.MergedTask{{Task: task, Questions: 2}}},
			records: []Record{{Issue: first, Kind: Kind("question"), Task: task}, {Issue: second, Kind: Kind("question"), Task: other}, {Issue: third, Kind: Kind("workflow"), Task: task}, {Issue: fourth, Kind: Kind("question"), Task: task}},
			has:     []string{"\n## Tasks that asked a human\n\n- `" + task + "`, questions: 2\n  - " + first + "\n  - " + fourth + "\n"},
			lacks:   []string{second, third, "## Tasks that repaired", "## Tasks the cost check"},
		},
		{
			name:  "when Escalate with a task that repaired then returns its violations and findings sorted",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: task, Repairs: 2, Violations: map[string]int{"tests": 1, "lint": 3}, Findings: map[string]int{"functions": 4}}}},
			has:   []string{"\n## Tasks that repaired the harness\n\n- `" + task + "`, repairs: 2\n  - violations by rule: `lint` 3, `tests` 1\n  - `must` findings by policy: `functions` 4\n"},
			lacks: []string{"## Tasks that asked", "no violation"},
		},
		{
			name:  "when Escalate with a task that repaired with violations only then returns them",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: task, Repairs: 1, Violations: map[string]int{"lint": 3}}}},
			has:   []string{"- `" + task + "`, repairs: 1\n  - violations by rule: `lint` 3\n"},
			lacks: []string{"no violation", "findings by policy"},
		},
		{
			name:  "when Escalate with a task that repaired with findings only then returns them",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: task, Repairs: 1, Findings: map[string]int{"functions": 4}}}},
			has:   []string{"- `" + task + "`, repairs: 1\n  - `must` findings by policy: `functions` 4\n"},
			lacks: []string{"no violation", "violations by rule"},
		},
		{
			name:  "when Escalate with a task that repaired without a violation then returns why",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: task, Repairs: 1}}},
			has:   []string{"- `" + task + "`, repairs: 1\n  - no violation or finding recorded, so a check was slow or misbehaved\n"},
			lacks: []string{"violations by rule"},
		},
		{
			name:  "when Escalate with a costly task then returns its tokens and the output of the check",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Task: budget.MergedTask{Task: task, Spent: budget.Measured{Tokens: usage.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Changed: 5}}, Check: check, Output: "5 times\x00\n"}}},
			has:   []string{"\n## Tasks the cost check found costly\n\n### `" + task + "`\n\n- Changed lines: 5\n- Tokens: 1 input, 2 cache creation, 3 cache read, 4 output\n- Check: `" + check + "`, which printed:\n\n```\n5 times\n```\n"},
			lacks: []string{"\x00"},
		},
		{
			name:  "when Escalate with a costly task not measured and a silent check then returns that neither is known",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Task: budget.MergedTask{Task: task, Spent: budget.Unmeasured{}}, Check: check, Output: "\n"}}},
			has:   []string{"- Changed lines and tokens: not recorded\n- Check: `" + check + "`, which printed nothing\n"},
			lacks: []string{"Changed lines: ", "```"},
		},
		{
			name: "when Escalate with an output holding a fence then returns it in a longer one",
			due:  budget.Escalate{Costly: []budget.CostlyTask{{Check: check, Output: "```\nx\n```"}}},
			has:  []string{"\n````\n```\nx\n```\n````\n"},
		},
		{
			name:  "when Escalate with an output as long as shown then returns it whole",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Check: check, Output: strings.Repeat("x", 2000)}}},
			has:   []string{"which printed:\n\n```\n" + strings.Repeat("x", 2000) + "\n```\n"},
			lacks: []string{"the first"},
		},
		{
			name:  "when Escalate with a long output then returns its first bytes in whole characters",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Check: check, Output: strings.Repeat("あ", 1000)}}},
			has:   []string{"which printed (the first 2000 of 3000 bytes):\n\n```\n" + strings.Repeat("あ", 666) + "\n```\n"},
			lacks: []string{strings.Repeat("あ", 667)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Escalate(tt.due, tt.records, source)

			for _, text := range tt.has {
				if !strings.Contains(got.Body, text) {
					t.Errorf("got %s, want it to contain %q", got.Body, text)
				}
			}
			for _, text := range tt.lacks {
				if strings.Contains(got.Body, text) {
					t.Errorf("got %s, want it not to contain %q", got.Body, text)
				}
			}
		})
	}
}

func TestEscalateTitle(t *testing.T) {
	source := rand.Text()
	tests := []struct {
		name string
		due  budget.Escalate
		want string
	}{
		{name: "when Escalate with failed reviews then returns a title with their number", due: budget.Escalate{Failed: 4}, want: "Decide how to fix the workflow (failed reviews in a row: 4)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Escalate(tt.due, nil, source)

			if got.Title != tt.want {
				t.Errorf("got %q, want %q", got.Title, tt.want)
			}
		})
	}
}

func TestEscalateLong(t *testing.T) {
	task, check, source := rand.Text(), rand.Text(), rand.Text()
	tests := []struct {
		name string
		due  budget.Escalate
		most int
		has  string
	}{
		{name: "when Escalate with entries too long for an issue then returns the others and the number left out", due: budget.Escalate{Asked: []budget.MergedTask{{Task: strings.Repeat("あ", 30000)}, {Task: task}, {Task: strings.Repeat("あ", 30000)}}}, most: 65536, has: "\n## Tasks that asked a human\n\n- `" + task + "`, questions: 0\n\nTasks left out here, since the issue would be too long: 2\n"},
		{name: "when Escalate with a section left out then returns the number and the next section", due: budget.Escalate{Asked: []budget.MergedTask{{Task: strings.Repeat("あ", 30000)}}, Repaired: []budget.MergedTask{{Task: task}}}, most: 65536, has: "too long: 1\n\n## Tasks that repaired the harness\n\n- `" + task + "`, repairs: 0\n"},
		{name: "when Escalate with more outputs than an issue holds then returns the number left out after a closed fence", due: budget.Escalate{Costly: slices.Repeat([]budget.CostlyTask{{Task: budget.MergedTask{Task: task}, Check: check, Output: strings.Repeat("x", 2000)}}, 40)}, most: 65536, has: "x\n```\n\n\nTasks left out here, since the issue would be too long: 13\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Escalate(tt.due, nil, source)

			if len(got.Body) > tt.most || !strings.Contains(got.Body, tt.has) {
				t.Errorf("got %d bytes ending with %q, want at most %d with %q", len(got.Body), got.Body[len(got.Body)-len(tt.has):], tt.most, tt.has)
			}
		})
	}
}

func TestEscalateFull(t *testing.T) {
	source := rand.Text()
	tests := []struct {
		name   string
		size   int
		fill   string
		ending string
	}{
		{name: "when Escalate with as many bytes as an issue is given then returns the task", size: 60000, fill: "x", ending: "x`, questions: 0\n"},
		{name: "when Escalate with one byte more than an issue is given then returns the task left out", size: 60001, fill: "x", ending: "\n## Tasks that asked a human\n\n\nTasks left out here, since the issue would be too long: 1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			empty := Escalate(budget.Escalate{Asked: []budget.MergedTask{{}}}, nil, source)
			task := strings.Repeat(tt.fill, tt.size-len(empty.Body))

			got := Escalate(budget.Escalate{Asked: []budget.MergedTask{{Task: task}}}, nil, source)

			if !strings.HasSuffix(got.Body, tt.ending) {
				t.Errorf("got %d bytes, want them to end with %q", len(got.Body), tt.ending)
			}
		})
	}
}
