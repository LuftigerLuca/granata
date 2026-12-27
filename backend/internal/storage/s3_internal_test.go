package storage

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LuftigerLuca/granata/backend/internal/config"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func TestTheBucketStoresReadsAndRemovesFiles(t *testing.T) {
	ctx := context.Background()
	bucket := NewBucket(testutil.StartS3(t))

	if err := bucket.Write(ctx, "a.webp", []byte("content")); err != nil {
		t.Fatalf("Write() = %v, want the bucket to be created", err)
	}
	if err := bucket.Write(ctx, "b.webp", []byte("more")); err != nil {
		t.Fatal(err)
	}
	if got, err := bucket.Read(ctx, "a.webp"); err != nil || string(got) != "content" {
		t.Errorf("Read() = %q, %v", got, err)
	}
	if size, err := bucket.Size(ctx); err != nil || size != 11 {
		t.Errorf("Size() = %d, %v, want 11", size, err)
	}
	if exists, err := bucket.Exists(ctx, "a.webp"); err != nil || !exists {
		t.Errorf("Exists() = %v, %v", exists, err)
	}

	if err := bucket.Remove(ctx, "a.webp", "b.webp", "missing.webp"); err != nil {
		t.Errorf("Remove() = %v", err)
	}
	if _, err := bucket.Read(ctx, "a.webp"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read() after removing = %v, want fs.ErrNotExist", err)
	}
	if exists, err := bucket.Exists(ctx, "b.webp"); err != nil || exists {
		t.Errorf("Exists() after removing = %v, %v", exists, err)
	}
}

func TestABucketThatDoesNotExistYetIsEmpty(t *testing.T) {
	ctx := context.Background()
	bucket := NewBucket(testutil.StartS3(t))

	if _, err := bucket.Read(ctx, "a"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read() = %v, want fs.ErrNotExist", err)
	}
	if exists, err := bucket.Exists(ctx, "a"); err != nil || exists {
		t.Errorf("Exists() = %v, %v", exists, err)
	}
	if size, err := bucket.Size(ctx); err != nil || size != 0 {
		t.Errorf("Size() = %d, %v", size, err)
	}
	if err := bucket.Remove(ctx, "a"); err != nil {
		t.Errorf("Remove() = %v", err)
	}
}

func TestParallelUploadsCreateTheBucketOnce(t *testing.T) {
	bucket := NewBucket(testutil.StartS3(t))
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if err := bucket.Write(context.Background(), strconv.Itoa(i), []byte("x")); err != nil {
				t.Errorf("Write() = %v", err)
			}
		})
	}
	wg.Wait()
	if size, err := bucket.Size(context.Background()); err != nil || size != 8 {
		t.Errorf("Size() = %d, %v, want 8", size, err)
	}
}

func TestManyFilesAreRemovedInSeveralRequests(t *testing.T) {
	ctx := context.Background()
	bucket := NewBucket(testutil.StartS3(t))
	names := make([]string, maxRemovals+1)
	for i := range names {
		names[i] = strconv.Itoa(i)
	}
	for _, name := range []string{names[0], names[maxRemovals]} {
		if err := bucket.Write(ctx, name, []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := bucket.Remove(ctx, names...); err != nil {
		t.Fatal(err)
	}
	if size, err := bucket.Size(ctx); err != nil || size != 0 {
		t.Errorf("Size() = %d, %v, want 0", size, err)
	}
}

// operations are all operations of a bucket.
var operations = map[string]func(ctx context.Context, b *Bucket) error{
	"Write":  func(ctx context.Context, b *Bucket) error { return b.Write(ctx, "a", []byte("x")) },
	"Read":   func(ctx context.Context, b *Bucket) error { _, err := b.Read(ctx, "a"); return err },
	"Exists": func(ctx context.Context, b *Bucket) error { _, err := b.Exists(ctx, "a"); return err },
	"Remove": func(ctx context.Context, b *Bucket) error { return b.Remove(ctx, "a") },
	"Size":   func(ctx context.Context, b *Bucket) error { _, err := b.Size(ctx); return err },
}

func TestAServiceThatHangsOnlyBlocksForALimitedTime(t *testing.T) {
	stop := make(chan struct{})
	service := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-stop }))
	defer service.Close()
	defer close(stop)
	bucket := NewBucket(config.S3{Endpoint: service.URL, Region: "r", Bucket: "b", AccessKey: "a", SecretKey: "s"})
	if bucket.timeout != s3Timeout {
		t.Errorf("timeout = %v, want %v", bucket.timeout, s3Timeout)
	}
	bucket.timeout = 50 * time.Millisecond

	for name, run := range operations {
		start := time.Now()
		if err := run(context.Background(), bucket); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s() = %v, want context.DeadlineExceeded", name, err)
		}
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("%s() took %v", name, took)
		}
	}
}

func TestRefusedAccessIsAnError(t *testing.T) {
	cfg := testutil.StartS3(t)
	cfg.SecretKey = "wrong"
	for name, run := range operations {
		if err := run(context.Background(), NewBucket(cfg)); err == nil {
			t.Errorf("%s() with a wrong key = nil, want an error", name)
		}
	}
}

// answers is an S3 service that gives the same answer to every request with a method.
func answers(t *testing.T, byMethod map[string]string) *Bucket {
	t.Helper()
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := byMethod[r.Method]
		if r.Method == http.MethodPut && strings.Trim(r.URL.Path, "/") == "b" {
			body = byMethod["create"]
		}
		if strings.HasPrefix(body, "<Error>") {
			w.WriteHeader(http.StatusForbidden)
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(service.Close)
	return NewBucket(config.S3{Endpoint: service.URL, Region: "r", Bucket: "b", AccessKey: "a", SecretKey: "s"})
}

func TestABucketThatCannotBeCreatedIsAnError(t *testing.T) {
	bucket := answers(t, map[string]string{
		http.MethodPut: "<Error><Code>NoSuchBucket</Code></Error>",
		"create":       "<Error><Code>AccessDenied</Code></Error>",
	})
	if err := bucket.Write(context.Background(), "a", nil); !hasCode(err, "AccessDenied") {
		t.Errorf("Write() = %v, want AccessDenied", err)
	}
}

func TestFilesThatCouldNotBeRemovedAreNamed(t *testing.T) {
	bucket := answers(t, map[string]string{
		http.MethodPost: "<DeleteResult><Error><Key>a.webp</Key><Code>AccessDenied</Code><Message>locked</Message></Error></DeleteResult>",
	})
	if err := bucket.Remove(context.Background(), "a.webp"); err == nil || err.Error() != "a.webp: locked" {
		t.Errorf("Remove() = %v, want the name and the reason", err)
	}
}
