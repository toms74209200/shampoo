//go:build small

package question

import (
	"fmt"
	"strings"
	"testing"
	"testing/quick"
)

func TestAsk(t *testing.T) {
	tests := []struct {
		name       string
		references []string
		changed    []string
		body       string
	}{
		{
			name:       "when Ask with changed files then returns the issue with them",
			references: nil,
			changed:    []string{"main.go", "docs/a b.md"},
			body:       "## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n- Changed files: 2\n  - `main.go`\n  - `docs/a b.md`\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n",
		},
		{
			name:       "when Ask with references then returns the issue with each in its list entry",
			references: []string{"main.go:3", "#12\nthe first"},
			changed:    nil,
			body:       "## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n- main.go:3\n- #12\n  the first\n\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n- Changed files: none yet\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n",
		},
		{
			name:       "when Ask with as many changed files as listed then returns the issue with each",
			references: nil,
			changed:    strings.Fields(strings.Repeat("f ", 20)),
			body:       "## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n- Changed files: 20\n" + strings.Repeat("  - `f`\n", 20) + "\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n",
		},
		{
			name:       "when Ask with more changed files than listed then returns the issue with the number of the others",
			references: nil,
			changed:    strings.Fields(strings.Repeat("f ", 21)),
			body:       "## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n- Changed files: 21\n" + strings.Repeat("  - `f`\n", 20) + "  - and 1 more\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n",
		},
		{
			name:       "when Ask with paths as long as listed then returns the issue with each",
			references: nil,
			changed:    []string{strings.Repeat("p", 7493), strings.Repeat("p", 7493)},
			body:       "## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n- Changed files: 2\n  - `" + strings.Repeat("p", 7493) + "`\n  - `" + strings.Repeat("p", 7493) + "`\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n",
		},
		{
			name:       "when Ask with paths one byte longer than listed then returns the issue with the number of the others",
			references: nil,
			changed:    []string{strings.Repeat("p", 7493), strings.Repeat("p", 7494), "f"},
			body:       "## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n- Changed files: 3\n  - `" + strings.Repeat("p", 7493) + "`\n  - and 2 more\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(asked Question, branch, commit string) bool {
				asked.References = tt.references

				got := Ask(asked, Work{Branch: branch, Commit: commit, Changed: tt.changed})

				return got == Issue{Title: asked.Title, Body: fmt.Sprintf(tt.body, asked.Background, asked.Decision, asked.Alternatives, asked.Tradeoffs, branch, commit)}
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestAskLongest(t *testing.T) {
	tests := []struct {
		name     string
		question Question
		work     Work
		most     int
	}{
		{name: "when Ask with the longest question and long paths then returns a body that an issue holds", question: Question{Background: strings.Repeat("b", 39707)}, work: Work{Branch: strings.Repeat("b", 4096), Commit: strings.Repeat("c", 64), Changed: strings.Fields(strings.Repeat(strings.Repeat("p", 4096)+" ", 1000))}, most: 65536},
		{name: "when Ask with the longest question and many short paths then returns a body that an issue holds", question: Question{Background: strings.Repeat("b", 39707)}, work: Work{Branch: strings.Repeat("b", 4096), Commit: strings.Repeat("c", 64), Changed: strings.Fields(strings.Repeat("p ", 100000))}, most: 65536},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Ask(tt.question, tt.work)

			if len(got.Body) > tt.most {
				t.Errorf("got %d bytes, want at most %d", len(got.Body), tt.most)
			}
		})
	}
}
