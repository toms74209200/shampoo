//go:build small

package question

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		data string
		work Work
		want Issue
	}{
		{
			name: "when Parse with every field then returns the issue with the state of the work",
			data: `{"title": " How to merge? ", "background": "PRs pile up", "decision": "Merge by squash\nfor history", "alternatives": "A merge commit", "tradeoffs": "A linear history", "references": ["main.go:3", " #12\nthe first "]}`,
			work: Work{Branch: "task-a", Commit: "c0", Changed: []string{"main.go", "docs/a b.md"}},
			want: Issue{Title: "How to merge?", Body: "## Background\n\nPRs pile up\n\n## Decision\n\nMerge by squash\nfor history\n\n## Alternatives\n\nA merge commit\n\n## Trade-offs\n\nA linear history\n\n## References\n\n- main.go:3\n- #12\n  the first\n\n## State of the work when asked\n\n- Branch: `task-a`\n- Commit: c0\n- Changed files: 2\n  - `main.go`\n  - `docs/a b.md`\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
		{
			name: "when Parse with nothing changed then returns the issue saying so",
			data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`,
			work: Work{Branch: "main", Commit: "c0"},
			want: Issue{Title: "t", Body: "## Background\n\nb\n\n## Decision\n\nd\n\n## Alternatives\n\na\n\n## Trade-offs\n\no\n\n## References\n\n- r\n\n## State of the work when asked\n\n- Branch: `main`\n- Commit: c0\n- Changed files: none yet\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
		{
			name: "when Parse with more changed files than listed then returns the issue with the number of the others",
			data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`,
			work: Work{Branch: "task-a", Commit: "c0", Changed: strings.Fields(strings.Repeat("f ", 22))},
			want: Issue{Title: "t", Body: "## Background\n\nb\n\n## Decision\n\nd\n\n## Alternatives\n\na\n\n## Trade-offs\n\no\n\n## References\n\n- r\n\n## State of the work when asked\n\n- Branch: `task-a`\n- Commit: c0\n- Changed files: 22\n" + strings.Repeat("  - `f`\n", 20) + "  - and 2 more\n\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data), tt.work)

			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{name: "when Parse with an empty object then returns an error naming every field", data: `{}`, want: "invalid question: title is missing; background is missing; decision is missing; alternatives is missing; tradeoffs is missing; references is missing"},
		{name: "when Parse with fields that are empty or of another type then returns an error naming each", data: `{"title": 1, "background": " ", "decision": null, "alternatives": ["a"], "tradeoffs": "o", "references": "r"}`, want: "invalid question: title is not a string; background is empty; decision is empty; alternatives is not a string; references is not a list of strings"},
		{name: "when Parse with a long title of two lines then returns an error with both", data: `{"title": "a\n` + strings.Repeat("あ", 71) + `", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`, want: "invalid question: title has more than one line; title has 73 characters, more than 72"},
		{name: "when Parse with no reference then returns an error", data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": []}`, want: "invalid question: references is empty"},
		{name: "when Parse with an empty reference then returns an error", data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r", " "]}`, want: "invalid question: references has an empty entry"},
		{name: "when Parse with unknown fields then returns an error naming each", data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"], "z": 1, "Title": "t"}`, want: "invalid question: \"Title\" is not a field; \"z\" is not a field"},
		{name: "when Parse with invalid JSON then returns an error", data: `{"title"`, want: "invalid question: not a JSON object: unexpected end of JSON input"},
		{name: "when Parse with more than an issue holds then returns an error", data: `{"title": "t", "background": "` + strings.Repeat("b", 60000) + `", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`, want: "invalid question: the issue would have 60300 bytes, more than 60000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data), Work{})

			if err == nil || err.Error() != tt.want {
				t.Errorf("got %#v, %v, want the error %s", got, err, tt.want)
			}
		})
	}
}
