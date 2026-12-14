package workout

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// setLocal sets time.Local for the duration of the test. Tests that use it
// must not run in parallel, because time.Local is process-wide.
func setLocal(t *testing.T, loc *time.Location) {
	t.Helper()
	prev := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = prev })
}

func mustLoad(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

func TestLocalDayStart(t *testing.T) {
	la := mustLoad(t, "America/Los_Angeles")
	santiago := mustLoad(t, "America/Santiago")

	tests := []struct {
		name   string
		loc    *time.Location
		date   string
		offset int
		want   string // RFC 3339 in UTC
	}{
		{name: "LA winter midnight", loc: la, date: "2026-12-13", want: "2026-12-13T08:00:00Z"},
		{name: "LA next day", loc: la, date: "2026-12-13", offset: 1, want: "2026-12-14T08:00:00Z"},
		{name: "LA month rollover", loc: la, date: "2026-12-31", offset: 1, want: "2027-01-01T08:00:00Z"},
		// 2026-03-08 is 23 hours long in LA: the next day starts 23h later.
		{name: "LA spring-forward day", loc: la, date: "2026-03-08", offset: 1, want: "2026-03-09T07:00:00Z"},
		// Santiago skips 00:00-01:00 on 2026-09-06; the day starts at 01:00 -03.
		{name: "Santiago skipped midnight", loc: santiago, date: "2026-09-06", want: "2026-09-06T04:00:00Z"},
		{name: "UTC", loc: time.UTC, date: "2026-12-13", want: "2026-12-13T00:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setLocal(t, tt.loc)
			got, err := localDayStart(tt.date, tt.offset)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.UTC().Format(time.RFC3339))
		})
	}

	t.Run("invalid date", func(t *testing.T) {
		_, err := localDayStart("2026-13-01", 0)
		assert.Error(t, err)
	})
}

func TestParseDateRange_LocalDay(t *testing.T) {
	setLocal(t, mustLoad(t, "America/Los_Angeles"))

	r, err := parseDateRange("2026-12-13", true, "2026-12-13", true)
	require.NoError(t, err)

	at := func(s string) api.Workout {
		ts, err := time.Parse(time.RFC3339, s)
		require.NoError(t, err)
		return api.Workout{ID: s, StartTime: ts}
	}
	workouts := []api.Workout{
		at("2026-12-14T07:30:00Z"), // 23:30 Pacific on the 13th: in
		at("2026-12-13T08:00:00Z"), // 00:00 Pacific on the 13th: in
		at("2026-12-13T07:59:59Z"), // 23:59:59 Pacific on the 12th: out
		at("2026-12-14T08:00:00Z"), // 00:00 Pacific on the 14th: out
	}
	var got []string
	for _, w := range filterByDate(workouts, r) {
		got = append(got, w.ID)
	}
	assert.Equal(t, []string{"2026-12-14T07:30:00Z", "2026-12-13T08:00:00Z"}, got)
}

func TestDisplayTimesAreLocal(t *testing.T) {
	setLocal(t, mustLoad(t, "America/Los_Angeles"))
	ts := time.Date(2026, 12, 13, 18, 0, 0, 0, time.UTC) // 10:00 Pacific

	deletedAt := ts
	ev := api.WorkoutEvent{Type: api.EventTypeDeleted, ID: "w1", DeletedAt: &deletedAt}
	assert.Equal(t, "2026-12-13 10:00:00", formatEventTime(ev, "2006-01-02 15:04:05"))

	desc := workoutDescription(api.Workout{ID: "abcdefgh12", StartTime: ts})
	assert.Contains(t, desc, "Dec 13, 2026 10:00")
}
