//go:build small

package question

import (
	"strings"
	"testing"
)

func TestAsk(t *testing.T) {
	tests := []struct {
		name     string
		question Question
		work     Work
		want     Issue
	}{
		{
			name:     "when Ask with changed files then returns the issue with them",
			question: Question{Title: "How to merge?", Background: "PRs pile up", Decision: "Merge by squash\nfor history", Alternatives: "A merge commit", Tradeoffs: "A linear history", References: []string{"main.go:3", "#12\nthe first"}},
			work:     Work{Branch: "task-a", Commit: "c0", Changed: []string{"main.go", "docs/a b.md"}},
			want:     Issue{Title: "How to merge?", Body: "## Background\n\nPRs pile up\n\n## Decision\n\nMerge by squash\nfor history\n\n## Alternatives\n\nA merge commit\n\n## Trade-offs\n\nA linear history\n\n## References\n\n- main.go:3\n- #12\n  the first\n\n## State of the work when asked\n\n- Branch: `task-a`\n- Commit: c0\n- Changed files: 2\n  - `main.go`\n  - `docs/a b.md`\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
		{
			name: "when Ask with nothing changed then returns the issue saying so",
			work: Work{Branch: "main", Commit: "c0"},
			want: Issue{Body: "## Background\n\n\n\n## Decision\n\n\n\n## Alternatives\n\n\n\n## Trade-offs\n\n\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `main`\n- Commit: c0\n- Changed files: none yet\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
		{
			name: "when Ask with as many changed files as listed then returns the issue with each",
			work: Work{Branch: "task-a", Commit: "c0", Changed: strings.Fields(strings.Repeat("f ", 20))},
			want: Issue{Body: "## Background\n\n\n\n## Decision\n\n\n\n## Alternatives\n\n\n\n## Trade-offs\n\n\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `task-a`\n- Commit: c0\n- Changed files: 20\n" + strings.Repeat("  - `f`\n", 20) + "\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
		{
			name: "when Ask with more changed files than listed then returns the issue with the number of the others",
			work: Work{Branch: "task-a", Commit: "c0", Changed: strings.Fields(strings.Repeat("f ", 21))},
			want: Issue{Body: "## Background\n\n\n\n## Decision\n\n\n\n## Alternatives\n\n\n\n## Trade-offs\n\n\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `task-a`\n- Commit: c0\n- Changed files: 21\n" + strings.Repeat("  - `f`\n", 20) + "  - and 1 more\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Ask(tt.question, tt.work)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
