package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

// fakeMaps answers with fixed maps and records the slug it was asked for.
type fakeMaps struct {
	list    []maps.Map
	listErr error
	get     maps.Map
	getErr  error
	slug    string
	id      uuid.UUID
	active  bool
}

func (f *fakeMaps) List(context.Context) ([]maps.Map, error) { return f.list, f.listErr }

func (f *fakeMaps) Get(_ context.Context, slug string) (maps.Map, error) {
	f.slug = slug
	return f.get, f.getErr
}

var (
	altitudeMin = -500.0
	altitudeMax = 10.0

	testMap = maps.Map{
		ID:   uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		Slug: "nuke",
		Name: "Nuke",
		Layers: []maps.Layer{
			{
				ID: uuid.MustParse("33333333-3333-3333-3333-333333333333"), Slug: "upper", Name: "Upper", Position: 1,
			},
			{
				ID: uuid.MustParse("44444444-4444-4444-4444-444444444444"), Slug: "lower", Name: "Lower", Position: 2,
				AltitudeMin: &altitudeMin, AltitudeMax: &altitudeMax,
				Radar: &maps.Radar{ImagePath: "/radar/nuke_lower.webp", Width: 1024, Height: 512, OriginX: -3453, OriginY: 2887, Scale: 7},
			},
		},
	}
)

// decodeMap checks the JSON of a map answer against testMap.
func decodeMap(t *testing.T, raw []byte) {
	t.Helper()
	var got struct {
		ID, Slug, Name string
		Layers         []struct {
			Slug        string
			Position    int
			AltitudeMin *float64
			AltitudeMax *float64
			Radar       *struct {
				ImagePath     string
				Width, Height int
				OriginX       float64
				OriginY       float64
				Scale         float64
			}
		}
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("body %s is not a map: %v", raw, err)
	}
	if got.ID != testMap.ID.String() || got.Slug != "nuke" || got.Name != "Nuke" || len(got.Layers) != 2 {
		t.Fatalf("map = %s", raw)
	}
	upper, lower := got.Layers[0], got.Layers[1]
	if upper.Slug != "upper" || upper.Position != 1 || upper.AltitudeMin != nil || upper.AltitudeMax != nil || upper.Radar != nil {
		t.Errorf("upper layer = %+v, want no altitude and no radar", upper)
	}
	if lower.Slug != "lower" || lower.Position != 2 || *lower.AltitudeMin != -500 || *lower.AltitudeMax != 10 {
		t.Errorf("lower layer = %+v", lower)
	}
	if r := lower.Radar; r == nil || r.ImagePath != "/radar/nuke_lower.webp" || r.Width != 1024 || r.Height != 512 || r.OriginX != -3453 || r.OriginY != 2887 || r.Scale != 7 {
		t.Errorf("radar = %+v", lower.Radar)
	}
}

func TestListMaps(t *testing.T) {
	t.Run("returns the maps with their layers", func(t *testing.T) {
		h := server.New(fakePinger{}, &fakeAuth{}, &fakeMaps{list: []maps.Map{testMap}}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
		rec := send(h, http.MethodGet, "/maps", "", true)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body)
		}
		var list []json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 {
			t.Fatalf("body = %s, want one map", rec.Body)
		}
		decodeMap(t, list[0])
	})

	t.Run("an empty pool is an empty list", func(t *testing.T) {
		h := server.New(fakePinger{}, &fakeAuth{}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
		rec := send(h, http.MethodGet, "/maps", "", true)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("answer = %d %q, want 200 []", rec.Code, rec.Body)
		}
	})

	failures := []struct {
		name    string
		session bool
		auth    *fakeAuth
		maps    *fakeMaps
		want    int
	}{
		{"no cookie", false, &fakeAuth{}, &fakeMaps{}, http.StatusUnauthorized},
		{"unknown session", true, &fakeAuth{authenticateErr: auth.ErrUnauthenticated}, &fakeMaps{}, http.StatusUnauthorized},
		{"session check fails", true, &fakeAuth{authenticateErr: errors.New("boom")}, &fakeMaps{}, http.StatusInternalServerError},
		{"reading the maps fails", true, &fakeAuth{}, &fakeMaps{listErr: errors.New("boom")}, http.StatusInternalServerError},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(server.New(fakePinger{}, tt.auth, tt.maps, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodGet, "/maps", "", tt.session)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestGetMap(t *testing.T) {
	t.Run("returns the map of the slug", func(t *testing.T) {
		f := &fakeMaps{get: testMap}
		rec := send(server.New(fakePinger{}, &fakeAuth{}, f, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodGet, "/maps/nuke", "", true)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body)
		}
		if f.slug != "nuke" {
			t.Errorf("asked for %q, want nuke", f.slug)
		}
		decodeMap(t, rec.Body.Bytes())
	})

	t.Run("unknown map", func(t *testing.T) {
		f := &fakeMaps{getErr: maps.ErrNotFound}
		rec := send(server.New(fakePinger{}, &fakeAuth{}, f, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodGet, "/maps/atlantis", "", true)

		if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("answer = %d %s, want 404 not_found", rec.Code, rec.Body)
		}
	})

	failures := []struct {
		name    string
		session bool
		auth    *fakeAuth
		maps    *fakeMaps
		want    int
	}{
		{"no cookie", false, &fakeAuth{}, &fakeMaps{}, http.StatusUnauthorized},
		{"unknown session", true, &fakeAuth{authenticateErr: auth.ErrUnauthenticated}, &fakeMaps{}, http.StatusUnauthorized},
		{"session check fails", true, &fakeAuth{authenticateErr: errors.New("boom")}, &fakeMaps{}, http.StatusInternalServerError},
		{"reading the map fails", true, &fakeAuth{}, &fakeMaps{getErr: errors.New("boom")}, http.StatusInternalServerError},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(server.New(fakePinger{}, tt.auth, tt.maps, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodGet, "/maps/nuke", "", tt.session)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
