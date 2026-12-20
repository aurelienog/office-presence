package main

import (
	"os"
	"testing"
)

func TestGetServerURL(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{
			name: "default URL",
			want: "http://localhost:8080",
		},
		{
			name: "custom URL",
			env:  "https://api.example.com",
			want: "https://api.example.com",
		},
		{
			name: "URL with trailing slash",
			env:  "http://localhost:9090/",
			want: "http://localhost:9090",
		},
		{
			name:    "invalid URL",
			env:     "://invalid",
			wantErr: true,
		},
		{
			name:    "unsupported scheme",
			env:     "ftp://example.com",
			wantErr: true,
		},
		{
			name:    "missing host",
			env:     "http://",
			wantErr: true,
		},
		{
			name:    "URL with path",
			env:     "http://example.com/api",
			wantErr: true,
		},
		{
			name:    "URL with query",
			env:     "http://example.com?key=value",
			wantErr: true,
		},
		{
			name:    "URL with credentials",
			env:     "http://user:password@example.com",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SERVER_URL", tt.env)

			if tt.env == "" {
				if err := os.Unsetenv("SERVER_URL"); err != nil {
					t.Fatalf("unset SERVER_URL: %v", err)
				}
			}

			got, err := getServerURL()

			if (err != nil) != tt.wantErr {
				t.Fatalf("getServerURL() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("getServerURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
