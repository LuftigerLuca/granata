package testutil

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInjected is returned by the operation that FaultDB fails on purpose.
var ErrInjected = errors.New("injected failure")

// FaultDB wraps a pool and fails its FailAt-th database operation (statements,
// Begin and Commit). Calls counts the operations so far; when it ends below
// FailAt, the run never reached the fault.
type FaultDB struct {
	Pool   *pgxpool.Pool
	FailAt int
	Calls  int
}

func (f *FaultDB) fail() bool {
	f.Calls++
	return f.Calls == f.FailAt
}

func (f *FaultDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if f.fail() {
		return pgconn.CommandTag{}, ErrInjected
	}
	return f.Pool.Exec(ctx, sql, args...)
}

func (f *FaultDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if f.fail() {
		return nil, ErrInjected
	}
	return f.Pool.Query(ctx, sql, args...)
}

func (f *FaultDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if f.fail() {
		return errRow{}
	}
	return f.Pool.QueryRow(ctx, sql, args...)
}

func (f *FaultDB) Begin(ctx context.Context) (pgx.Tx, error) {
	if f.fail() {
		return nil, ErrInjected
	}
	tx, err := f.Pool.Begin(ctx)
	return &faultTx{Tx: tx, db: f}, err
}

type errRow struct{}

func (errRow) Scan(...any) error { return ErrInjected }

type faultTx struct {
	pgx.Tx
	db *FaultDB
}

func (t *faultTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if t.db.fail() {
		return pgconn.CommandTag{}, ErrInjected
	}
	return t.Tx.Exec(ctx, sql, args...)
}

func (t *faultTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if t.db.fail() {
		return nil, ErrInjected
	}
	return t.Tx.Query(ctx, sql, args...)
}

func (t *faultTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if t.db.fail() {
		return errRow{}
	}
	return t.Tx.QueryRow(ctx, sql, args...)
}

func (t *faultTx) Commit(ctx context.Context) error {
	if t.db.fail() {
		return ErrInjected
	}
	return t.Tx.Commit(ctx)
}

// SweepDBFaults runs op with a fault injected at every database operation in
// turn and requires that each injected fault surfaces as an error. It ends with
// the first run in which no fault was triggered, which must succeed. That covers
// every error branch of a function without mocking the database.
func SweepDBFaults(t *testing.T, pool *pgxpool.Pool, op func(db *FaultDB) error) {
	t.Helper()
	for n := 1; n < 100; n++ {
		db := &FaultDB{Pool: pool, FailAt: n}
		err := op(db)
		if db.Calls < n {
			if err != nil {
				t.Fatalf("without an injected fault the operation failed: %v", err)
			}
			return
		}
		if err == nil {
			t.Fatalf("a failure of database operation %d was swallowed", n)
		}
	}
	t.Fatal("the operation never completed")
}
