package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/LuftigerLuca/granata/backend/internal/config"
)

const (
	// s3Timeout limits every operation, including its retries.
	s3Timeout = 10 * time.Second
	// maxRemovals is the number of objects that S3 deletes with one request.
	maxRemovals = 1000
)

// Bucket is a bucket of an S3 service. It creates the bucket when the first file is written,
// so the service does not have to be reachable before that.
type Bucket struct {
	client  *s3.Client
	name    *string
	timeout time.Duration
}

// NewBucket returns the configured bucket without connecting to it.
func NewBucket(cfg config.S3) *Bucket {
	client := s3.New(s3.Options{
		BaseEndpoint: &cfg.Endpoint,
		Region:       cfg.Region,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		// The bucket is in the path and not in the host name, which would need a DNS entry.
		UsePathStyle: true,
	})
	return &Bucket{client: client, name: &cfg.Bucket, timeout: s3Timeout}
}

// Write stores a file, all of it or nothing.
func (b *Bucket) Write(ctx context.Context, name string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	err := b.put(ctx, name, data)
	if !hasCode(err, "NoSuchBucket") {
		return err
	}
	// Another upload may have created it in the meantime. The services name that differently.
	_, err = b.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: b.name})
	if err != nil && !hasCode(err, "BucketAlreadyOwnedByYou", "BucketAlreadyExists") {
		return fmt.Errorf("create the bucket: %w", err)
	}
	return b.put(ctx, name, data)
}

func (b *Bucket) put(ctx context.Context, name string, data []byte) error {
	_, err := b.client.PutObject(ctx, &s3.PutObjectInput{Bucket: b.name, Key: &name, Body: bytes.NewReader(data)})
	return err
}

// Read returns the content of a file, or fs.ErrNotExist.
func (b *Bucket) Read(ctx context.Context, name string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	object, err := b.client.GetObject(ctx, &s3.GetObjectInput{Bucket: b.name, Key: &name})
	if hasCode(err, "NoSuchKey", "NoSuchBucket") {
		return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = object.Body.Close() }()
	return io.ReadAll(object.Body)
}

// Exists tells whether there is a file with the name.
func (b *Bucket) Exists(ctx context.Context, name string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	_, err := b.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: b.name, Key: &name})
	if hasCode(err, "NotFound") {
		return false, nil
	}
	return err == nil, err
}

// Remove deletes files. Files that do not exist are fine.
func (b *Bucket) Remove(ctx context.Context, names ...string) error {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	var errs []error
	for some := range slices.Chunk(names, maxRemovals) {
		objects := make([]types.ObjectIdentifier, len(some))
		for i := range some {
			objects[i].Key = &some[i]
		}
		done, err := b.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: b.name, Delete: &types.Delete{Objects: objects, Quiet: new(true)},
		})
		if hasCode(err, "NoSuchBucket") {
			return nil
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, e := range done.Errors {
			errs = append(errs, fmt.Errorf("%s: %s", aws.ToString(e.Key), aws.ToString(e.Message)))
		}
	}
	return errors.Join(errs...)
}

// Size returns the number of bytes of all files.
func (b *Bucket) Size(ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	var size int64
	pages := s3.NewListObjectsV2Paginator(b.client, &s3.ListObjectsV2Input{Bucket: b.name})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if hasCode(err, "NoSuchBucket") {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		for _, object := range page.Contents {
			size += aws.ToInt64(object.Size)
		}
	}
	return size, nil
}

// hasCode tells whether the S3 service answered with one of the error codes.
func hasCode(err error, codes ...string) bool {
	var answer smithy.APIError
	return errors.As(err, &answer) && slices.Contains(codes, answer.ErrorCode())
}
