package stats

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

// setLocal sets time.Local for the duration of the test. Tests that use it
// must not run in parallel, because time.Local is process-wide.
func setLocal(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	prev := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = prev })
	return loc
}

// lateEvening is 21:00 Pacific on 2026-12-12, which is 2026-12-13 in UTC.
var lateEvening = time.Date(2026, 12, 13, 5, 0, 0, 0, time.UTC)

func benchWorkout(id string, start time.Time) api.Workout {
	w, r := 60.0, 5
	return api.Workout{
		ID:        id,
		StartTime: start,
		EndTime:   start.Add(time.Hour),
		Exercises: []api.Exercise{{
			Title: "Bench Press (Barbell)",
			Sets:  []api.Set{{WeightKg: &w, Reps: &r}},
		}},
	}
}

func TestCalculateStreaks_CurrentStreak(t *testing.T) {
	end := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		dates       []string
		wantCurrent int
	}{
		{name: "today and yesterday", dates: []string{"2026-12-12", "2026-12-13"}, wantCurrent: 2},
		// Regression: counting used to start at today and stop at once.
		{name: "ends yesterday", dates: []string{"2026-12-11", "2026-12-12"}, wantCurrent: 2},
		{name: "only yesterday", dates: []string{"2026-12-12"}, wantCurrent: 1},
		{name: "ended two days ago", dates: []string{"2026-12-10", "2026-12-11"}, wantCurrent: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			days := make(map[string]bool)
			for _, d := range tt.dates {
				days[d] = true
			}
			_, current := calculateStreaks(days, end)
			if current != tt.wantCurrent {
				t.Errorf("calculateStreaks(%v, %v) current = %d, want %d", tt.dates, end, current, tt.wantCurrent)
			}
		})
	}
}

// TestSummary_LocalDays checks that a late-evening workout counts on its local
// day: the day after, just past local midnight, the streak is still current.
func TestSummary_LocalDays(t *testing.T) {
	loc := setLocal(t, "America/Los_Angeles")
	now := time.Date(2026, 12, 13, 0, 30, 0, 0, loc) // 00:30 Pacific
	start := now.AddDate(0, 0, -7)

	stats := computeSummaryStats([]api.Workout{benchWorkout("w1", lateEvening)}, start, now)
	assert.Equal(t, 1, stats.Consistency.CurrentStreakDays)
	assert.Equal(t, "2026-12-13", stats.Period.End)
}

// TestRecords_LocalDateJSONKeepsUTC checks the JSON rule: dates the CLI
// computes are local calendar dates, while API timestamps stay UTC.
func TestRecords_LocalDateJSONKeepsUTC(t *testing.T) {
	setLocal(t, "America/Los_Angeles")
	w := benchWorkout("w1", lateEvening)

	records := computeRecords([]api.Workout{w}, "", 10)
	require.NotEmpty(t, records.PersonalRecords)
	assert.Equal(t, "2026-12-12", records.PersonalRecords[0].Date)

	b, err := json.Marshal(w)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"start_time":"2026-12-13T05:00:00Z"`)
}
