package docker

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasHubLogin(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		want    bool
		wantErr bool
	}{
		{
			name:   "credentials in the file",
			config: `{"auths": {"https://index.docker.io/v1/": {"auth": "dXNlcjpwYXNz"}}}`,
			want:   true,
		},
		{
			name:   "credentials in a credential store",
			config: `{"auths": {"https://index.docker.io/v1/": {}}, "credsStore": "desktop"}`,
			want:   true,
		},
		{
			name:   "only another registry",
			config: `{"auths": {"ghcr.io": {"auth": "dXNlcjpwYXNz"}}}`,
			want:   false,
		},
		{
			name:   "no logins",
			config: `{"auths": {}}`,
			want:   false,
		},
		{
			name:   "no auths",
			config: `{}`,
			want:   false,
		},
		{
			name:    "invalid JSON",
			config:  `{"auths":`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := hasHubLogin([]byte(tt.config))
			if (err != nil) != tt.wantErr {
				t.Fatalf("hasHubLogin() error = %v, wantErr %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("hasHubLogin() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestHubLoggedIn(t *testing.T) {
	tests := []struct {
		name    string
		config  string // Empty means there's no config.json
		want    bool
		wantErr bool
	}{
		{
			name:   "never logged in",
			config: "",
			want:   false,
		},
		{
			name:   "logged in",
			config: `{"auths": {"https://index.docker.io/v1/": {}}}`,
			want:   true,
		},
		{
			name:    "invalid config",
			config:  `not json`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.config != "" {
				if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(tt.config), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("DOCKER_CONFIG", dir)

			got, err := HubLoggedIn()
			if (err != nil) != tt.wantErr {
				t.Fatalf("HubLoggedIn() error = %v, wantErr %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("HubLoggedIn() = %t, want %t", got, tt.want)
			}
		})
	}
}
