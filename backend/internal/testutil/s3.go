package testutil

import (
	"context"
	"crypto/rand"
	"strings"
	"sync"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/LuftigerLuca/granata/backend/internal/config"
)

// The same image and command as in compose.yaml and deploy/docker-compose.yml.
const (
	s3Image   = "versity/versitygw:v1.12.0"
	s3Command = "mkdir -p /data/objects /data/meta && exec versitygw --health /healthz posix --fsync --sidecar /data/meta /data/objects"
)

// One S3 server is started per test binary, like the Postgres container.
var (
	s3Once     sync.Once
	s3Endpoint string
	s3Secret   = rand.Text()
	s3Err      error
)

func startS3() {
	ctx := context.Background()
	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        s3Image,
			Entrypoint:   []string{"sh", "-c", s3Command},
			Env:          map[string]string{"ROOT_ACCESS_KEY": "granata", "ROOT_SECRET_KEY": s3Secret},
			ExposedPorts: []string{"7070/tcp"},
			WaitingFor:   wait.ForHTTP("/healthz").WithPort("7070/tcp"),
		},
		Started: true,
	})
	if err != nil {
		s3Err = err
		return
	}
	s3Endpoint, s3Err = ctr.PortEndpoint(ctx, "7070/tcp", "http")
}

// StartS3 returns the configuration of a bucket that does not exist yet, on a throwaway
// VersityGW server. Every call returns a different bucket.
func StartS3(t *testing.T) config.S3 {
	t.Helper()
	s3Once.Do(startS3)
	if s3Err != nil {
		t.Fatalf("start versitygw: %v", s3Err)
	}
	return config.S3{
		Endpoint: s3Endpoint, Region: "us-east-1", Bucket: "test-" + strings.ToLower(rand.Text()),
		AccessKey: "granata", SecretKey: s3Secret,
	}
}
