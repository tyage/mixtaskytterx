package storage

import (
	"strings"
	"testing"
)

func TestRegisterRejectsShortCredentials(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		wantErr  string
	}{
		{
			name:     "short username",
			username: strings.Repeat("a", MinUsernameLength-1),
			password: strings.Repeat("p", MinPasswordLength),
			wantErr:  "username must be at least",
		},
		{
			name:     "short password",
			username: strings.Repeat("a", MinUsernameLength),
			password: strings.Repeat("p", MinPasswordLength-1),
			wantErr:  "password must be at least",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := NewUserStorage()
			_, err := storage.Register(tt.username, tt.password)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Register() error = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestRegisterAcceptsMinimumCredentialLengths(t *testing.T) {
	storage := NewUserStorage()
	username := strings.Repeat("a", MinUsernameLength)
	password := strings.Repeat("p", MinPasswordLength)

	user, err := storage.Register(username, password)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Username != username {
		t.Fatalf("Register() username = %q, want %q", user.Username, username)
	}
}

func TestRegisterSystemUserAllowsReservedShortUsername(t *testing.T) {
	storage := NewUserStorage()
	password := strings.Repeat("p", MinPasswordLength)

	user, err := storage.RegisterSystemUser("mask", password)
	if err != nil {
		t.Fatalf("RegisterSystemUser() error = %v", err)
	}
	if user.Username != "mask" {
		t.Fatalf("RegisterSystemUser() username = %q, want %q", user.Username, "mask")
	}
}
