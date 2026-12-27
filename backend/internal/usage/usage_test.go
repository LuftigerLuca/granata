package usage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
	"github.com/LuftigerLuca/granata/backend/internal/usage"
)

type dir struct {
	size int64
	err  error
}

func (d dir) Size() (int64, error) { return d.size, d.err }

type bucket struct{ dir }

func (b bucket) Size(context.Context) (int64, error) { return b.dir.Size() }

func TestMeasure(t *testing.T) {
	ctx := context.Background()
	pool, err := db.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	got, err := usage.NewService(pool, bucket{dir{size: 12}}, dir{size: 34}).Measure(ctx)
	if err != nil || got.Screenshots == nil || *got.Screenshots != 12 || got.Demos != 34 || got.Database < 1_000_000 {
		t.Errorf("Measure() = %+v, %v", got, err)
	}

	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := usage.NewService(db, bucket{}, dir{}).Measure(ctx)
		return err
	})
	broken := dir{err: errors.New("disk failure")}
	if _, err := usage.NewService(pool, bucket{}, broken).Measure(ctx); !errors.Is(err, broken.err) {
		t.Errorf("Measure() with a broken disk = %v", err)
	}
	got, err = usage.NewService(pool, bucket{broken}, dir{size: 34}).Measure(ctx)
	if err != nil || got.Screenshots != nil || got.Demos != 34 {
		t.Errorf("Measure() without the bucket = %+v, %v, want the rest", got, err)
	}
}
