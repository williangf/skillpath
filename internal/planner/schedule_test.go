package planner_test

import (
	"encoding/json/v2"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/catalog"
	"github.com/williangf/skillpath/internal/planner"
)

// 7 December 2026 is a Monday.
var monday = planner.Date(2026, time.December, 7)

func day(t *testing.T, s string) planner.Day {
	t.Helper()
	d, err := planner.ParseDay(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSchedule(t *testing.T) {
	t.Parallel()
	ninety := planner.Pace{PerDay: 90 * time.Minute, Days: planner.Workdays}

	type slot struct {
		start, end string
	}
	tests := []struct {
		name   string
		left   []time.Duration
		pace   planner.Pace
		start  planner.Day
		want   []slot
		finish string
	}{
		{
			name:  "nothing to do",
			pace:  ninety,
			start: monday,
		},
		{
			name:   "a step fills whole days",
			left:   []time.Duration{3 * hour},
			pace:   ninety,
			start:  monday,
			want:   []slot{{"2026-12-07", "2026-12-08"}},
			finish: "2026-12-08",
		},
		{
			name:  "the rest of a day goes to the next step",
			left:  []time.Duration{3 * hour, hour, 0, 2 * hour},
			pace:  ninety,
			start: monday,
			want: []slot{
				{"2026-12-07", "2026-12-08"}, // Monday and Tuesday
				{"2026-12-09", "2026-12-09"}, // an hour on Wednesday
				{"2026-12-09", "2026-12-09"}, // nothing left: takes no time
				{"2026-12-09", "2026-12-10"}, // the last half hour of Wednesday, then Thursday
			},
			finish: "2026-12-10",
		},
		{
			name:   "a step that ends a day leaves the next step the next day",
			left:   []time.Duration{90 * time.Minute, 30 * time.Minute},
			pace:   ninety,
			start:  monday,
			want:   []slot{{"2026-12-07", "2026-12-07"}, {"2026-12-08", "2026-12-08"}},
			finish: "2026-12-08",
		},
		{
			name:   "weekends are skipped",
			left:   []time.Duration{9 * hour}, // six sessions: Monday to Friday, then Monday
			pace:   ninety,
			start:  monday,
			want:   []slot{{"2026-12-07", "2026-12-14"}},
			finish: "2026-12-14",
		},
		{
			name:   "starting on a day off waits for the first study day",
			left:   []time.Duration{hour},
			pace:   ninety,
			start:  monday.AddDays(5), // Saturday
			want:   []slot{{"2026-12-14", "2026-12-14"}},
			finish: "2026-12-14",
		},
		{
			name:   "one day a week",
			left:   []time.Duration{4 * hour},
			pace:   planner.Pace{PerDay: 2 * hour, Days: planner.WeekdaysOf(time.Saturday)},
			start:  monday,
			want:   []slot{{"2026-12-12", "2026-12-19"}},
			finish: "2026-12-19",
		},
		{
			name:   "a finished step at the end does not move the finish",
			left:   []time.Duration{hour, 0},
			pace:   ninety,
			start:  monday,
			want:   []slot{{"2026-12-07", "2026-12-07"}, {"2026-12-07", "2026-12-07"}},
			finish: "2026-12-07",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := planner.Schedule(tt.left, tt.pace, tt.start)
			if err != nil {
				t.Fatalf("Schedule() error: %v", err)
			}

			var slots []slot
			var total time.Duration
			for i, s := range got.Slots {
				slots = append(slots, slot{s.Start.String(), s.End.String()})
				if s.Left != tt.left[i] {
					t.Errorf("slot %d holds %v, want %v", i, s.Left, tt.left[i])
				}
				total += tt.left[i]
			}
			if !slices.Equal(slots, tt.want) {
				t.Errorf("slots = %v\nwant    %v", slots, tt.want)
			}
			if got.Finish.String() != tt.finish || got.Left != total {
				t.Errorf("finish %q with %v left, want %q with %v", got.Finish, got.Left, tt.finish, total)
			}
		})
	}
}

func TestScheduleNeedsAPaceItCanUse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pace planner.Pace
	}{
		{"zero pace", planner.Pace{}},
		{"no days", planner.Pace{PerDay: hour}},
		{"no time", planner.Pace{Days: planner.Workdays}},
		{"too little a day", planner.Pace{PerDay: 5 * time.Minute, Days: planner.Workdays}},
		{"more than half the day", planner.Pace{PerDay: 13 * hour, Days: planner.Workdays}},
		{"a day that does not exist", planner.Pace{PerDay: hour, Days: 1 << 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := planner.Schedule([]time.Duration{hour}, tt.pace, monday); !errors.Is(err, planner.ErrPace) {
				t.Errorf("Schedule() error = %v, want ErrPace", err)
			}
		})
	}
	if err := planner.DefaultPace.Validate(); err != nil {
		t.Errorf("the default pace is invalid: %v", err)
	}
}

// Asking for the same plan a day later moves it by a day. That is all a
// skipped session needs to show up.
func TestScheduleASkippedDayMovesTheFinish(t *testing.T) {
	t.Parallel()
	left := []time.Duration{6 * hour}

	onTime, err := planner.Schedule(left, planner.DefaultPace, monday)
	if err != nil {
		t.Fatal(err)
	}
	late, err := planner.Schedule(left, planner.DefaultPace, monday.AddDays(1))
	if err != nil {
		t.Fatal(err)
	}
	if onTime.Finish != day(t, "2026-12-10") || late.Finish != day(t, "2026-12-11") {
		t.Errorf("finish %v, then %v a day later; want Thursday and Friday", onTime.Finish, late.Finish)
	}
}

func TestFit(t *testing.T) {
	t.Parallel()
	pace := planner.Pace{PerDay: 2 * hour, Days: planner.Workdays}

	tests := []struct {
		name     string
		left     time.Duration
		deadline string
		want     planner.Budget
	}{
		{
			name:     "fits with days to spare",
			left:     6 * hour, // Monday to Wednesday
			deadline: "2026-12-11",
			want:     planner.Budget{Available: 10 * hour, Needed: 6 * hour, SpareDays: 2},
		},
		{
			name:     "fits exactly",
			left:     10 * hour,
			deadline: "2026-12-11",
			want:     planner.Budget{Available: 10 * hour, Needed: 10 * hour},
		},
		{
			name:     "does not fit: says how much is short and what pace would do",
			left:     14 * hour,
			deadline: "2026-12-11",
			want:     planner.Budget{Available: 10 * hour, Needed: 14 * hour, Short: 4 * hour, Required: 3 * hour},
		},
		{
			name:     "the pace that would fit is rounded up to a quarter of an hour",
			left:     11 * hour, // 2h12m a day over five days
			deadline: "2026-12-11",
			want:     planner.Budget{Available: 10 * hour, Needed: 11 * hour, Short: hour, Required: 2*hour + 15*time.Minute},
		},
		{
			name:     "a weekend before the deadline adds no time",
			left:     10 * hour,
			deadline: "2026-12-13",
			want:     planner.Budget{Available: 10 * hour, Needed: 10 * hour, SpareDays: 2},
		},
		{
			name:     "a deadline in the past leaves nothing",
			left:     hour,
			deadline: "2026-12-01",
			want:     planner.Budget{Needed: hour, Short: hour},
		},
		{
			name:     "nothing left is always on track",
			deadline: "2026-12-11",
			want:     planner.Budget{Available: 10 * hour, SpareDays: 4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var left []time.Duration
			if tt.left > 0 {
				left = []time.Duration{tt.left}
			}
			timeline, err := planner.Schedule(left, pace, monday)
			if err != nil {
				t.Fatal(err)
			}
			tt.want.Deadline = day(t, tt.deadline)
			got := planner.Fit(timeline, pace, monday, tt.want.Deadline)
			if got != tt.want {
				t.Errorf("Fit() = %+v\nwant    %+v", got, tt.want)
			}
			if got.OnTrack() != (tt.want.Short == 0) {
				t.Errorf("OnTrack() = %t with %v short", got.OnTrack(), got.Short)
			}
			for _, s := range timeline.Slots {
				if got.Late(s) != (s.End > tt.want.Deadline) {
					t.Errorf("Late(%+v) = %t against %v", s, got.Late(s), tt.want.Deadline)
				}
			}
		})
	}
}

func TestCompare(t *testing.T) {
	t.Parallel()
	key := func(skill int, to catalog.Level) planner.StepKey {
		return planner.StepKey{Skill: catalog.SkillID(skill), To: to}
	}
	a, b, c, d := key(1, catalog.Beginner), key(2, catalog.Beginner), key(3, catalog.Advanced), key(4, catalog.Beginner)

	before := planner.Snapshot{Steps: []planner.StepKey{a, b, c}, Left: 30 * hour, Finish: monday.AddDays(20)}

	if same := planner.Compare(before, before); !same.Same() || same.Delay() != 0 {
		t.Errorf("comparing a snapshot with itself gives %+v", same)
	}

	after := planner.Snapshot{Steps: []planner.StepKey{c, b, d}, Left: 42 * hour, Finish: monday.AddDays(27)}
	got := planner.Compare(before, after)
	if got.Same() {
		t.Fatal("two different snapshots compare as the same")
	}
	if !slices.Equal(got.Added, []planner.StepKey{d}) || !slices.Equal(got.Removed, []planner.StepKey{a}) || !got.Reordered {
		t.Errorf("Compare() = added %v, removed %v, reordered %t; want [d], [a] and true", got.Added, got.Removed, got.Reordered)
	}
	if got.Delay() != 7 || got.LeftAfter-got.LeftBefore != 12*hour {
		t.Errorf("Compare() = %d days later and %v more, want 7 days and 12h", got.Delay(), got.LeftAfter-got.LeftBefore)
	}

	// Removing a step does not count as reordering the ones that stay.
	shorter := planner.Snapshot{Steps: []planner.StepKey{a, c}, Left: 20 * hour, Finish: monday.AddDays(10)}
	if got := planner.Compare(before, shorter); got.Reordered || got.Delay() != -10 {
		t.Errorf("Compare() = reordered %t, delay %d; want false and -10", got.Reordered, got.Delay())
	}

	// A plan with nothing left has no finish date, and that is no delay.
	if got := planner.Compare(before, planner.Snapshot{}); got.Delay() != 0 || got.Same() {
		t.Errorf("Compare() with an empty plan = %+v", got)
	}
}

func TestSnap(t *testing.T) {
	t.Parallel()
	w := realWorld(t)
	path := w.plan(planner.Request{Targets: w.targets("Docker:beginner")})

	var left []time.Duration
	for _, s := range path.Steps {
		left = append(left, s.Effort)
	}
	timeline, err := planner.Schedule(left, planner.DefaultPace, monday)
	if err != nil {
		t.Fatal(err)
	}
	snap := planner.Snap(path, timeline)
	want := []planner.StepKey{
		{Skill: w.id("Linux"), To: catalog.Beginner},
		{Skill: w.id("Docker"), To: catalog.Beginner},
	}
	if !slices.Equal(snap.Steps, want) || snap.Left != path.Effort() || snap.Finish != timeline.Finish {
		t.Errorf("Snap() = %+v, want steps %v, %v left, finish %v", snap, want, path.Effort(), timeline.Finish)
	}
}

func TestDay(t *testing.T) {
	t.Parallel()

	if got := monday.Weekday(); got != time.Monday {
		t.Errorf("%v is a %v, want Monday", monday, got)
	}
	if got := monday.AddDays(30).String(); got != "2027-01-06" {
		t.Errorf("thirty days after %v is %s, want 2027-01-06", monday, got)
	}
	if got := planner.Date(2027, time.March, 1).Sub(planner.Date(2027, time.February, 1)); got != 28 {
		t.Errorf("February 2027 has %d days, want 28", got)
	}

	// The date is the one on the person's own calendar, whatever instant
	// that is elsewhere.
	tokyo := time.FixedZone("UTC+9", 9*60*60)
	lateEvening := time.Date(2026, time.December, 7, 23, 30, 0, 0, tokyo)
	if got := planner.DayOf(lateEvening); got != monday {
		t.Errorf("DayOf(%v) = %v, want %v", lateEvening, got, monday)
	}
	if got := planner.DayOf(lateEvening.UTC()); got != monday {
		t.Errorf("DayOf(%v) = %v, want %v", lateEvening.UTC(), got, monday)
	}
	if got := planner.DayOf(lateEvening.Add(time.Hour)); got != monday.AddDays(1) {
		t.Errorf("an hour later is %v, want the next day", got)
	}
}

func TestDayAsText(t *testing.T) {
	t.Parallel()
	type record struct {
		Start    planner.Day `json:"start"`
		Deadline planner.Day `json:"deadline"`
	}

	data, err := json.Marshal(record{Start: monday})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"start":"2026-12-07","deadline":""}`; string(data) != want {
		t.Errorf("Marshal() = %s, want %s", data, want)
	}
	var back record
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Start != monday || !back.Deadline.IsZero() {
		t.Errorf("Unmarshal() = %+v, want the same dates back", back)
	}

	for _, bad := range []string{"07/12/2026", "2026-13-01", "tomorrow"} {
		if _, err := planner.ParseDay(bad); err == nil {
			t.Errorf("ParseDay(%q) succeeded", bad)
		}
	}
	if err := json.Unmarshal([]byte(`{"start":"soon"}`), &back); err == nil {
		t.Error("Unmarshal() accepted a date that is not one")
	}
}

func TestWeekdays(t *testing.T) {
	t.Parallel()

	if got := planner.Workdays.List(); !slices.Equal(got, []time.Weekday{
		time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday,
	}) {
		t.Errorf("Workdays.List() = %v", got)
	}
	weekend := planner.WeekdaysOf(time.Sunday, time.Saturday)
	if weekend.Count() != 2 || !weekend.Has(time.Sunday) || weekend.Has(time.Monday) {
		t.Errorf("the weekend set is wrong: %07b", weekend)
	}
	// A week is shown from Monday, so Sunday comes last.
	if got := weekend.List(); !slices.Equal(got, []time.Weekday{time.Saturday, time.Sunday}) {
		t.Errorf("weekend.List() = %v, want Saturday then Sunday", got)
	}
	if planner.EveryDay.Count() != 7 || planner.Weekdays(0).Count() != 0 {
		t.Error("Count() is wrong at the ends")
	}
	if got := (planner.Pace{PerDay: 90 * time.Minute, Days: planner.Workdays}).PerWeek(); got != 7*hour+30*time.Minute {
		t.Errorf("PerWeek() = %v, want 7h30m", got)
	}
}
