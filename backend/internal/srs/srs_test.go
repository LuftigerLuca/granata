package srs_test

import (
	"math"
	"testing"
	"time"

	"github.com/LuftigerLuca/granata/backend/internal/srs"
)

var (
	now   = time.Date(2031, 2, 27, 15, 4, 5, 0, time.UTC)
	today = time.Date(2031, 2, 27, 0, 0, 0, 0, time.UTC)
)

func day(offset int) time.Time { return today.AddDate(0, 0, offset) }

func check(t *testing.T, got, want srs.State) {
	t.Helper()
	if got.Repetitions != want.Repetitions || got.Interval != want.Interval || !got.Due.Equal(want.Due) || math.Abs(got.Ease-want.Ease) > 1e-9 {
		t.Errorf("Review() = %+v, want %+v", got, want)
	}
}

func TestReview(t *testing.T) {
	fresh := srs.State{Ease: srs.StartEase}
	once := srs.State{Repetitions: 1, Interval: 1, Ease: 2.5, Due: today}
	twice := srs.State{Repetitions: 2, Interval: 6, Ease: 2.5, Due: today}
	hardest := srs.State{Repetitions: 5, Interval: 10, Ease: 1.3, Due: today}
	early := srs.State{Repetitions: 2, Interval: 6, Ease: 2.5, Due: day(1)}

	for name, tc := range map[string]struct {
		state srs.State
		grade srs.Grade
		want  srs.State
	}{
		"first, again": {fresh, srs.Again, srs.State{Interval: 1, Ease: 2.5, Due: day(1)}},
		"first, hard":  {fresh, srs.Hard, srs.State{Repetitions: 1, Interval: 1, Ease: 2.36, Due: day(1)}},
		"first, good":  {fresh, srs.Good, srs.State{Repetitions: 1, Interval: 1, Ease: 2.5, Due: day(1)}},
		"first, easy":  {fresh, srs.Easy, srs.State{Repetitions: 1, Interval: 1, Ease: 2.6, Due: day(1)}},

		"second, again": {once, srs.Again, srs.State{Interval: 1, Ease: 2.5, Due: day(1)}},
		"second, hard":  {once, srs.Hard, srs.State{Repetitions: 2, Interval: 6, Ease: 2.36, Due: day(6)}},
		"second, good":  {once, srs.Good, srs.State{Repetitions: 2, Interval: 6, Ease: 2.5, Due: day(6)}},
		"second, easy":  {once, srs.Easy, srs.State{Repetitions: 2, Interval: 6, Ease: 2.6, Due: day(6)}},

		"third, again": {twice, srs.Again, srs.State{Interval: 1, Ease: 2.5, Due: day(1)}},
		"third, hard":  {twice, srs.Hard, srs.State{Repetitions: 3, Interval: 15, Ease: 2.36, Due: day(15)}},
		"third, good":  {twice, srs.Good, srs.State{Repetitions: 3, Interval: 15, Ease: 2.5, Due: day(15)}},
		"third, easy":  {twice, srs.Easy, srs.State{Repetitions: 3, Interval: 15, Ease: 2.6, Due: day(15)}},

		"the ease has a lower limit": {hardest, srs.Hard, srs.State{Repetitions: 6, Interval: 13, Ease: 1.3, Due: day(13)}},
		"a part of a day is a whole one": {
			srs.State{Repetitions: 3, Interval: 15, Ease: 2.5, Due: today}, srs.Good,
			srs.State{Repetitions: 4, Interval: 38, Ease: 2.5, Due: day(38)},
		},
		"the interval has an upper limit": {
			srs.State{Repetitions: 9, Interval: 300, Ease: 2.5, Due: today}, srs.Good,
			srs.State{Repetitions: 10, Interval: srs.MaxInterval, Ease: 2.5, Due: day(srs.MaxInterval)},
		},
		"overdue counts from today": {
			srs.State{Repetitions: 1, Interval: 1, Ease: 2.5, Due: day(-30)}, srs.Good,
			srs.State{Repetitions: 2, Interval: 6, Ease: 2.5, Due: day(6)},
		},
		"early and passed": {early, srs.Easy, early},
		"early and failed": {early, srs.Again, srs.State{Interval: 1, Ease: 2.5, Due: day(1)}},
	} {
		t.Run(name, func(t *testing.T) { check(t, srs.Review(tc.state, tc.grade, now), tc.want) })
	}
}

func TestIntervalsGrowUntilSomethingIsForgotten(t *testing.T) {
	state, at := srs.State{Ease: srs.StartEase}, now
	for i, step := range []struct {
		grade    srs.Grade
		interval int
	}{
		{srs.Good, 1}, {srs.Good, 6}, {srs.Good, 15}, {srs.Good, 38}, {srs.Good, 95},
		{srs.Again, 1}, {srs.Good, 1}, {srs.Good, 6},
	} {
		state = srs.Review(state, step.grade, at)
		if state.Interval != step.interval {
			t.Fatalf("review %d: interval = %d, want %d", i+1, state.Interval, step.interval)
		}
		at = state.Due
	}
}

func TestGrades(t *testing.T) {
	for grade, want := range map[srs.Grade][2]bool{
		srs.Again: {true, false}, srs.Hard: {true, true}, srs.Good: {true, true}, srs.Easy: {true, true}, "perfect": {false, false}, "": {false, false},
	} {
		if grade.Valid() != want[0] || grade.Passed() != want[1] {
			t.Errorf("%q: valid %v, passed %v, want %v", grade, grade.Valid(), grade.Passed(), want)
		}
	}
}

func TestADayIsOneOfUTC(t *testing.T) {
	berlin := time.FixedZone("Berlin", 60*60)
	if got := srs.Day(time.Date(2031, 2, 28, 0, 30, 0, 0, berlin)); !got.Equal(today) {
		t.Errorf("Day() = %v, want %v", got, today)
	}
}
