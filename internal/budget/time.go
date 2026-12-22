package budget

import (
	"strconv"
	"strings"
	"time"
)

//sumtype:decl
type Moment interface{ moment() }

type At struct{ Time time.Time }

//sumtype:decl
type Took interface {
	took()
	IsZero() bool
}

type Known struct{ Time time.Duration }

type Unknown struct{}

func (At) moment()      {}
func (Unknown) moment() {}

func (Known) took()   {}
func (Unknown) took() {}

func (Known) IsZero() bool   { return false }
func (Unknown) IsZero() bool { return true }

func (k Known) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, int64(k.Time/time.Minute), 10), nil
}

func ParseMoment(timestamp string) Moment {
	at, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return Unknown{}
	}
	return At{Time: at}
}

func ParseCreation(reflog []byte) Moment {
	entries := strings.Split(strings.TrimSpace(string(reflog)), "\n")
	selector, message, _ := strings.Cut(entries[len(entries)-1], "\t")
	stamp := selector[strings.LastIndex(selector, "{")+1:]
	seconds, err := strconv.ParseInt(strings.TrimSuffix(stamp, "}"), 10, 64)
	if err != nil || !strings.HasPrefix(message, "branch: Created from ") {
		return Unknown{}
	}
	return At{Time: time.Unix(seconds, 0)}
}

func Elapsed(from, to Moment) Took {
	began, begun := from.(At)
	ended, over := to.(At)
	if !begun || !over || ended.Time.Before(began.Time) {
		return Unknown{}
	}
	return Known{Time: ended.Time.Sub(began.Time)}
}
