package config_test

import (
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/config"
)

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
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", CookieSecure: true},
		},
		{
			name: "uses the configured address",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "ADDR": "127.0.0.1:9000"},
			want: config.Config{Addr: "127.0.0.1:9000", DatabaseURL: "postgres://db", MediaDir: "/media", CookieSecure: true},
		},
		{
			name: "allows insecure cookies for local development",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "COOKIE_SECURE": "false"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", CookieSecure: false},
		},
		{
			name: "accepts an explicit secure cookie",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "COOKIE_SECURE": "true"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", CookieSecure: true},
		},
		{
			name: "reads the number of trusted proxies",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "MEDIA_DIR": "/media", "TRUSTED_PROXIES": "2"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db", MediaDir: "/media", CookieSecure: true, TrustedProxies: 2},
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
			got, err := config.Load(func(key string) string { return tt.env[key] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
