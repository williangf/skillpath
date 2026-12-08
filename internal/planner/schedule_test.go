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
			got, err := planner.Calendar{Pace: tt.pace, Start: tt.start}.Schedule(tt.left)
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
		{"a day that does not exist beside one that does", planner.Pace{PerDay: hour, Days: planner.WeekdaysOf(time.Sunday) | 1<<7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			study := planner.Calendar{Pace: tt.pace, Start: monday}
			if _, err := study.Schedule([]time.Duration{hour}); !errors.Is(err, planner.ErrPace) {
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

	onTime, err := planner.Calendar{Pace: planner.DefaultPace, Start: monday}.Schedule(left)
	if err != nil {
		t.Fatal(err)
	}
	late, err := planner.Calendar{Pace: planner.DefaultPace, Start: monday.AddDays(1)}.Schedule(left)
	if err != nil {
		t.Fatal(err)
	}
	if onTime.Finish != day(t, "2026-12-10") || late.Finish != day(t, "2026-12-11") {
		t.Errorf("finish %v, then %v a day later; want Thursday and Friday", onTime.Finish, late.Finish)
	}
}

// Time already studied on the start day is gone. Without this, logging
// today's session would make the plan end a day sooner, and the next
// morning would take that day back.
func TestScheduleCountsWhatWasStudiedToday(t *testing.T) {
	t.Parallel()
	left := []time.Duration{6 * hour} // four days at ninety minutes

	tests := []struct {
		name          string
		start         planner.Day
		used          time.Duration
		first, finish string
	}{
		{name: "nothing yet", start: monday, first: "2026-12-07", finish: "2026-12-10"},
		{name: "part of the share", start: monday, used: 30 * time.Minute, first: "2026-12-07", finish: "2026-12-11"},
		{name: "the whole share", start: monday, used: 90 * time.Minute, first: "2026-12-08", finish: "2026-12-11"},
		{name: "more than the share", start: monday, used: 5 * hour, first: "2026-12-08", finish: "2026-12-11"},
		{name: "on a day off", start: monday.AddDays(-2), used: 2 * hour, first: "2026-12-07", finish: "2026-12-10"},
		{name: "a negative amount", start: monday, used: -hour, first: "2026-12-07", finish: "2026-12-10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			study := planner.Calendar{Pace: planner.DefaultPace, Start: tt.start, Used: tt.used}
			got, err := study.Schedule(left)
			if err != nil {
				t.Fatal(err)
			}
			if got.Slots[0].Start != day(t, tt.first) || got.Finish != day(t, tt.finish) {
				t.Errorf("the step runs from %v to %v, want %s to %s", got.Slots[0].Start, got.Finish, tt.first, tt.finish)
			}
		})
	}
}

func TestFitCountsWhatWasStudiedToday(t *testing.T) {
	t.Parallel()
	study := planner.Calendar{Pace: planner.DefaultPace, Start: monday, Used: 90 * time.Minute}
	friday := monday.AddDays(4)

	fits, err := study.Schedule([]time.Duration{6 * hour})
	if err != nil {
		t.Fatal(err)
	}
	if got := study.Fit(fits, friday); !got.OnTrack() || got.Available != 6*hour || got.SpareDays != 0 {
		t.Errorf("Fit() = %+v, want 6h available, all of them needed", got)
	}

	tight, err := study.Schedule([]time.Duration{7 * hour})
	if err != nil {
		t.Fatal(err)
	}
	// Seven hours left and ninety minutes done: 8h30 over five days.
	if got := study.Fit(tight, friday); got.Short != hour || got.Required != 105*time.Minute {
		t.Errorf("Fit() = %+v, want 1h short and 1h45m a day", got)
	}

	// A day off has no share to use up.
	weekend := planner.Calendar{Pace: planner.DefaultPace, Start: monday.AddDays(-2), Used: 3 * hour}
	if got := weekend.Fit(fits, friday); got.Available != 7*hour+30*time.Minute {
		t.Errorf("Fit() from a Saturday has %v available, want 7h30m", got.Available)
	}
	// Nor does what was studied on it count towards a study day's share:
	// eight hours over the five days of the week is 1h36m a day.
	long, err := weekend.Schedule([]time.Duration{8 * hour})
	if err != nil {
		t.Fatal(err)
	}
	if got := weekend.Fit(long, friday); got.Short != 30*time.Minute || got.Required != 105*time.Minute {
		t.Errorf("Fit() from a Saturday = %+v, want 30m short and 1h45m a day", got)
	}
}

func TestFitAsksForAPaceThatReallyFits(t *testing.T) {
	t.Parallel()
	friday := monday.AddDays(4)

	tests := []struct {
		name string
		used time.Duration
		left time.Duration
		want time.Duration
	}{
		// Twelve hours over the four days that are left: a share of three
		// hours is below what was done today, so today adds nothing.
		{name: "far more than the share was studied today", used: 4 * hour, left: 12 * hour, want: 3 * hour},
		// 13h over four days is 3h15m, still below the four hours done.
		{name: "rounded up to a quarter of an hour", used: 4 * hour, left: 13 * hour, want: 3*hour + 15*time.Minute},
		// 20h over four days would be 5h, above the 4h done: today gives
		// what is left of its share, and (20h+4h)/5 comes to 4h48m.
		{name: "a share above what was done uses the rest of today", used: 4 * hour, left: 20 * hour, want: 5 * hour},
		{name: "nothing studied yet", left: 12 * hour, want: 2*hour + 30*time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			study := planner.Calendar{Pace: planner.DefaultPace, Start: monday, Used: tt.used}
			timeline, err := study.Schedule([]time.Duration{tt.left})
			if err != nil {
				t.Fatal(err)
			}
			got := study.Fit(timeline, friday)
			if got.Required != tt.want {
				t.Fatalf("Fit() asks for %v a day, want %v", got.Required, tt.want)
			}

			// The proof: at that pace the path ends by the deadline, and a
			// quarter of an hour less would not do.
			for _, try := range []struct {
				perDay time.Duration
				fits   bool
			}{{tt.want, true}, {tt.want - 15*time.Minute, false}} {
				at := planner.Calendar{Pace: planner.Pace{PerDay: try.perDay, Days: planner.Workdays}, Start: monday, Used: tt.used}
				timeline, err := at.Schedule([]time.Duration{tt.left})
				if err != nil {
					t.Fatal(err)
				}
				if fits := timeline.Finish <= friday; fits != try.fits {
					t.Errorf("at %v a day the path ends on %v: fits = %t, want %t", try.perDay, timeline.Finish, fits, try.fits)
				}
			}
		})
	}
}

func TestFitAfterTheDeadlineHasPassed(t *testing.T) {
	t.Parallel()
	// Time studied today must not be taken off a budget that is empty.
	study := planner.Calendar{Pace: planner.DefaultPace, Start: monday, Used: hour}
	timeline, err := study.Schedule([]time.Duration{3 * hour})
	if err != nil {
		t.Fatal(err)
	}
	got := study.Fit(timeline, monday.AddDays(-1))
	want := planner.Budget{Deadline: monday.AddDays(-1), Needed: 3 * hour, Short: 3 * hour}
	if got != want {
		t.Errorf("Fit() = %+v\nwant    %+v", got, want)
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
			timeline, err := planner.Calendar{Pace: pace, Start: monday}.Schedule(left)
			if err != nil {
				t.Fatal(err)
			}
			tt.want.Deadline = day(t, tt.deadline)
			got := planner.Calendar{Pace: pace, Start: monday}.Fit(timeline, tt.want.Deadline)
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
	timeline, err := planner.Calendar{Pace: planner.DefaultPace, Start: monday}.Schedule(left)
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

	// The last of these is a date, and the one a Day cannot hold: it would
	// read as no date.
	for _, bad := range []string{"07/12/2026", "2026-13-01", "tomorrow", "1970-01-01"} {
		if d, err := planner.ParseDay(bad); err == nil {
			t.Errorf("ParseDay(%q) = %v, want an error", bad, d)
		}
	}
	for text, want := range map[string]planner.Day{"1970-01-02": 1, "1969-12-31": -1} {
		if d, err := planner.ParseDay(text); err != nil || d != want {
			t.Errorf("ParseDay(%q) = %v, %v; want day %d", text, d, err, want)
		}
	}
	for _, bad := range []string{`{"start":"soon"}`, `{"deadline":"1970-01-01"}`} {
		if err := json.Unmarshal([]byte(bad), &back); err == nil {
			t.Errorf("Unmarshal(%s) accepted a date that is not one", bad)
		}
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
