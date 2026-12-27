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

func TestMeasure(t *testing.T) {
	ctx := context.Background()
	pool, err := db.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	got, err := usage.NewService(pool, dir{size: 12}, dir{size: 34}).Measure(ctx)
	if err != nil || got.Screenshots != 12 || got.Demos != 34 || got.Database < 1_000_000 {
		t.Errorf("Measure() = %+v, %v", got, err)
	}

	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := usage.NewService(db, dir{}, dir{}).Measure(ctx)
		return err
	})
	broken := dir{err: errors.New("disk failure")}
	for _, svc := range []*usage.Service{usage.NewService(pool, broken, dir{}), usage.NewService(pool, dir{}, broken)} {
		if _, err := svc.Measure(ctx); !errors.Is(err, broken.err) {
			t.Errorf("Measure() with a broken disk = %v", err)
		}
	}
}
