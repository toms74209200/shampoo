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
	maxTitle   = 72
	maxChanged = 20
	maxBody    = 60000
)

type Issue struct {
	Title string
	Body  string
}

type Work struct {
	Branch  string
	Commit  string
	Changed []string
}

func Parse(data []byte, work Work) (Issue, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Issue{}, fmt.Errorf("%w: not a JSON object: %v", ErrInvalid, err)
	}
	var problems []string
	texts := map[string]string{}
	for _, name := range []string{"title", "background", "decision", "alternatives", "tradeoffs"} {
		var text string
		raw, found := fields[name]
		err := json.Unmarshal(raw, &text)
		texts[name] = strings.TrimSpace(text)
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
	switch {
	case !found:
		problems = append(problems, "references is missing")
	case err != nil:
		problems = append(problems, "references is not a list of strings")
	case len(references) == 0:
		problems = append(problems, "references is empty")
	case slices.ContainsFunc(references, func(reference string) bool { return strings.TrimSpace(reference) == "" }):
		problems = append(problems, "references has an empty entry")
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if _, known := texts[name]; !known && name != "references" {
			problems = append(problems, fmt.Sprintf("%q is not a field", name))
		}
	}
	if len(problems) > 0 {
		return Issue{}, fmt.Errorf("%w: %s", ErrInvalid, strings.Join(problems, "; "))
	}
	body := fmt.Sprintf("## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n", texts["background"], texts["decision"], texts["alternatives"], texts["tradeoffs"])
	for _, reference := range references {
		body += "- " + strings.ReplaceAll(strings.TrimSpace(reference), "\n", "\n  ") + "\n"
	}
	body += fmt.Sprintf("\n## State of the work when asked\n\n- Branch: `%s`\n- Commit: %s\n", work.Branch, work.Commit)
	if len(work.Changed) == 0 {
		body += "- Changed files: none yet\n"
	} else {
		body += fmt.Sprintf("- Changed files: %d\n", len(work.Changed))
	}
	for _, path := range work.Changed[:min(len(work.Changed), maxChanged)] {
		body += "  - `" + path + "`\n"
	}
	if more := len(work.Changed) - maxChanged; more > 0 {
		body += fmt.Sprintf("  - and %d more\n", more)
	}
	body += "\n---\n\nThe work went on with this decision. To answer, reply here and close this issue; the reply is feedback for later tasks.\n"
	if len(body) > maxBody {
		return Issue{}, fmt.Errorf("%w: the issue would have %d bytes, more than %d", ErrInvalid, len(body), maxBody)
	}
	return Issue{Title: texts["title"], Body: body}, nil
}
