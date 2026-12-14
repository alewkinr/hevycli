package routine

import (
	"strings"
	"testing"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/output"
)

func TestRoutineSetRow(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	n := func(v int) *int { return &v }
	tests := []struct {
		name  string
		set   api.Set
		units string
		want  string
	}{
		{name: "fixed reps", set: api.Set{Index: 0, SetType: api.SetTypeNormal, WeightKg: f(60), Reps: n(8)}, want: "1|normal|60.0 kg|8"},
		{name: "range", set: api.Set{Index: 1, WeightKg: f(60), RepRange: &api.RepRange{Start: f(8), End: f(12.5)}}, want: "2|normal|60.0 kg|8-12.5"},
		{name: "start only", set: api.Set{RepRange: &api.RepRange{Start: f(8)}}, want: "1|normal|-|8+"},
		{name: "end only", set: api.Set{RepRange: &api.RepRange{End: f(12)}}, want: "1|normal|-|≤12"},
		{name: "empty range", set: api.Set{RepRange: &api.RepRange{}}, want: "1|normal|-|-"},
		{name: "no reps or weight", set: api.Set{SetType: api.SetTypeWarmup}, want: "1|warmup|-|-"},
		{name: "imperial", set: api.Set{WeightKg: f(100), Reps: n(5)}, units: "imperial", want: "1|normal|220.5 lbs|5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Join(routineSetRow(tt.set, tt.units), "|"); got != tt.want {
				t.Errorf("routineSetRow(%+v, %q) = %q, want %q", tt.set, tt.units, got, tt.want)
			}
		})
	}
}

// TestRoutineSetTable_Plain pins the -o plain format, which gains the Weight
// and Reps columns.
func TestRoutineSetTable_Plain(t *testing.T) {
	reps := 8
	table := output.NewSimpleTable([]string{"Set", "Type", "Weight", "Reps"})
	table.AddRow(routineSetRow(api.Set{SetType: api.SetTypeNormal, Reps: &reps}, "metric")...)

	got, err := output.NewPlainFormatter(output.Options{}).Format(table)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if want := "1|normal|-|8"; strings.TrimSpace(got) != want {
		t.Errorf("plain output = %q, want %q", got, want)
	}
}
