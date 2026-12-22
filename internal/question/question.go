package question

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalid = errors.New("invalid question")

type Question struct {
	Title        string
	Background   string
	Decision     string
	Alternatives string
	Tradeoffs    string
	References   []string
}

func Parse(data []byte) (Question, error) {
	var d draft
	if err := json.Unmarshal(data, &d.fields); err != nil {
		return Question{}, fmt.Errorf("%w: not a JSON object: %v", ErrInvalid, err)
	}
	for name, text := range map[string]*string{"title": &d.question.Title, "background": &d.question.Background, "decision": &d.question.Decision, "alternatives": &d.question.Alternatives, "tradeoffs": &d.question.Tradeoffs} {
		given, _ := d.fields[name].(string)
		*text = strings.TrimSpace(given)
	}
	references, _ := d.fields["references"].([]any)
	for _, entry := range references {
		reference, _ := entry.(string)
		d.question.References = append(d.question.References, strings.TrimSpace(reference))
	}
	var problems []string
	for _, check := range []func(draft) []string{givenTexts, oneLineTitle, shortTitle, givenReferences, knownFields, boundedText} {
		problems = append(problems, check(d)...)
	}
	if len(problems) > 0 {
		return Question{}, fmt.Errorf("%w: %s", ErrInvalid, strings.Join(problems, "; "))
	}
	return d.question, nil
}
