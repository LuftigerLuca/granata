package config_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/config"
)

var bucket = config.S3{Endpoint: "http://s3:7070", Region: "us-east-1", Bucket: "screenshots", AccessKey: "granata", SecretKey: "secret"}

// withBucket adds the values of the bucket to an environment that does not set them.
func withBucket(env map[string]string) func(string) string {
	values := map[string]string{
		"S3_ENDPOINT": bucket.Endpoint, "S3_REGION": bucket.Region, "S3_BUCKET": bucket.Bucket,
		"S3_ACCESS_KEY": bucket.AccessKey, "S3_SECRET_KEY": bucket.SecretKey,
	}
	maps.Copy(values, env)
	return func(key string) string { return values[key] }
}

func TestLoadNamesTheMissingValue(t *testing.T) {
	for _, name := range []string{"DATABASE_URL", "MEDIA_DIR", "S3_ENDPOINT", "S3_REGION", "S3_BUCKET", "S3_ACCESS_KEY", "S3_SECRET_KEY"} {
		env := map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media"}
		env[name] = ""
		if _, err := config.Load(withBucket(env)); err == nil || err.Error() != name+" is required" {
			t.Errorf("Load() without %s = %v", name, err)
		}
	}
}

func TestLoadChecksTheEndpoint(t *testing.T) {
	for _, endpoint := range []string{"s3:7070", "s3", "ftp://s3", "http://", "http://s3:port"} {
		env := map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "S3_ENDPOINT": endpoint}
		if _, err := config.Load(withBucket(env)); err == nil || !strings.Contains(err.Error(), "S3_ENDPOINT") {
			t.Errorf("Load() with the endpoint %q = %v", endpoint, err)
		}
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    config.Config
		wantErr bool
	}{
		{
			name: "applies the defaults",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", S3: bucket, CookieSecure: true},
		},
		{
			name: "uses the configured address",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "ADDR": "127.0.0.1:9000"},
			want: config.Config{Addr: "127.0.0.1:9000", DatabaseURL: "postgres://db", MediaDir: "/media", S3: bucket, CookieSecure: true},
		},
		{
			name: "allows insecure cookies for local development",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "COOKIE_SECURE": "false"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", S3: bucket, CookieSecure: false},
		},
		{
			name: "accepts an explicit secure cookie",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "COOKIE_SECURE": "true"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", S3: bucket, CookieSecure: true},
		},
		{
			name: "reads the number of trusted proxies",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "TRUSTED_PROXIES": "2"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", S3: bucket, CookieSecure: true, TrustedProxies: 2},
		},
		{
			name:    "rejects a negative number of trusted proxies",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "TRUSTED_PROXIES": "-1"},
			wantErr: true,
		},
		{
			name:    "rejects trusted proxies that are no number",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "TRUSTED_PROXIES": "one"},
			wantErr: true,
		},
		{
			name:    "requires the database url",
			env:     map[string]string{"ADDR": ":9000", "MEDIA_DIR": "/media"},
			wantErr: true,
		},
		{
			name:    "requires the media directory",
			env:     map[string]string{"DATABASE_URL": "postgres://db"},
			wantErr: true,
		},
		{
			name:    "rejects an invalid cookie setting",
			env:     map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "COOKIE_SECURE": "maybe"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.Load(withBucket(tt.env))
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
