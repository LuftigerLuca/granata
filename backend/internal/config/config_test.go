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
			name: "defaults the address",
			env:  map[string]string{"DATABASE_URL": "postgres://db"},
			want: config.Config{Addr: ":8080", DatabaseURL: "postgres://db"},
		},
		{
			name: "uses the configured address",
			env:  map[string]string{"DATABASE_URL": "postgres://db", "ADDR": "127.0.0.1:9000"},
			want: config.Config{Addr: "127.0.0.1:9000", DatabaseURL: "postgres://db"},
		},
		{
			name:    "requires the database url",
			env:     map[string]string{"ADDR": ":9000"},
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
