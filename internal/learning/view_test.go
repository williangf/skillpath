package learning_test

import (
	"testing"
	"time"

	"github.com/williangf/skillpath/internal/learning"
)

func TestPercent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		plan learning.PlanView
		want int
	}{
		{"nothing studied yet", learning.PlanView{Effort: 100 * hour, Left: 100 * hour}, 0},
		// 0.29 has no exact fraction: times a hundred it is a hair under 29.
		{"a share no fraction holds exactly", learning.PlanView{Effort: 100 * hour, Left: 71 * hour}, 29},
		{"two thirds are rounded down", learning.PlanView{Effort: 3 * hour, Left: hour}, 66},
		{"finished steps count as well", learning.PlanView{Finished: 40 * hour, Effort: 60 * hour, Left: 45 * hour}, 55},
		{"a minute short is not there", learning.PlanView{Effort: 10_000 * hour, Left: time.Minute}, 99},
		{"the time is in, and the steps are still open", learning.PlanView{Effort: 100 * hour}, 100},
		{"every step is done", learning.PlanView{Finished: 100 * hour}, 100},
		{"a goal that asked for nothing new", learning.PlanView{}, 100},
		// A hundred times this many nanoseconds does not fit in 64 bits.
		{"more study than a working life holds", learning.PlanView{Effort: 200_000 * hour, Left: 100_000 * hour}, 50},
		{"less than a second in all", learning.PlanView{Effort: 500 * time.Millisecond, Left: 300 * time.Millisecond}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.plan.Percent(); got != tt.want {
				t.Errorf("Percent() = %d, want %d (progress %v)", got, tt.want, tt.plan.Progress())
			}
		})
	}
}
