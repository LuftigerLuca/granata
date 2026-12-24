// Package testutil contains helpers shared by tests.
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const postgresImage = "postgres:17-alpine"

// One Postgres container is started per test binary and shared by all tests in
// it. The testcontainers reaper removes it when the process exits.
var (
	serverOnce sync.Once
	serverURL  string
	serverErr  error
)

func startServer() {
	ctx := context.Background()

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		serverErr = err
		return
	}

	ctr, err := postgres.Run(ctx, postgresImage,
		postgres.WithDatabase("granata"),
		postgres.WithUsername("granata"),
		postgres.WithPassword(hex.EncodeToString(raw)),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		serverErr = err
		return
	}
	serverURL, serverErr = ctr.ConnectionString(ctx, "sslmode=disable")
}

// StartPostgres returns the connection URL of a fresh, empty database on a
// throwaway Postgres server. Every call returns a different database, so tests
// do not influence each other.
func StartPostgres(t *testing.T) string {
	t.Helper()
	serverOnce.Do(startServer)
	if serverErr != nil {
		t.Fatalf("start postgres: %v", serverErr)
	}

	ctx := context.Background()
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		t.Fatalf("generate database name: %v", err)
	}
	name := "test_" + hex.EncodeToString(raw)

	admin, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}

	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse connection url: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}
