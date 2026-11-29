package review

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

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

type Finding struct {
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
	Resolution  string     `json:"resolution,omitempty"`
}

type Resolution string

const (
	Accepted Resolution = "accepted"
	Declined Resolution = "declined"
)

func ParseResolution(s string) (Resolution, error) {
	if s != string(Accepted) && s != string(Declined) {
		return "", fmt.Errorf("%w: resolution %q is not accepted or declined", ErrInvalid, s)
	}
	return Resolution(s), nil
}

func Parse(data []byte, policies []policy.Policy) ([]Finding, error) {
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
	findings := []Finding{}
	var violations []string
	for i, fields := range *review.Findings {
		id := i + 1
		var name string
		if err := json.Unmarshal(fields["severity"], &name); err != nil || name == "" {
			violations = append(violations, fmt.Sprintf("finding %d has no severity; the severities are %s", id, strings.Join(names, ", ")))
			continue
		}
		at := slices.IndexFunc(Severities, func(s Severity) bool { return s.Name == name })
		if at < 0 {
			violations = append(violations, fmt.Sprintf("finding %d has severity %q, which is not one of %s", id, name, strings.Join(names, ", ")))
			continue
		}
		severity := Severities[at]
		found := len(violations)
		for _, field := range severity.Fields {
			value := bytes.TrimSpace(fields[field])
			if len(value) == 0 || slices.Contains([]string{`""`, `[]`, `null`}, string(value)) {
				violations = append(violations, fmt.Sprintf("finding %d of severity %s has no %s; it has %s", id, name, field, strings.Join(severity.Fields, ", ")))
			}
		}
		for field := range fields {
			if field != "severity" && !slices.Contains(severity.Fields, field) {
				violations = append(violations, fmt.Sprintf("finding %d of severity %s has %s, which is not one of its fields %s", id, name, field, strings.Join(severity.Fields, ", ")))
			}
		}
		encoded, err := json.Marshal(fields)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		finding := Finding{ID: id}
		if err := json.Unmarshal(encoded, &finding); err != nil {
			violations = append(violations, fmt.Sprintf("finding %d of severity %s: %v", id, name, err))
			continue
		}
		exists := slices.ContainsFunc(policies, func(p policy.Policy) bool { return p.ID == finding.Policy })
		switch {
		case name != "must" || finding.Policy == "":
		case !exists:
			violations = append(violations, fmt.Sprintf("finding %d: policy %q does not exist; %s", id, finding.Policy, known))
		case !slices.Contains(marked, finding.Policy):
			violations = append(violations, fmt.Sprintf("finding %d: policy %q is not marked for review; %s", id, finding.Policy, known))
		}
		if len(violations) == found {
			findings = append(findings, finding)
		}
	}
	if len(violations) > 0 {
		return nil, fmt.Errorf("%w:\n- %s", ErrInvalid, strings.Join(violations, "\n- "))
	}
	return findings, nil
}
