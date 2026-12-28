package transform

import (
	"maps"
	"reflect"
	"time"

	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// Retimer moves every timestamp of an incident's events by the same rule, so a copy of an
// old incident can be placed at a new date. Order and the distance between events stay as
// they were, which keeps the checks that depend on them (a feature cannot change before it
// was placed, a message time is fixed after triage) true.
//
// Both the envelope times (when the event happened and was recorded) and every time inside
// the payload move, because both carry meaning: the journal shows message and drawing
// times, auto-close looks at when an incident was last updated. Zero times mean "not set"
// and stay zero. Text typed by users and free-form GeoJSON properties are not touched.
type Retimer struct {
	shift func(time.Time) time.Time
}

// NewRetimer returns a Retimer that applies shift to every non-zero timestamp.
func NewRetimer(shift func(time.Time) time.Time) *Retimer { return &Retimer{shift: shift} }

// ShiftExact moves a time by a fixed duration.
func ShiftExact(d time.Duration) func(time.Time) time.Time {
	return func(t time.Time) time.Time { return t.Add(d) }
}

// day is the length of the whole-day shift. Times are instants in UTC, so a day is 24 hours: a shift
// by whole days moves every time by the same amount, which keeps the order of entries and the
// time between them exactly. It does not look at any time zone, which is what keeps it safe: a
// wall-clock shift is not order-preserving in the hour that a daylight saving change repeats or
// skips.
const day = 24 * time.Hour

// ShiftWholeDays moves a time by a whole number of days (negative to move back).
func ShiftWholeDays(days int) func(time.Time) time.Time {
	return ShiftExact(time.Duration(days) * day)
}

// WholeDays returns the number of whole days (24-hour periods) to move from from so that it lands at or
// before to: rounded down, toward the past, in either direction. The newest entry of an import
// therefore never ends up after the time it was moved to, so an import moved to "now" has no
// entry in the future.
func WholeDays(from, to time.Time) int {
	d := to.Sub(from)
	days := d / day

	// Division truncates toward zero; round toward the past instead, also for a negative distance.
	if d < 0 && d%day != 0 {
		days--
	}

	return int(days)
}

// Bounds returns the earliest and latest envelope time (occurred_at) of the events, or
// zero times when there are none.
func Bounds(events []eventsourcing.Event) (first, last time.Time) {
	for _, e := range events {
		if first.IsZero() || e.OccurredAt.Before(first) {
			first = e.OccurredAt
		}

		if e.OccurredAt.After(last) {
			last = e.OccurredAt
		}
	}

	return first, last
}

// Event returns the event with its envelope times and every time in its payload shifted.
func (r *Retimer) Event(e eventsourcing.Event) (eventsourcing.Event, error) {
	out, err := rewrite(e, &visitor{
		time: func(v reflect.Value) error {
			t, ok := reflect.TypeAssert[time.Time](v)
			if !ok || t.IsZero() {
				return nil
			}

			v.Set(reflect.ValueOf(r.shift(t)))

			return nil
		},
	})
	if err != nil {
		return e, err
	}

	if !e.OccurredAt.IsZero() {
		out.OccurredAt = r.shift(e.OccurredAt)
	}

	if !e.RecordedAt.IsZero() {
		out.RecordedAt = r.shift(e.RecordedAt)
	}

	out.Metadata = maps.Clone(e.Metadata)

	return out, nil
}
