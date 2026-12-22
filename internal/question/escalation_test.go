//go:build small

package question

import (
	"crypto/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/toms74209200/shampoo/internal/budget"
	"github.com/toms74209200/shampoo/internal/settings"
	"github.com/toms74209200/shampoo/internal/usage"
)

func TestEscalate(t *testing.T) {
	tests := []struct {
		name    string
		due     budget.Escalate
		records []Record
		source  string
		has     []string
		lacks   []string
	}{
		{
			name:   "when Escalate with reviews that failed then returns the limits and what to do",
			due:    budget.Escalate{Failed: 4, Limits: settings.WorkflowReview{Tasks: 20, MaxQuestions: 1, MaxFailedAttempts: 3}, Merged: 9, Asked: []budget.MergedTask{{Task: "a"}, {Task: "b"}}},
			source: "todo.md",
			has:    []string{"- Failed reviews in a row: 4 (`max-failed-attempts` allows 3)\n", "- Merged tasks counted: 9 (those since the latest review, the latest 20 at most)\n", "| asked a human | 2 | at most 1 (`max-questions`) |\n", "| repaired the harness | 0 | at most 0 (`max-repairs`) |\n", "| the cost check found costly | 0 | at most 0 |\n", ".shampoo/policies/", "`todo.md`, the task source", "close this issue"},
		},
		{
			name:    "when Escalate with a task that asked then returns its questions of the records and no other section",
			due:     budget.Escalate{Asked: []budget.MergedTask{{Task: "a", Questions: 2}}},
			records: []Record{{Issue: "u1", Kind: Kind("question"), Task: "a"}, {Issue: "u2", Kind: Kind("question"), Task: "b"}, {Issue: "u3", Kind: Kind("workflow"), Task: "a"}, {Issue: "u4", Kind: Kind("question"), Task: "a"}},
			has:     []string{"\n## Tasks that asked a human\n\n- `a`, questions: 2\n  - u1\n  - u4\n"},
			lacks:   []string{"u2", "u3", "## Tasks that repaired", "## Tasks the cost check"},
		},
		{
			name:  "when Escalate with a task that repaired then returns its violations and findings sorted",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: "a", Repairs: 2, Violations: map[string]int{"tests": 1, "lint": 3}, Findings: map[string]int{"functions": 4}}}},
			has:   []string{"\n## Tasks that repaired the harness\n\n- `a`, repairs: 2\n  - violations by rule: `lint` 3, `tests` 1\n  - `must` findings by policy: `functions` 4\n"},
			lacks: []string{"## Tasks that asked", "no violation"},
		},
		{
			name:  "when Escalate with a task that repaired with violations only then returns them",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: "a", Repairs: 1, Violations: map[string]int{"lint": 3}}}},
			has:   []string{"- `a`, repairs: 1\n  - violations by rule: `lint` 3\n"},
			lacks: []string{"no violation", "findings by policy"},
		},
		{
			name:  "when Escalate with a task that repaired with findings only then returns them",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: "a", Repairs: 1, Findings: map[string]int{"functions": 4}}}},
			has:   []string{"- `a`, repairs: 1\n  - `must` findings by policy: `functions` 4\n"},
			lacks: []string{"no violation", "violations by rule"},
		},
		{
			name:  "when Escalate with a task that repaired without a violation then returns why",
			due:   budget.Escalate{Repaired: []budget.MergedTask{{Task: "a", Repairs: 1}}},
			has:   []string{"- `a`, repairs: 1\n  - no violation or finding recorded, so a check was slow or misbehaved\n"},
			lacks: []string{"violations by rule"},
		},
		{
			name:  "when Escalate with a costly task then returns its tokens and the output of the check",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Task: budget.MergedTask{Task: "a", Spent: budget.Measured{Tokens: usage.Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Changed: 5}}, Check: "cost", Output: "5 times\x00\n"}}},
			has:   []string{"\n## Tasks the cost check found costly\n\n### `a`\n\n- Changed lines: 5\n- Tokens: 1 input, 2 cache creation, 3 cache read, 4 output\n- Check: `cost`, which printed:\n\n```\n5 times\n```\n"},
			lacks: []string{"\x00"},
		},
		{
			name:  "when Escalate with a costly task not measured and a silent check then returns that neither is known",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Task: budget.MergedTask{Task: "a", Spent: budget.Unmeasured{}}, Check: "cost", Output: "\n"}}},
			has:   []string{"- Changed lines and tokens: not recorded\n- Check: `cost`, which printed nothing\n"},
			lacks: []string{"Changed lines: ", "```"},
		},
		{
			name: "when Escalate with an output holding a fence then returns it in a longer one",
			due:  budget.Escalate{Costly: []budget.CostlyTask{{Check: "cost", Output: "```\nx\n```"}}},
			has:  []string{"\n````\n```\nx\n```\n````\n"},
		},
		{
			name:  "when Escalate with an output as long as shown then returns it whole",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Check: "cost", Output: strings.Repeat("x", 2000)}}},
			has:   []string{"which printed:\n\n```\n" + strings.Repeat("x", 2000) + "\n```\n"},
			lacks: []string{"the first"},
		},
		{
			name:  "when Escalate with a long output then returns its first bytes in whole characters",
			due:   budget.Escalate{Costly: []budget.CostlyTask{{Check: "cost", Output: strings.Repeat("あ", 1000)}}},
			has:   []string{"which printed (the first 2000 of 3000 bytes):\n\n```\n" + strings.Repeat("あ", 666) + "\n```\n"},
			lacks: []string{strings.Repeat("あ", 667)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Escalate(tt.due, tt.records, tt.source)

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
	source := rand.Text()
	tests := []struct {
		name   string
		due    budget.Escalate
		most   int
		has    string
		ending string
	}{
		{name: "when Escalate with more tasks than an issue holds then returns the body cut after what to do", due: budget.Escalate{Asked: []budget.MergedTask{{Task: strings.Repeat("あ", 30000)}}}, most: 65536, has: "\n## What to do\n", ending: "あ\n\nThe rest is cut: it is longer than an issue holds.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Escalate(tt.due, nil, source)

			if len(got.Body) > tt.most || !utf8.ValidString(got.Body) || !strings.Contains(got.Body, tt.has) || !strings.HasSuffix(got.Body, tt.ending) {
				t.Errorf("got %d bytes %q, want at most %d with %q ending with %q", len(got.Body), got.Body, tt.most, tt.has, tt.ending)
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
		{name: "when Escalate with as many bytes as an issue is given then returns the body whole", size: 60000, fill: "x", ending: "x`, questions: 0\n"},
		{name: "when Escalate with one byte more than an issue is given then returns the body cut", size: 60001, fill: "x", ending: "x`, questions: 0\n\nThe rest is cut: it is longer than an issue holds.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			empty := Escalate(budget.Escalate{Asked: []budget.MergedTask{{}}}, nil, source)
			task := strings.Repeat(tt.fill, tt.size-len(empty.Body))

			got := Escalate(budget.Escalate{Asked: []budget.MergedTask{{Task: task}}}, nil, source)

			if !strings.HasSuffix(got.Body, tt.ending) {
				t.Errorf("got %d bytes %q, want them to end with %q", len(got.Body), got.Body, tt.ending)
			}
		})
	}
}
