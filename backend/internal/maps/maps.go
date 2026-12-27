// Package maps reads the map pool and the layers of each map, and takes maps in or out of it.
package maps

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// ErrNotFound means there is no active map with the slug.
var ErrNotFound = errors.New("map not found")

// Radar is the radar image of a layer and the parameters that convert game
// coordinates to image pixels: x_px = (x - OriginX) / Scale and
// y_px = (OriginY - y) / Scale.
type Radar struct {
	ImagePath     string
	Width, Height int
	OriginX       float64
	OriginY       float64
	Scale         float64
}

// Layer is one level of a map. The altitude range and the radar are not known
// for every layer yet.
type Layer struct {
	ID          uuid.UUID
	Slug        string
	Name        string
	Position    int
	AltitudeMin *float64
	AltitudeMax *float64
	Radar       *Radar
}

// Map is a map of the pool with its layers in display order.
type Map struct {
	ID     uuid.UUID
	Slug   string
	Name   string
	Layers []Layer
}

// PoolEntry is a map as the admins see it, whether it is active or not.
type PoolEntry struct {
	ID     uuid.UUID
	Slug   string
	Name   string
	Active bool
}

// Service reads maps from the database.
type Service struct {
	q *dbgen.Queries
}

// NewService returns a Service on top of db.
func NewService(db dbgen.DBTX) *Service {
	return &Service{q: dbgen.New(db)}
}

// List returns the active maps in display order, each with its layers.
func (s *Service) List(ctx context.Context) ([]Map, error) {
	rows, err := s.q.ListActiveMaps(ctx)
	if err != nil {
		return nil, fmt.Errorf("list maps: %w", err)
	}
	layers, err := s.q.ListLayersOfActiveMaps(ctx)
	if err != nil {
		return nil, fmt.Errorf("list layers: %w", err)
	}

	byMap := make(map[uuid.UUID][]Layer, len(rows))
	for _, l := range layers {
		byMap[l.MapID] = append(byMap[l.MapID], toLayer(l))
	}
	maps := make([]Map, 0, len(rows))
	for _, m := range rows {
		maps = append(maps, Map{ID: m.ID, Slug: m.Slug, Name: m.Name, Layers: orEmpty(byMap[m.ID])})
	}
	return maps, nil
}

// Get returns the active map with the slug, or ErrNotFound.
func (s *Service) Get(ctx context.Context, slug string) (Map, error) {
	m, err := s.q.GetActiveMapBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return Map{}, ErrNotFound
	}
	if err != nil {
		return Map{}, fmt.Errorf("find map: %w", err)
	}
	rows, err := s.q.ListLayersByMap(ctx, m.ID)
	if err != nil {
		return Map{}, fmt.Errorf("list layers: %w", err)
	}
	layers := make([]Layer, 0, len(rows))
	for _, l := range rows {
		layers = append(layers, toLayer(l))
	}
	return Map{ID: m.ID, Slug: m.Slug, Name: m.Name, Layers: layers}, nil
}

// Pool returns all maps in display order, also the inactive ones.
func (s *Service) Pool(ctx context.Context) ([]PoolEntry, error) {
	rows, err := s.q.ListAllMaps(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all maps: %w", err)
	}
	pool := make([]PoolEntry, len(rows))
	for i, row := range rows {
		pool[i] = PoolEntry(row)
	}
	return pool, nil
}

// SetActive shows or hides a map with everything on it. Nothing is deleted.
func (s *Service) SetActive(ctx context.Context, id uuid.UUID, active bool) error {
	changed, err := s.q.SetMapActive(ctx, dbgen.SetMapActiveParams{ID: id, Active: active})
	if err != nil {
		return fmt.Errorf("set map active: %w", err)
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

func orEmpty(layers []Layer) []Layer {
	if layers == nil {
		return []Layer{}
	}
	return layers
}

func toLayer(l dbgen.MapLayer) Layer {
	layer := Layer{
		ID:          l.ID,
		Slug:        l.Slug,
		Name:        l.Name,
		Position:    int(l.Position),
		AltitudeMin: optionalFloat(l.AltitudeMin),
		AltitudeMax: optionalFloat(l.AltitudeMax),
	}
	// The database guarantees that the radar columns are set together.
	if l.RadarImagePath.Valid {
		layer.Radar = &Radar{
			ImagePath: l.RadarImagePath.String,
			Width:     int(l.RadarWidth.Int32),
			Height:    int(l.RadarHeight.Int32),
			OriginX:   l.RadarOriginX.Float64,
			OriginY:   l.RadarOriginY.Float64,
			Scale:     l.RadarScale.Float64,
		}
	}
	return layer
}

func optionalFloat(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	return &v.Float64
}
