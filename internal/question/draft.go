package question

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxTitle = 72
	maxAsked = 40000
)

type draft struct {
	fields   map[string]any
	question Question
}

func givenTexts(d draft) []string {
	var problems []string
	for _, name := range []string{"title", "background", "decision", "alternatives", "tradeoffs"} {
		switch given := d.fields[name].(type) {
		case nil:
			problems = append(problems, name+" is missing")
		case string:
			if strings.TrimSpace(given) == "" {
				problems = append(problems, name+" is empty")
			}
		default:
			problems = append(problems, name+" is not a string")
		}
	}
	return problems
}

func oneLineTitle(d draft) []string {
	if strings.ContainsAny(d.question.Title, "\r\n") {
		return []string{"title has more than one line"}
	}
	return nil
}

func shortTitle(d draft) []string {
	if length := utf8.RuneCountInString(d.question.Title); length > maxTitle {
		return []string{fmt.Sprintf("title has %d characters, more than %d", length, maxTitle)}
	}
	return nil
}

func givenReferences(d draft) []string {
	switch given := d.fields["references"].(type) {
	case nil:
		return []string{"references is missing"}
	case []any:
		if len(given) == 0 {
			return []string{"references is empty"}
		}
		for _, entry := range given {
			reference, isText := entry.(string)
			if !isText {
				return []string{"references is not a list of strings"}
			}
			if strings.TrimSpace(reference) == "" {
				return []string{"references has an empty entry"}
			}
		}
		return nil
	default:
		return []string{"references is not a list of strings"}
	}
}

func knownFields(d draft) []string {
	known := []string{"title", "background", "decision", "alternatives", "tradeoffs", "references"}
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(d.fields)) {
		if !slices.Contains(known, name) {
			problems = append(problems, fmt.Sprintf("%q is not a field", name))
		}
	}
	return problems
}

func boundedText(d draft) []string {
	if size := len(d.question.Title + d.question.Background + d.question.Decision + d.question.Alternatives + d.question.Tradeoffs + strings.Join(d.question.References, "")); size > maxAsked {
		return []string{fmt.Sprintf("the fields have %d bytes together, more than %d", size, maxAsked)}
	}
	return nil
}
