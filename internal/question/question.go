package question

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

var ErrInvalid = errors.New("invalid question")

const (
	maxTitle = 72
	maxBytes = 40000
)

type Question struct {
	Title        string
	Background   string
	Decision     string
	Alternatives string
	Tradeoffs    string
	References   []string
}

func Parse(data []byte) (Question, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Question{}, fmt.Errorf("%w: not a JSON object: %v", ErrInvalid, err)
	}
	var problems []string
	texts := map[string]string{}
	size := 0
	for _, name := range []string{"title", "background", "decision", "alternatives", "tradeoffs"} {
		var text string
		raw, found := fields[name]
		err := json.Unmarshal(raw, &text)
		texts[name] = strings.TrimSpace(text)
		size += len(texts[name])
		switch {
		case !found:
			problems = append(problems, name+" is missing")
		case err != nil:
			problems = append(problems, name+" is not a string")
		case texts[name] == "":
			problems = append(problems, name+" is empty")
		}
	}
	if strings.ContainsAny(texts["title"], "\r\n") {
		problems = append(problems, "title has more than one line")
	}
	if length := utf8.RuneCountInString(texts["title"]); length > maxTitle {
		problems = append(problems, fmt.Sprintf("title has %d characters, more than %d", length, maxTitle))
	}
	var references []string
	raw, found := fields["references"]
	err := json.Unmarshal(raw, &references)
	for i, reference := range references {
		references[i] = strings.TrimSpace(reference)
		size += len(references[i])
	}
	switch {
	case !found:
		problems = append(problems, "references is missing")
	case err != nil:
		problems = append(problems, "references is not a list of strings")
	case len(references) == 0:
		problems = append(problems, "references is empty")
	case slices.Contains(references, ""):
		problems = append(problems, "references has an empty entry")
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if _, known := texts[name]; !known && name != "references" {
			problems = append(problems, fmt.Sprintf("%q is not a field", name))
		}
	}
	if size > maxBytes {
		problems = append(problems, fmt.Sprintf("the fields have %d bytes together, more than %d", size, maxBytes))
	}
	if len(problems) > 0 {
		return Question{}, fmt.Errorf("%w: %s", ErrInvalid, strings.Join(problems, "; "))
	}
	return Question{Title: texts["title"], Background: texts["background"], Decision: texts["decision"], Alternatives: texts["alternatives"], Tradeoffs: texts["tradeoffs"], References: references}, nil
}
