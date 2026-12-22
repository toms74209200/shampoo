//go:build small

package next

import (
	"crypto/rand"
	"errors"
	"iter"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestParseWaitScale(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		set     bool
		want    WaitScale
		wantErr bool
	}{
		{name: "when ParseWaitScale with the variable unset then returns 1", value: "", set: false, want: 1},
		{name: "when ParseWaitScale with a fraction then returns it", value: "0.0001", set: true, want: 0.0001},
		{name: "when ParseWaitScale with more than 1 then returns it", value: "2", set: true, want: 2},
		{name: "when ParseWaitScale with the variable set empty then returns an error", value: "", set: true, wantErr: true},
		{name: "when ParseWaitScale with a word then returns an error", value: "fast", set: true, wantErr: true},
		{name: "when ParseWaitScale with zero then returns an error", value: "0", set: true, wantErr: true},
		{name: "when ParseWaitScale with a negative number then returns an error", value: "-1", set: true, wantErr: true},
		{name: "when ParseWaitScale with NaN then returns an error", value: "NaN", set: true, wantErr: true},
		{name: "when ParseWaitScale with infinity then returns an error", value: "Inf", set: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseWaitScale(tt.value, tt.set)

			if tt.wantErr != (err != nil) || got != tt.want {
				t.Errorf("got %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestPauseString(t *testing.T) {
	first, second := rand.Text(), rand.Text()
	tests := []struct {
		name  string
		pause Pause
		want  string
	}{
		{name: "when String with one workflow then returns a line naming it and the interval", pause: Pause{For: 90 * time.Second, Workflows: []string{first}}, want: "waiting for the expected workflows that have not completed: " + first + "; checking again in 1m30s"},
		{name: "when String with several workflows then returns a line naming each", pause: Pause{For: 1500 * time.Microsecond, Workflows: []string{first, second}}, want: "waiting for the expected workflows that have not completed: " + first + ", " + second + "; checking again in 1.5ms"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pause.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAwait(t *testing.T) {
	begun := time.Now()
	workflows := []string{rand.Text()}
	failure := errors.New(rand.Text())
	waiting := Action{Action: rand.Text(), Awaited: &Waiting{Workflows: workflows, Until: begun.Add(time.Hour)}}
	stalling := Action{Action: rand.Text(), Awaited: &Waiting{Workflows: workflows, Until: begun.Add(time.Minute)}}
	merged := Action{Action: rand.Text(), Branch: rand.Text()}
	tests := []struct {
		name     string
		schedule Schedule
		jitter   float64
		took     time.Duration
		answers  []Action
		checked  error
		slept    error
		want     Action
		wantErr  error
		pauses   []time.Duration
	}{
		{name: "when Await with a first action other than wait then returns it without a pause", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, answers: []Action{merged}, want: merged},
		{name: "when Await with a timeout already past and an action other than wait then returns it", schedule: Schedule{Scale: 1, Limit: Within{Timeout: time.Second}}, took: time.Minute, answers: []Action{merged}, want: merged},
		{name: "when Await with no jitter then returns after pauses of half the interval up to the cap", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, answers: []Action{waiting, waiting, waiting, waiting, waiting, waiting, waiting, merged}, want: merged, pauses: []time.Duration{15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 5 * time.Minute, 5 * time.Minute}},
		{name: "when Await with jitter then returns after a pause between half the interval and the whole", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, jitter: 0.5, answers: []Action{waiting, waiting, merged}, want: merged, pauses: []time.Duration{22500 * time.Millisecond, 45 * time.Second}},
		{name: "when Await with a scale then returns after pauses scaled by it", schedule: Schedule{Scale: 0.5, Limit: Unlimited{}}, answers: []Action{waiting, waiting, merged}, want: merged, pauses: []time.Duration{7500 * time.Millisecond, 15 * time.Second}},
		{name: "when Await with more rounds than the interval can double then returns after pauses at the cap", schedule: Schedule{Scale: 0.0625, Limit: Unlimited{}}, answers: append(slices.Repeat([]Action{waiting}, 40), merged), want: merged, pauses: append([]time.Duration{937500 * time.Microsecond, 1875 * time.Millisecond, 3750 * time.Millisecond, 7500 * time.Millisecond, 15 * time.Second}, slices.Repeat([]time.Duration{18750 * time.Millisecond}, 35)...)},
		{name: "when Await with a pause past the longest wait then returns after a pause until it", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, jitter: 0.5, took: 50 * time.Second, answers: []Action{stalling, merged}, want: merged, pauses: []time.Duration{10 * time.Second}},
		{name: "when Await with a scale beyond any duration then returns after a pause until the longest wait", schedule: Schedule{Scale: 1e300, Limit: Unlimited{}}, answers: []Action{stalling, merged}, want: merged, pauses: []time.Duration{time.Minute}},
		{name: "when Await with the longest wait already past then returns after no pause", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, took: time.Hour, answers: []Action{stalling, merged}, want: merged, pauses: []time.Duration{0}},
		{name: "when Await with a pause past the timeout then returns the last wait at the timeout", schedule: Schedule{Scale: 1, Limit: Within{Timeout: 40 * time.Second}}, answers: []Action{waiting, waiting, stalling}, want: stalling, pauses: []time.Duration{15 * time.Second, 25 * time.Second}},
		{name: "when Await with checks that take time then returns within the timeout counted from the start", schedule: Schedule{Scale: 1, Limit: Within{Timeout: 10 * time.Second}}, took: 3 * time.Second, answers: []Action{waiting, waiting}, want: waiting, pauses: []time.Duration{7 * time.Second}},
		{name: "when Await with a timeout and an answer before it then returns the answer", schedule: Schedule{Scale: 1, Limit: Within{Timeout: time.Hour}}, answers: []Action{waiting, merged}, want: merged, pauses: []time.Duration{15 * time.Second}},
		{name: "when Await with a check that fails then returns its error", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, answers: []Action{waiting, waiting}, checked: failure, wantErr: failure, pauses: []time.Duration{15 * time.Second, 30 * time.Second}},
		{name: "when Await with a pause that fails then returns its error", schedule: Schedule{Scale: 1, Limit: Unlimited{}}, answers: []Action{waiting, merged}, slept: failure, wantErr: failure, pauses: []time.Duration{15 * time.Second}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := begun
			answers, stop := iter.Pull(slices.Values(tt.answers))
			defer stop()
			var pauses []time.Duration
			clock := Clock{
				Now:    func() time.Time { return now },
				Jitter: func() float64 { return tt.jitter },
				Sleep: func(pause Pause) error {
					if !reflect.DeepEqual(pause.Workflows, workflows) {
						t.Errorf("got a pause for %q, want %q", pause.Workflows, workflows)
					}
					pauses = append(pauses, pause.For)
					now = now.Add(pause.For)
					return tt.slept
				},
			}

			got, err := tt.schedule.Await(clock, func() (Action, error) {
				now = now.Add(tt.took)
				if answer, ok := answers(); ok {
					return answer, nil
				}
				return Action{}, tt.checked
			})

			if !reflect.DeepEqual(got, tt.want) || !errors.Is(err, tt.wantErr) || !reflect.DeepEqual(pauses, tt.pauses) {
				t.Errorf("got %#v, %v after %v, want %#v, %v after %v", got, err, pauses, tt.want, tt.wantErr, tt.pauses)
			}
		})
	}
}
