//go:build small

package question

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		pad  string
	}{
		{name: "when Parse with every field then returns them", pad: ""},
		{name: "when Parse with space around every field then returns them trimmed", pad: " \n\t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(title, background, decision, alternatives, tradeoffs, first, second uint64) bool {
				want := Question{Title: fmt.Sprint(title), Background: fmt.Sprint(background), Decision: fmt.Sprint(decision), Alternatives: fmt.Sprint(alternatives), Tradeoffs: fmt.Sprint(tradeoffs), References: []string{fmt.Sprint(first), fmt.Sprint(second)}}
				data, err := json.Marshal(map[string]any{
					"title":        tt.pad + want.Title + tt.pad,
					"background":   tt.pad + want.Background + tt.pad,
					"decision":     tt.pad + want.Decision + tt.pad,
					"alternatives": tt.pad + want.Alternatives + tt.pad,
					"tradeoffs":    tt.pad + want.Tradeoffs + tt.pad,
					"references":   []string{tt.pad + want.References[0] + tt.pad, tt.pad + want.References[1] + tt.pad},
				})
				if err != nil {
					return false
				}

				got, err := Parse(data)

				return err == nil && reflect.DeepEqual(got, want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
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
		{name: "when Parse with fields invalid in several ways then returns an error naming each", data: `{"title": "a\nb", "background": 1, "decision": " ", "references": [], "z": 1}`, want: "invalid question: background is not a string; decision is empty; alternatives is missing; tradeoffs is missing; title has more than one line; references is empty; \"z\" is not a field"},
		{name: "when Parse with a title too long among missing fields then returns an error with both", data: `{"title": "0123456789012345678901234567890123456789012345678901234567890123456789012"}`, want: "invalid question: background is missing; decision is missing; alternatives is missing; tradeoffs is missing; title has 73 characters, more than 72; references is missing"},
		{name: "when Parse with a text too long among missing fields then returns an error with both", data: `{"background": "` + strings.Repeat("b", 40000) + `"}`, want: "invalid question: title is missing; decision is missing; alternatives is missing; tradeoffs is missing; references is missing; the question takes 40293 bytes of an issue, more than 40000"},
		{name: "when Parse with invalid JSON then returns an error", data: `{"title"`, want: "invalid question: not a JSON object: unexpected end of JSON input"},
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

func TestParseOneProblem(t *testing.T) {
	tests := []struct {
		name       string
		references []string
		want       string
	}{
		{name: "when Parse with one invalid field then returns an error naming it", references: []string{}, want: "invalid question: references is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(title, background, decision, alternatives, tradeoffs uint64) bool {
				data, err := json.Marshal(map[string]any{
					"title":        fmt.Sprint(title),
					"background":   fmt.Sprint(background),
					"decision":     fmt.Sprint(decision),
					"alternatives": fmt.Sprint(alternatives),
					"tradeoffs":    fmt.Sprint(tradeoffs),
					"references":   tt.references,
				})
				if err != nil {
					return false
				}

				_, err = Parse(data)

				return err != nil && err.Error() == tt.want
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
