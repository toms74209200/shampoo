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
		want Question
	}{
		{name: "when Parse with every field then returns them trimmed", data: `{"title": " How to merge? ", "background": "PRs pile up\n", "decision": "Merge by squash\nfor history", "alternatives": " A merge commit", "tradeoffs": "A linear history", "references": ["main.go:3", " #12\nthe first "]}`, want: Question{Title: "How to merge?", Background: "PRs pile up", Decision: "Merge by squash\nfor history", Alternatives: "A merge commit", Tradeoffs: "A linear history", References: []string{"main.go:3", "#12\nthe first"}}},
		{name: "when Parse with a title as long as allowed then returns it", data: `{"title": "` + strings.Repeat("あ", 72) + `", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`, want: Question{Title: strings.Repeat("あ", 72), Background: "b", Decision: "d", Alternatives: "a", Tradeoffs: "o", References: []string{"r"}}},
		{name: "when Parse with as many bytes as allowed then returns them", data: `{"title": "t", "background": "` + strings.Repeat("b", 39995) + `", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`, want: Question{Title: "t", Background: strings.Repeat("b", 39995), Decision: "d", Alternatives: "a", Tradeoffs: "o", References: []string{"r"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data))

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
		{name: "when Parse with a carriage return in the title then returns an error", data: `{"title": "a\rb", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"]}`, want: "invalid question: title has more than one line"},
		{name: "when Parse with no reference then returns an error", data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": []}`, want: "invalid question: references is empty"},
		{name: "when Parse with an empty reference then returns an error", data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r", " "]}`, want: "invalid question: references has an empty entry"},
		{name: "when Parse with unknown fields then returns an error naming each", data: `{"title": "t", "background": "b", "decision": "d", "alternatives": "a", "tradeoffs": "o", "references": ["r"], "z": 1, "Title": "t"}`, want: "invalid question: \"Title\" is not a field; \"z\" is not a field"},
		{name: "when Parse with invalid JSON then returns an error", data: `{"title"`, want: "invalid question: not a JSON object: unexpected end of JSON input"},
		{name: "when Parse with more bytes than allowed over the fields then returns an error with those to fix", data: `{"title": "t", "background": "` + strings.Repeat("b", 20000) + `", "decision": "d", "alternatives": "a", "references": ["` + strings.Repeat("r", 19998) + `"]}`, want: "invalid question: tradeoffs is missing; the fields have 40001 bytes together, more than 40000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.data))

			if err == nil || err.Error() != tt.want {
				t.Errorf("got %#v, %v, want the error %s", got, err, tt.want)
			}
		})
	}
}
