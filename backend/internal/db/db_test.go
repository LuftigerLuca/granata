package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func TestConnect(t *testing.T) {
	url := testutil.StartPostgres(t)

	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("Connect() = %v, want nil", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		t.Errorf("Ping() = %v, want nil", err)
	}
}

func TestConnectErrors(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "invalid url", url: "://not a url"},
		{name: "unreachable database", url: "postgres://127.0.0.1:1/db?sslmode=disable&connect_timeout=1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if pool, err := db.Connect(ctx, tt.url); err == nil {
				pool.Close()
				t.Error("Connect() = nil, want error")
			}
		})
	}
}
