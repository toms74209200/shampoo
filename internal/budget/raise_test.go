//go:build small

package budget

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestRaiseMarshal(t *testing.T) {
	tests := []struct {
		name string
		from Raise
		want string
	}{
		{name: "when Raise with tasks that asked then returns its JSON", from: Raise{For: ForAsked{}, Tasks: []string{"a", "b"}, Count: 2, Limit: 1}, want: `{"for":"asked","tasks":["a","b"],"count":2,"limit":1}`},
		{name: "when Raise with tasks that repaired then returns its JSON", from: Raise{For: ForRepaired{}, Tasks: []string{"a"}, Count: 1}, want: `{"for":"repaired","tasks":["a"],"count":1,"limit":0}`},
		{name: "when Raise with costly tasks then returns its JSON", from: Raise{For: ForCostly{}, Tasks: []string{"a"}, Count: 1}, want: `{"for":"costly","tasks":["a"],"count":1,"limit":0}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.from)

			if err != nil || string(got) != tt.want {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestRaiseUnmarshalJSON(t *testing.T) {
	var syntax *json.SyntaxError
	tests := []struct {
		name    string
		data    string
		want    Raise
		wantErr func(error) bool
	}{
		{name: "when UnmarshalJSON with tasks that asked then returns it", data: `{"for":"asked","tasks":["a","b"],"count":2,"limit":1}`, want: Raise{For: ForAsked{}, Tasks: []string{"a", "b"}, Count: 2, Limit: 1}, wantErr: func(err error) bool { return err == nil }},
		{name: "when UnmarshalJSON with tasks that repaired then returns it", data: `{"for":"repaired"}`, want: Raise{For: ForRepaired{}}, wantErr: func(err error) bool { return err == nil }},
		{name: "when UnmarshalJSON with costly tasks then returns it", data: `{"for":"costly"}`, want: Raise{For: ForCostly{}}, wantErr: func(err error) bool { return err == nil }},
		{name: "when UnmarshalJSON with an unknown reason then returns an error naming it", data: `{"for":"other"}`, wantErr: func(err error) bool { return err != nil && strings.Contains(err.Error(), `"other"`) }},
		{name: "when UnmarshalJSON with broken data then returns an error of its syntax", data: `{"for":`, wantErr: func(err error) bool { return errors.As(err, &syntax) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Raise

			err := got.UnmarshalJSON([]byte(tt.data))

			if !reflect.DeepEqual(got, tt.want) || !tt.wantErr(err) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}
