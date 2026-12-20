package main

import (
	"os"
	"path/filepath"
	"testing"
)

type testUser struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
}

func TestReadJSONFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid JSON",
			content: `{
				"username": "john.doe",
				"email": "john.doe@example.com",
				"displayName": "John Doe"
			}`,
		},
		{
			name: "unknown field",
			content: `{
				"username": "john.doe",
				"email": "john.doe@example.com",
				"displayName": "John Doe",
				"unknown": true
			}`,
			wantErr: true,
		},
		{
			name:    "malformed JSON",
			content: `{"username":`,
			wantErr: true,
		},
		{
			name: "multiple JSON values",
			content: `{"username":"john.doe"}
				{"username":"jane.doe"}`,
			wantErr: true,
		},
		{
			name:    "trailing invalid data",
			content: `{"username":"john.doe"} garbage`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "user.json")

			if err := os.WriteFile(path, []byte(tt.content), 0600); err != nil {
				t.Fatalf("write test file: %v", err)
			}

			var user testUser
			err := readJSONFile(path, &user)

			if (err != nil) != tt.wantErr {
				t.Fatalf("readJSONFile() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && user.Username != "john.doe" {
				t.Errorf("unexpected username: %s", user.Username)
			}
		})
	}
}

func TestReadJSONFileNotFound(t *testing.T) {
	var user testUser

	err := readJSONFile(filepath.Join(t.TempDir(), "missing.json"), &user)
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
