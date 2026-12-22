//go:build small

package question

import (
	"crypto/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestGivenTexts(t *testing.T) {
	text := rand.Text()
	names := []string{"title", "background", "decision", "alternatives", "tradeoffs"}
	tests := []struct {
		name  string
		given any
		want  func(field string) []string
	}{
		{name: "when givenTexts with a text then returns no problem", given: " " + text + "\n", want: func(string) []string { return nil }},
		{name: "when givenTexts with null then returns it as missing", given: nil, want: func(field string) []string { return []string{field + " is missing"} }},
		{name: "when givenTexts with only space then returns it as empty", given: " \n", want: func(field string) []string { return []string{field + " is empty"} }},
		{name: "when givenTexts with a number then returns it as not a string", given: 1.0, want: func(field string) []string { return []string{field + " is not a string"} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, field := range names {
				property := func(other Question) bool {
					fields := map[string]any{"title": "x" + other.Title, "background": "x" + other.Background, "decision": "x" + other.Decision, "alternatives": "x" + other.Alternatives, "tradeoffs": "x" + other.Tradeoffs, "references": nil}
					fields[field] = tt.given

					return reflect.DeepEqual(givenTexts(draft{fields: fields}), tt.want(field))
				}
				if err := quick.Check(property, nil); err != nil {
					t.Errorf("%s: %v", field, err)
				}
			}
		})
	}
}

func TestOneLineTitle(t *testing.T) {
	first, second := rand.Text(), rand.Text()
	tests := []struct {
		name  string
		title string
		want  []string
	}{
		{name: "when oneLineTitle with one line then returns no problem", title: first + " " + second, want: nil},
		{name: "when oneLineTitle with a line feed then returns the problem", title: first + "\n" + second, want: []string{"title has more than one line"}},
		{name: "when oneLineTitle with a carriage return then returns the problem", title: first + "\r" + second, want: []string{"title has more than one line"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(other Question) bool {
				other.Title = tt.title

				return reflect.DeepEqual(oneLineTitle(draft{question: other}), tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestShortTitle(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  []string
	}{
		{name: "when shortTitle with as many characters as allowed then returns no problem", title: strings.Repeat("あ", 72), want: nil},
		{name: "when shortTitle with one character more than allowed then returns the problem", title: strings.Repeat("あ", 73), want: []string{"title has 73 characters, more than 72"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(other Question) bool {
				other.Title = tt.title

				return reflect.DeepEqual(shortTitle(draft{question: other}), tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestGivenReferences(t *testing.T) {
	first, second := rand.Text(), rand.Text()
	tests := []struct {
		name  string
		given any
		want  []string
	}{
		{name: "when givenReferences with references then returns no problem", given: []any{first, " " + second}, want: nil},
		{name: "when givenReferences with null then returns it as missing", given: nil, want: []string{"references is missing"}},
		{name: "when givenReferences with an empty list then returns it as empty", given: []any{}, want: []string{"references is empty"}},
		{name: "when givenReferences with a string then returns it as not a list", given: first, want: []string{"references is not a list of strings"}},
		{name: "when givenReferences with a number in the list then returns it as not a list of strings", given: []any{first, 1.0}, want: []string{"references is not a list of strings"}},
		{name: "when givenReferences with an entry of only space then returns it as an empty entry", given: []any{first, " \n"}, want: []string{"references has an empty entry"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(other Question) bool {
				fields := map[string]any{"title": "x" + other.Title, "background": "x" + other.Background, "decision": "x" + other.Decision, "alternatives": "x" + other.Alternatives, "tradeoffs": "x" + other.Tradeoffs, "references": tt.given}

				return reflect.DeepEqual(givenReferences(draft{fields: fields}), tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestKnownFields(t *testing.T) {
	tests := []struct {
		name    string
		unknown []string
		want    []string
	}{
		{name: "when knownFields with every field then returns no problem", unknown: nil, want: nil},
		{name: "when knownFields with unknown fields then returns each in order", unknown: []string{"z", "Title"}, want: []string{"\"Title\" is not a field", "\"z\" is not a field"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(other Question) bool {
				fields := map[string]any{"title": "x" + other.Title, "background": "x" + other.Background, "decision": "x" + other.Decision, "alternatives": "x" + other.Alternatives, "tradeoffs": "x" + other.Tradeoffs, "references": other.References}
				for _, name := range tt.unknown {
					fields[name] = other.Title
				}

				return reflect.DeepEqual(knownFields(draft{fields: fields}), tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestBoundedText(t *testing.T) {
	tests := []struct {
		name       string
		references []string
		texts      string
		want       []string
	}{
		{name: "when boundedText with one reference and as many bytes as allowed then returns no problem", references: []string{"r"}, texts: strings.Repeat("b", 39703), want: nil},
		{name: "when boundedText with one reference and one byte more than allowed then returns the problem", references: []string{"r"}, texts: strings.Repeat("b", 39704), want: []string{"the question takes 40001 bytes of an issue, more than 40000"}},
		{name: "when boundedText with many references and as many bytes as allowed then returns no problem", references: make([]string, 10000), texts: strings.Repeat("b", 9707), want: nil},
		{name: "when boundedText with many references and one byte more than allowed then returns the problem", references: make([]string, 10000), texts: strings.Repeat("b", 9708), want: []string{"the question takes 40001 bytes of an issue, more than 40000"}},
		{name: "when boundedText with a reference of two lines and as many bytes as allowed then returns no problem", references: []string{"a\nb"}, texts: strings.Repeat("b", 39699), want: nil},
		{name: "when boundedText with a reference of two lines and one byte more than allowed then returns the problem", references: []string{"a\nb"}, texts: strings.Repeat("b", 39700), want: []string{"the question takes 40001 bytes of an issue, more than 40000"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(other Question) bool {
				other.References = tt.references
				other.Background = tt.texts[len(other.Decision+other.Alternatives+other.Tradeoffs):]

				return reflect.DeepEqual(boundedText(draft{question: other}), tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
