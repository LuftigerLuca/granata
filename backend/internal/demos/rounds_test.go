package demos_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
)

func TestRoundsOfADemo(t *testing.T) {
	ctx := context.Background()
	quiet := demofile.Round{Number: 4, Start: 5000, FreezeEnd: 6000, End: 6032}
	afterTheEnd := testThrow
	afterTheEnd.Tick = 4481
	f := newFixture(t, func(context.Context, io.Reader) (demofile.Demo, error) {
		return demofile.Demo{Map: "de_nuke", Throws: []demofile.Throw{testThrow, afterTheEnd}, Rounds: []demofile.Round{quiet, testRound}}, nil
	})
	id := f.upload(t, validDemo)
	if got := f.get(t, id); got.Rounds != nil {
		t.Errorf("a waiting demo has %d rounds, want nil", *got.Rounds)
	}
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, id); got.Rounds == nil || *got.Rounds != 2 {
		t.Errorf("Rounds = %v, want 2", got.Rounds)
	}

	third := demos.Round{Number: 3, Duration: 10, Planted: new(5.0)}
	if got, err := f.Rounds(ctx, alice, id); err != nil || !reflect.DeepEqual(got, []demos.Round{third, {Number: 4, Duration: 0.5}}) {
		t.Errorf("Rounds() = %+v, %v", got, err)
	}

	// The altitudes of the test round are on both levels of Nuke, and the middle of the way
	// upstairs is only kept because the level changes after it.
	want := demos.RoundDetails{
		Round: third, PlantedAt: &demos.RoundPosition{X: 640, Layer: "lower"},
		Players: []demos.RoundPlayer{
			{ID: 7, Name: "s1mple", Side: dbgen.TeamSideT, Died: new(7.5), Carried: []demos.RoundSpan{{From: 0, To: 5}}, Path: []demos.RoundPoint{
				{Time: 0, RoundPosition: demos.RoundPosition{X: 0, Layer: "default"}, Yaw: 90},
				{Time: 2.5, RoundPosition: demos.RoundPosition{X: 320, Layer: "default"}, Yaw: 90},
				{Time: 5, RoundPosition: demos.RoundPosition{X: 640, Layer: "lower"}, Yaw: 90},
				{Time: 7.5, RoundPosition: demos.RoundPosition{X: 640, Layer: "lower"}, Yaw: 90},
			}},
			{ID: 8, Name: "ropz", Side: dbgen.TeamSideCt, Carried: []demos.RoundSpan{}, Path: []demos.RoundPoint{{RoundPosition: demos.RoundPosition{Layer: "default"}}}},
		},
		Throws: []demos.RoundThrow{{
			PlayerID: 7, Time: 2.5, GrenadeType: dbgen.GrenadeTypeSmoke,
			From: demos.RoundPosition{X: 1, Y: 2, Layer: "default"}, To: demos.RoundPosition{X: 4, Y: 5, Layer: "lower"},
		}},
	}
	if got, err := f.Round(ctx, alice, id, 3); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Round() = %+v, %v\nwant %+v", got, err, want)
	}
	if got, err := f.Round(ctx, alice, id, 4); err != nil || got.PlantedAt != nil || len(got.Players) != 0 || len(got.Throws) != 0 {
		t.Errorf("Round() without anything in it = %+v, %v", got, err)
	}

	_, listErr := f.Rounds(ctx, bobby, id)
	_, getErr := f.Round(ctx, bobby, id, 3)
	_, unknownErr := f.Round(ctx, alice, id, 5)
	for name, err := range map[string]error{"the list of another user": listErr, "a round of another user": getErr, "an unknown round": unknownErr} {
		if !errors.Is(err, demos.ErrNotFound) {
			t.Errorf("%s = %v, want %v", name, err, demos.ErrNotFound)
		}
	}

	if err := f.Delete(ctx, alice, id); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM demo_rounds`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d rounds are left after the demo was deleted, %v", left, err)
	}
}

func TestADemoFromBeforeTheRounds(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	id := f.upload(t, validDemo)
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, id); got.Rounds == nil || *got.Rounds != 0 {
		t.Errorf("Rounds of a demo without a finished round = %v, want 0", got.Rounds)
	}
	f.exec(t, `UPDATE demo_imports SET rounds = NULL`) // as the migration leaves it
	if got := f.get(t, id); got.Rounds != nil {
		t.Errorf("Rounds = %d, want nil", *got.Rounds)
	}
	if got, err := f.Rounds(ctx, alice, id); err != nil || len(got) != 0 {
		t.Errorf("Rounds() = %v, %v, want none", got, err)
	}
}
