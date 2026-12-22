//go:build small

package cli

import (
	"reflect"
	"testing"
	"time"

	"github.com/toms74209200/shampoo/internal/next"
	"github.com/toms74209200/shampoo/internal/review"
	"github.com/toms74209200/shampoo/internal/rule"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Command
		wantErr bool
	}{
		{name: "when Parse with guard and edit then returns guarding edit", args: []string{"guard", "edit"}, want: Guard{Transition: rule.Transition("edit")}},
		{name: "when Parse with guard and task then returns guarding task", args: []string{"guard", "task"}, want: Guard{Transition: rule.Transition("task")}},
		{name: "when Parse with next then returns next", args: []string{"next"}, want: Next{Asking: next.Once{}}},
		{name: "when Parse with next and wait then returns waiting without a limit", args: []string{"next", "--wait"}, want: Next{Asking: next.Repeatedly{Limit: next.Unlimited{}}}},
		{name: "when Parse with next, wait and a timeout then returns waiting within it", args: []string{"next", "--wait", "--timeout", "1h30m"}, want: Next{Asking: next.Repeatedly{Limit: next.Within{Timeout: 90 * time.Minute}}}},
		{name: "when Parse with next and a timeout before wait then returns waiting within it", args: []string{"next", "--timeout=30m", "--wait"}, want: Next{Asking: next.Repeatedly{Limit: next.Within{Timeout: 30 * time.Minute}}}},
		{name: "when Parse with next, wait and the shortest timeout then returns waiting within it", args: []string{"next", "--wait", "--timeout", "1ns"}, want: Next{Asking: next.Repeatedly{Limit: next.Within{Timeout: time.Nanosecond}}}},
		{name: "when Parse with next, wait and a timeout that is not a duration then returns an error", args: []string{"next", "--wait", "--timeout", "soon"}, wantErr: true},
		{name: "when Parse with next, wait and a timeout without a unit then returns an error", args: []string{"next", "--wait", "--timeout", "10"}, wantErr: true},
		{name: "when Parse with next, wait and an empty timeout then returns an error", args: []string{"next", "--wait", "--timeout", ""}, wantErr: true},
		{name: "when Parse with next, wait and a timeout of zero then returns an error", args: []string{"next", "--wait", "--timeout", "0s"}, wantErr: true},
		{name: "when Parse with next, wait and a negative timeout then returns an error", args: []string{"next", "--wait", "--timeout", "-1m"}, wantErr: true},
		{name: "when Parse with next, wait and a timeout without a value then returns an error", args: []string{"next", "--wait", "--timeout"}, wantErr: true},
		{name: "when Parse with next and a timeout without wait then returns an error", args: []string{"next", "--timeout", "1m"}, wantErr: true},
		{name: "when Parse with next, wait and an extra argument then returns an error", args: []string{"next", "--wait", "now"}, wantErr: true},
		{name: "when Parse with review then returns review", args: []string{"review"}, want: Review{}},
		{name: "when Parse with review, resolve, an id and accepted then returns resolving the finding", args: []string{"review", "--resolve", "2", "accepted"}, want: Resolve{ID: 2, Resolution: review.Resolution("accepted")}},
		{name: "when Parse with review, resolve, an id and declined then returns resolving the finding", args: []string{"review", "--resolve", "1", "declined"}, want: Resolve{ID: 1, Resolution: review.Resolution("declined")}},
		{name: "when Parse with review, resolve and an id that is not a number then returns an error", args: []string{"review", "--resolve", "two", "accepted"}, wantErr: true},
		{name: "when Parse with review, resolve and an unknown resolution then returns an error", args: []string{"review", "--resolve", "2", "ignored"}, wantErr: true},
		{name: "when Parse with review, resolve and no resolution then returns an error", args: []string{"review", "--resolve", "2"}, wantErr: true},
		{name: "when Parse with review, dispute and an id then returns disputing the finding", args: []string{"review", "--dispute", "2"}, want: Dispute{ID: 2}},
		{name: "when Parse with review, dispute and an id that is not a number then returns an error", args: []string{"review", "--dispute", "two"}, wantErr: true},
		{name: "when Parse with policies then returns policies", args: []string{"policies"}, want: Policies{}},
		{name: "when Parse with ask then returns ask", args: []string{"ask"}, want: Ask{}},
		{name: "when Parse with init then returns init", args: []string{"init"}, want: Init{}},
		{name: "when Parse with help then returns help", args: []string{"help"}, want: Help{}},
		{name: "when Parse with -h then returns help", args: []string{"-h"}, want: Help{}},
		{name: "when Parse with --help then returns help", args: []string{"--help"}, want: Help{}},
		{name: "when Parse with version then returns printing the version", args: []string{"version"}, want: PrintVersion{}},
		{name: "when Parse with -v then returns printing the version", args: []string{"-v"}, want: PrintVersion{}},
		{name: "when Parse with --version then returns printing the version", args: []string{"--version"}, want: PrintVersion{}},
		{name: "when Parse with help and an extra argument then returns an error", args: []string{"help", "next"}, wantErr: true},
		{name: "when Parse with hook and task then returns guarding task for a hook", args: []string{"hook", "task"}, want: GuardHook{Transition: rule.Transition("task")}},
		{name: "when Parse with hook and edit then returns guarding edit for a hook", args: []string{"hook", "edit"}, want: GuardHook{Transition: rule.Transition("edit")}},
		{name: "when Parse with guard, task and json then returns an error", args: []string{"guard", "task", "--json"}, wantErr: true},
		{name: "when Parse with hook and a transition checked by CI then returns an error", args: []string{"hook", "pr"}, wantErr: true},
		{name: "when Parse with hook and no transition then returns an error", args: []string{"hook"}, wantErr: true},
		{name: "when Parse with policies and json then returns policies for a hook", args: []string{"policies", "--json"}, want: PoliciesHook{}},
		{name: "when Parse with guard, task and another flag then returns an error", args: []string{"guard", "task", "--yaml"}, wantErr: true},
		{name: "when Parse with next and json then returns an error", args: []string{"next", "--json"}, wantErr: true},
		{name: "when Parse with guard and a transition checked by CI then returns an error", args: []string{"guard", "pr"}, wantErr: true},
		{name: "when Parse with guard and an unknown transition then returns an error", args: []string{"guard", "merge"}, wantErr: true},
		{name: "when Parse with guard and no transition then returns an error", args: []string{"guard"}, wantErr: true},
		{name: "when Parse with next and an extra argument then returns an error", args: []string{"next", "now"}, wantErr: true},
		{name: "when Parse with an unknown command then returns an error", args: []string{"run"}, wantErr: true},
		{name: "when Parse with no arguments then returns an error", args: []string{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)

			if tt.wantErr && err == nil {
				t.Errorf("got %#v, want an error", got)
			}
			if !tt.wantErr && (err != nil || !reflect.DeepEqual(got, tt.want)) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}
