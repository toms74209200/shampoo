package review

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/toms74209200/shampoo/internal/policy"
)

var ErrInvalid = errors.New("invalid review")

type Severity struct {
	Name   string   `json:"severity"`
	Fields []string `json:"fields"`
}

var Severities = []Severity{
	{Name: "must", Fields: []string{"policy", "at", "evidence", "fix"}},
	{Name: "task", Fields: []string{"title", "cases"}},
	{Name: "imo", Fields: []string{"alternative", "tradeoff"}},
	{Name: "nit", Fields: []string{"fix"}},
}

type Location struct {
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Side     string `json:"side,omitempty"`
	Commit   string `json:"commit,omitempty"`
	BodyLine int    `json:"body-line,omitempty"`
}

type Resolution string

const (
	Unresolved Resolution = ""
	Accepted   Resolution = "accepted"
	Declined   Resolution = "declined"
)

func ParseResolution(s string) (Resolution, error) {
	if s != string(Accepted) && s != string(Declined) {
		return Unresolved, fmt.Errorf("%w: resolution %q is not accepted or declined", ErrInvalid, s)
	}
	return Resolution(s), nil
}

type Change struct {
	Added   map[string][]int
	Removed map[string][]int
	Commits []string
}

func ParseChange(patch []byte, commits []string) Change {
	change := Change{Added: map[string][]int{}, Removed: map[string][]int{}, Commits: commits}
	var old, new string
	for _, line := range strings.Split(string(patch), "\n") {
		var from, removed, to, added int
		switch {
		case strings.HasPrefix(line, "--- "):
			old = strings.TrimPrefix(strings.TrimPrefix(line, "--- "), "a/")
		case strings.HasPrefix(line, "+++ "):
			new = strings.TrimPrefix(strings.TrimPrefix(line, "+++ "), "b/")
		case strings.HasPrefix(line, "@@ "):
			ranges := strings.Fields(line)
			removed, added = 1, 1
			if _, err := fmt.Sscanf(ranges[1], "-%d,%d", &from, &removed); err != nil {
				_, _ = fmt.Sscanf(ranges[1], "-%d", &from)
			}
			if _, err := fmt.Sscanf(ranges[2], "+%d,%d", &to, &added); err != nil {
				_, _ = fmt.Sscanf(ranges[2], "+%d", &to)
			}
			for i := range removed {
				change.Removed[old] = append(change.Removed[old], from+i)
			}
			for i := range added {
				change.Added[new] = append(change.Added[new], to+i)
			}
		}
	}
	return change
}

//sumtype:decl
type Finding interface{ finding() }

type Must struct {
	ID       int
	Policy   string
	At       []Location
	Evidence string
	Fix      string
}

type Task struct {
	ID         int
	Title      string
	Cases      []string
	Resolution Resolution
}

type Imo struct {
	ID          int
	Alternative string
	Tradeoff    string
	Resolution  Resolution
}

type Nit struct {
	ID         int
	Fix        string
	Resolution Resolution
}

func (Must) finding() {}
func (Task) finding() {}
func (Imo) finding()  {}
func (Nit) finding()  {}

type Findings []Finding

type entry struct {
	ID          int        `json:"id"`
	Severity    string     `json:"severity"`
	Policy      string     `json:"policy,omitempty"`
	At          []Location `json:"at,omitempty"`
	Evidence    string     `json:"evidence,omitempty"`
	Fix         string     `json:"fix,omitempty"`
	Title       string     `json:"title,omitempty"`
	Cases       []string   `json:"cases,omitempty"`
	Alternative string     `json:"alternative,omitempty"`
	Tradeoff    string     `json:"tradeoff,omitempty"`
	Resolution  Resolution `json:"resolution,omitempty"`
}

func (f Findings) MarshalJSON() ([]byte, error) {
	entries := []entry{}
	for _, finding := range f {
		switch finding := finding.(type) {
		case Must:
			entries = append(entries, entry{ID: finding.ID, Severity: "must", Policy: finding.Policy, At: finding.At, Evidence: finding.Evidence, Fix: finding.Fix})
		case Task:
			entries = append(entries, entry{ID: finding.ID, Severity: "task", Title: finding.Title, Cases: finding.Cases, Resolution: finding.Resolution})
		case Imo:
			entries = append(entries, entry{ID: finding.ID, Severity: "imo", Alternative: finding.Alternative, Tradeoff: finding.Tradeoff, Resolution: finding.Resolution})
		case Nit:
			entries = append(entries, entry{ID: finding.ID, Severity: "nit", Fix: finding.Fix, Resolution: finding.Resolution})
		}
	}
	return json.Marshal(entries)
}

func (f *Findings) UnmarshalJSON(data []byte) error {
	var entries []entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	cases := map[string]func(entry) Finding{
		"must": func(e entry) Finding {
			return Must{ID: e.ID, Policy: e.Policy, At: e.At, Evidence: e.Evidence, Fix: e.Fix}
		},
		"task": func(e entry) Finding { return Task{ID: e.ID, Title: e.Title, Cases: e.Cases, Resolution: e.Resolution} },
		"imo": func(e entry) Finding {
			return Imo{ID: e.ID, Alternative: e.Alternative, Tradeoff: e.Tradeoff, Resolution: e.Resolution}
		},
		"nit": func(e entry) Finding { return Nit{ID: e.ID, Fix: e.Fix, Resolution: e.Resolution} },
	}
	findings := Findings{}
	for _, e := range entries {
		build, ok := cases[e.Severity]
		if !ok {
			return fmt.Errorf("%w: finding %d has severity %q", ErrInvalid, e.ID, e.Severity)
		}
		findings = append(findings, build(e))
	}
	*f = findings
	return nil
}

func Parse(data []byte, policies []policy.Policy, maxLength int, change Change) (Findings, error) {
	var review struct {
		Findings *[]map[string]json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(data, &review); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if review.Findings == nil {
		return nil, fmt.Errorf("%w: no findings; an empty list records a review that found nothing", ErrInvalid)
	}
	var marked []string
	for _, p := range policies {
		if p.Review {
			marked = append(marked, p.ID)
		}
	}
	known := "the policies marked for review are " + strings.Join(marked, ", ")
	if len(marked) == 0 {
		known = "no policy is marked for review"
	}
	var names []string
	for _, s := range Severities {
		names = append(names, s.Name)
	}
	checks := []func(id int, severity Severity, fields map[string]json.RawMessage) []string{
		func(id int, severity Severity, fields map[string]json.RawMessage) []string {
			var missing []string
			for _, field := range severity.Fields {
				if value := bytes.TrimSpace(fields[field]); len(value) == 0 || slices.Contains([]string{`""`, `[]`, `null`}, string(value)) {
					missing = append(missing, fmt.Sprintf("finding %d of severity %s has no %s; it has %s", id, severity.Name, field, strings.Join(severity.Fields, ", ")))
				}
			}
			return missing
		},
		func(id int, severity Severity, fields map[string]json.RawMessage) []string {
			var extra []string
			for field := range fields {
				if field != "severity" && !slices.Contains(severity.Fields, field) {
					extra = append(extra, fmt.Sprintf("finding %d of severity %s has %s, which is not one of its fields %s", id, severity.Name, field, strings.Join(severity.Fields, ", ")))
				}
			}
			return extra
		},
		func(id int, severity Severity, fields map[string]json.RawMessage) []string {
			var named string
			if json.Unmarshal(fields["policy"], &named) != nil || named == "" {
				return nil
			}
			exists := slices.ContainsFunc(policies, func(p policy.Policy) bool { return p.ID == named })
			switch {
			case !exists:
				return []string{fmt.Sprintf("finding %d: policy %q does not exist; %s", id, named, known)}
			case !slices.Contains(marked, named):
				return []string{fmt.Sprintf("finding %d: policy %q is not marked for review; %s", id, named, known)}
			}
			return nil
		},
		func(id int, severity Severity, fields map[string]json.RawMessage) []string {
			var long []string
			for _, field := range severity.Fields {
				var texts []string
				var text string
				if json.Unmarshal(fields[field], &text) == nil {
					texts = append(texts, text)
				}
				_ = json.Unmarshal(fields[field], &texts)
				for _, text := range texts {
					if length := utf8.RuneCountInString(text); length > maxLength && field != "policy" {
						long = append(long, fmt.Sprintf("finding %d of severity %s has %s of %d characters, more than %d", id, severity.Name, field, length, maxLength))
					}
				}
			}
			return long
		},
		func(id int, severity Severity, fields map[string]json.RawMessage) []string {
			var locations []Location
			_ = json.Unmarshal(fields["at"], &locations)
			var outside []string
			for _, location := range locations {
				lines, side := change.Added[location.File], "added"
				if location.Side == "old" {
					lines, side = change.Removed[location.File], "removed"
				}
				inCommits := location.Commit != "" && slices.ContainsFunc(change.Commits, func(commit string) bool { return strings.HasPrefix(commit, location.Commit) })
				switch {
				case location.Commit != "" && !inCommits:
					outside = append(outside, fmt.Sprintf("finding %d is at commit %s, which is not a commit of the change", id, location.Commit))
				case location.Commit == "" && !slices.Contains(lines, location.Line):
					outside = append(outside, fmt.Sprintf("finding %d is at line %d of %s, which the change has not %s; what lies outside the change is a task finding", id, location.Line, location.File, side))
				}
			}
			return outside
		},
		func(id int, severity Severity, fields map[string]json.RawMessage) []string {
			encoded, err := json.Marshal(fields)
			if err == nil {
				err = json.Unmarshal(encoded, &entry{})
			}
			if err != nil {
				return []string{fmt.Sprintf("finding %d of severity %s: %v", id, severity.Name, err)}
			}
			return nil
		},
	}
	var entries []map[string]json.RawMessage
	var violations []string
	for i, fields := range *review.Findings {
		id := i + 1
		var name string
		_ = json.Unmarshal(fields["severity"], &name)
		at := slices.IndexFunc(Severities, func(s Severity) bool { return s.Name == name })
		switch {
		case name == "":
			violations = append(violations, fmt.Sprintf("finding %d has no severity; the severities are %s", id, strings.Join(names, ", ")))
			continue
		case at < 0:
			violations = append(violations, fmt.Sprintf("finding %d has severity %q, which is not one of %s", id, name, strings.Join(names, ", ")))
			continue
		}
		for _, check := range checks {
			violations = append(violations, check(id, Severities[at], fields)...)
		}
		identified := maps.Clone(fields)
		identified["id"] = json.RawMessage(fmt.Sprint(id))
		entries = append(entries, identified)
	}
	if len(violations) > 0 {
		return nil, fmt.Errorf("%w:\n- %s", ErrInvalid, strings.Join(violations, "\n- "))
	}
	encoded, err := json.Marshal(entries)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	findings := Findings{}
	if err := json.Unmarshal(encoded, &findings); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return findings, nil
}
