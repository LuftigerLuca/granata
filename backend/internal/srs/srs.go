// Package srs decides when something learned is repeated. It implements the SM-2
// algorithm (https://super-memory.com/english/ol/sm2.htm) as a pure function.
package srs

import (
	"math"
	"time"
)

const (
	// StartEase is the ease of something that was never reviewed.
	StartEase = 2.5
	// MaxInterval is the longest pause in days. Maps change, so nothing is gone for years.
	MaxInterval = 365

	minEase       = 1.3
	firstInterval = 1
	nextInterval  = 6
	// passing is the lowest quality that counts as remembered.
	passing = 3
)

// Grade is how well somebody remembered.
type Grade string

// The grades. SM-2 rates the quality of an answer from 0 to 5; these are the steps
// that a person can tell apart.
const (
	Again Grade = "again" // forgotten
	Hard  Grade = "hard"  // remembered with serious difficulty
	Good  Grade = "good"  // remembered after a hesitation
	Easy  Grade = "easy"  // remembered at once
)

var qualities = map[Grade]int{Again: 1, Hard: 3, Good: 4, Easy: 5}

// Valid reports whether g is one of the grades.
func (g Grade) Valid() bool { return qualities[g] > 0 }

// Passed reports whether the answer counts as remembered.
func (g Grade) Passed() bool { return qualities[g] >= passing }

// State is what the algorithm knows about one thing to learn.
type State struct {
	// Repetitions counts the passed reviews in a row.
	Repetitions int
	// Interval is the pause in days that led to Due.
	Interval int
	// Ease says how fast the interval grows, at least 1.3.
	Ease float64
	// Due is the day of the next review at midnight UTC, zero before the first one.
	Due time.Time
}

// Review returns the state after a review on the day of now.
//
// A failed review starts over with the next day. A passed one before the due day
// changes nothing: remembering something again after five minutes says little, and
// otherwise a few reviews in a row would push it months away.
func Review(s State, grade Grade, now time.Time) State {
	today := Day(now)
	if !grade.Passed() {
		return State{Interval: firstInterval, Ease: s.Ease, Due: today.AddDate(0, 0, firstInterval)}
	}
	if today.Before(s.Due) {
		return s
	}

	next := State{Repetitions: s.Repetitions + 1}
	switch next.Repetitions {
	case 1:
		next.Interval = firstInterval
	case 2:
		next.Interval = nextInterval
	default:
		next.Interval = min(int(math.Ceil(float64(s.Interval)*s.Ease)), MaxInterval)
	}
	missing := float64(5 - qualities[grade])
	next.Ease = max(s.Ease+0.1-missing*(0.08+missing*0.02), minEase)
	next.Due = today.AddDate(0, 0, next.Interval)
	return next
}

// Day returns the day of t at midnight. Days are those of UTC, for every user.
func Day(t time.Time) time.Time {
	return t.UTC().Truncate(24 * time.Hour)
}
