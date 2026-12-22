package question

import (
	"fmt"
	"strings"
)

const maxChanged = 20

type Issue struct {
	Title string
	Body  string
}

type Work struct {
	Branch  string
	Commit  string
	Changed []string
}

func Ask(q Question, work Work) Issue {
	body := fmt.Sprintf("## Background\n\n%s\n\n## Decision\n\n%s\n\n## Alternatives\n\n%s\n\n## Trade-offs\n\n%s\n\n## References\n\n", q.Background, q.Decision, q.Alternatives, q.Tradeoffs)
	for _, reference := range q.References {
		body += "- " + strings.ReplaceAll(reference, "\n", "\n  ") + "\n"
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
	return Issue{Title: q.Title, Body: body}
}
