package review

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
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

//sumtype:decl
type Location interface{ location() }

func InUse(names []string) []Severity {
	var used []Severity
	for _, severity := range Severities {
		if slices.Contains(names, severity.Name) {
			used = append(used, severity)
		}
	}
	return used
}

type Added struct {
	File string
	Line int
}

type Removed struct {
	File string
	Line int
}

type Commit struct {
	SHA      string
	BodyLine int
}

func (Added) location()   {}
func (Removed) location() {}
func (Commit) location()  {}

type place struct {
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Side     string `json:"side,omitempty"`
	Commit   string `json:"commit,omitempty"`
	BodyLine int    `json:"body-line,omitempty"`
}

func (p place) parse() (Location, error) {
	file := p.File != "" && p.Line > 0 && p.BodyLine == 0 && p.Commit == ""
	switch {
	case file && (p.Side == "" || p.Side == "new"):
		return Added{File: p.File, Line: p.Line}, nil
	case file && p.Side == "old":
		return Removed{File: p.File, Line: p.Line}, nil
	case file:
		return nil, fmt.Errorf("side %q is not new or old", p.Side)
	case len(p.Commit) >= 7 && p.File == "" && p.Line == 0 && p.Side == "" && p.BodyLine >= 0:
		return Commit{SHA: p.Commit, BodyLine: p.BodyLine}, nil
	case p.Commit != "" && p.File == "" && p.Line == 0 && p.Side == "":
		return nil, fmt.Errorf("commit %q is shorter than 7 characters of its SHA", p.Commit)
	}
	return nil, errors.New("a location is a file and a line of it, or a commit, not both")
}

func places(locations []Location) []place {
	var placed []place
	for _, location := range locations {
		switch location := location.(type) {
		case Added:
			placed = append(placed, place{File: location.File, Line: location.Line})
		case Removed:
			placed = append(placed, place{File: location.File, Line: location.Line, Side: "old"})
		case Commit:
			placed = append(placed, place{Commit: location.SHA, BodyLine: location.BodyLine})
		}
	}
	return placed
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

type Dispute string

func ParseDispute(data []byte, maxLength int) (Dispute, error) {
	var input struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(data, &input); err != nil {
		return "", fmt.Errorf("%w: a dispute is read as {\"reason\": \"...\"}: %v", ErrInvalid, err)
	}
	length := utf8.RuneCountInString(input.Reason)
	switch {
	case strings.TrimSpace(input.Reason) == "":
		return "", fmt.Errorf("%w: a dispute has no reason; give it as {\"reason\": \"...\"}", ErrInvalid)
	case length > maxLength:
		return "", fmt.Errorf("%w: the reason of a dispute has %d characters, more than %d", ErrInvalid, length, maxLength)
	}
	return Dispute(input.Reason), nil
}

type Change struct {
	Added   map[string][]int
	Removed map[string][]int
	Commits []string
}

func ParseChange(patch []byte, commits []string) Change {
	change := Change{Added: map[string][]int{}, Removed: map[string][]int{}, Commits: commits}
	var old, new string
	content := 0
	for _, line := range strings.Split(string(patch), "\n") {
		var from, removed, to, added int
		path, _, _ := strings.Cut(line[min(len(line), 4):], "\t")
		if unquoted, err := strconv.Unquote(path); err == nil {
			path = unquoted
		}
		switch {
		case strings.HasPrefix(line, "\\"):
		case content > 0:
			content--
		case strings.HasPrefix(line, "--- "):
			old = strings.TrimPrefix(path, "a/")
		case strings.HasPrefix(line, "+++ "):
			new = strings.TrimPrefix(path, "b/")
		case strings.HasPrefix(line, "@@ "):
			ranges := strings.Fields(line)
			removed, added = 1, 1
			if _, err := fmt.Sscanf(ranges[1], "-%d,%d", &from, &removed); err != nil {
				_, _ = fmt.Sscanf(ranges[1], "-%d", &from)
			}
			if _, err := fmt.Sscanf(ranges[2], "+%d,%d", &to, &added); err != nil {
				_, _ = fmt.Sscanf(ranges[2], "+%d", &to)
			}
			content = removed + added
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
	Status   Status
	Repeats  int
	Cause    Cause
}

//sumtype:decl
type Cause interface{ cause() }

type CausedBy struct{ Locations []Location }

func (CausedBy) cause() {}

//sumtype:decl
type Status interface{ status() }

type Disputed struct{ Reason Dispute }

type Kept struct{}

func (Disputed) status() {}
func (Kept) status()     {}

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
	At          []place    `json:"at,omitempty"`
	Evidence    string     `json:"evidence,omitempty"`
	Fix         string     `json:"fix,omitempty"`
	Title       string     `json:"title,omitempty"`
	Cases       []string   `json:"cases,omitempty"`
	Alternative string     `json:"alternative,omitempty"`
	Tradeoff    string     `json:"tradeoff,omitempty"`
	Resolution  Resolution `json:"resolution,omitempty"`
	Dispute     Dispute    `json:"dispute,omitempty"`
	Repeats     int        `json:"repeats,omitempty"`
	Kept        bool       `json:"kept,omitempty"`
	CausedBy    []place    `json:"caused_by,omitempty"`
}

func (f Findings) MarshalJSON() ([]byte, error) {
	entries := []entry{}
	for _, finding := range f {
		switch finding := finding.(type) {
		case Must:
			e := entry{ID: finding.ID, Severity: "must", Policy: finding.Policy, At: places(finding.At), Evidence: finding.Evidence, Fix: finding.Fix, Repeats: finding.Repeats}
			switch cause := finding.Cause.(type) {
			case CausedBy:
				e.CausedBy = places(cause.Locations)
			}
			switch status := finding.Status.(type) {
			case Disputed:
				e.Dispute = status.Reason
			case Kept:
				e.Kept = true
			}
			entries = append(entries, e)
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
			var at []Location
			for _, p := range e.At {
				if location, err := p.parse(); err == nil {
					at = append(at, location)
				}
			}
			var cause Cause
			var causes []Location
			for _, p := range e.CausedBy {
				if location, err := p.parse(); err == nil {
					causes = append(causes, location)
				}
			}
			if len(causes) > 0 {
				cause = CausedBy{Locations: causes}
			}
			var status Status
			switch {
			case e.Kept:
				status = Kept{}
			case e.Dispute != "":
				status = Disputed{Reason: e.Dispute}
			}
			return Must{ID: e.ID, Policy: e.Policy, At: at, Evidence: e.Evidence, Fix: e.Fix, Status: status, Repeats: e.Repeats, Cause: cause}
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

type Check func(id int, judged []Location) []string

func Late(before, since Change) Check {
	return func(id int, judged []Location) []string {
		for _, location := range judged {
			switch location := location.(type) {
			case Added:
				if slices.Contains(since.Added[location.File], location.Line) {
					return nil
				}
			case Removed:
				if !slices.Contains(before.Removed[location.File], location.Line) {
					return nil
				}
			case Commit:
				return nil
			}
		}
		if len(judged) == 0 {
			return nil
		}
		return []string{fmt.Sprintf("finding %d is late: it is only at lines the changes since the previous review did not touch, so it was there to find before; findings come all at once", id)}
	}
}

func ParseLocations(data json.RawMessage) ([]Location, []error) {
	var placed []place
	if len(data) > 0 {
		if err := json.Unmarshal(data, &placed); err != nil {
			return nil, []error{fmt.Errorf("that is not a list of locations: %w", err)}
		}
	}
	var locations []Location
	var errs []error
	for i, p := range placed {
		location, err := p.parse()
		if err != nil {
			errs = append(errs, fmt.Errorf("location %d that is not one: %w", i+1, err))
			continue
		}
		locations = append(locations, location)
	}
	return locations, errs
}

func (c Change) Outside(locations []Location) []string {
	var outside []string
	for _, location := range locations {
		switch location := location.(type) {
		case Added:
			if !slices.Contains(c.Added[location.File], location.Line) {
				outside = append(outside, fmt.Sprintf("line %d of %s, which the change has not added", location.Line, location.File))
			}
		case Removed:
			if !slices.Contains(c.Removed[location.File], location.Line) {
				outside = append(outside, fmt.Sprintf("line %d of %s, which the change has not removed", location.Line, location.File))
			}
		case Commit:
			if !slices.ContainsFunc(c.Commits, func(commit string) bool { return strings.HasPrefix(commit, location.SHA) }) {
				outside = append(outside, fmt.Sprintf("commit %s, which is not a commit of the change", location.SHA))
			}
		}
	}
	return outside
}

type Rules struct {
	Policies   []policy.Policy
	MaxLength  int
	Change     Change
	Checks     []Check
	Severities []Severity
	Previous   Findings
}

func Parse(data []byte, rules Rules) (Findings, error) {
	policies, maxLength, change := rules.Policies, rules.MaxLength, rules.Change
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
	for _, s := range rules.Severities {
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
				if field != "severity" && ((field != "repeats" && field != "caused_by") || severity.Name != "must") && !slices.Contains(severity.Fields, field) {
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
	musts := map[int]Must{}
	for _, finding := range rules.Previous {
		if must, ok := finding.(Must); ok {
			musts[must.ID] = must
		}
	}
	var entries []map[string]json.RawMessage
	var violations []string
	for i, fields := range *review.Findings {
		id := i + 1
		var name string
		_ = json.Unmarshal(fields["severity"], &name)
		at := slices.IndexFunc(rules.Severities, func(s Severity) bool { return s.Name == name })
		switch {
		case name == "":
			violations = append(violations, fmt.Sprintf("finding %d has no severity; the severities are %s", id, strings.Join(names, ", ")))
			continue
		case at < 0:
			violations = append(violations, fmt.Sprintf("finding %d has severity %q, which is not one of %s", id, name, strings.Join(names, ", ")))
			continue
		}
		for _, check := range checks {
			violations = append(violations, check(id, rules.Severities[at], fields)...)
		}
		located, errs := ParseLocations(fields["at"])
		for _, err := range errs {
			violations = append(violations, fmt.Sprintf("finding %d has at %v", id, err))
		}
		judged, before, after := located, fmt.Sprintf("finding %d is at ", id), "; what lies outside the change is a task finding, unless the change causes it and caused_by names where"
		if raw, caused := fields["caused_by"]; caused && name == "must" {
			causes, errs := ParseLocations(raw)
			for _, err := range errs {
				violations = append(violations, fmt.Sprintf("finding %d has caused_by %v", id, err))
			}
			if len(causes) == 0 && len(errs) == 0 {
				violations = append(violations, fmt.Sprintf("finding %d has caused_by without a location; it names one or more locations in the change that cause the finding", id))
			}
			judged, before, after = causes, fmt.Sprintf("finding %d names in caused_by ", id), ""
		}
		for _, where := range change.Outside(judged) {
			violations = append(violations, before+where+after)
		}
		identified := maps.Clone(fields)
		identified["id"] = json.RawMessage(fmt.Sprint(id))
		raw, repeating := fields["repeats"]
		var repeated int
		decoded := json.Unmarshal(raw, &repeated) == nil
		previous, found := musts[repeated]
		switch {
		case !repeating:
			for _, check := range rules.Checks {
				violations = append(violations, check(id, judged)...)
			}
		case name != "must":
		case !decoded || !found:
			violations = append(violations, fmt.Sprintf("finding %d repeats %s, which is not a must finding of the previous review of the task", id, raw))
		default:
			switch previous.Status.(type) {
			case Disputed, Kept:
				identified["kept"] = json.RawMessage("true")
			}
		}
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
