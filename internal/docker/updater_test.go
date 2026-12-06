package docker

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
)

func TestComposeArgs(t *testing.T) {
	tests := []struct {
		name       string
		app        config.Application
		subcommand []string
		want       []string
	}{
		{
			name:       "no custom arguments",
			app:        config.Application{},
			subcommand: []string{"pull"},
			want:       []string{"compose", "pull"},
		},
		{
			name: "custom argument goes before the subcommand",
			app: config.Application{
				ComposeBuildArguments: map[string]string{"-f": "compose.prod.yml"},
			},
			subcommand: []string{"ps", "--format", "json"},
			want: []string{
				"compose",
				"-f", "compose.prod.yml",
				"ps", "--format", "json",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := composeArgs(tt.app, tt.subcommand...); !slices.Equal(got, tt.want) {
				t.Errorf("composeArgs() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Map iteration order is random, so with several arguments only their position and flag/value pairing can be checked
func TestComposeArgsMultipleArguments(t *testing.T) {
	custom := map[string]string{
		"-f":         "compose.prod.yml",
		"--env-file": ".env.prod",
		"-p":         "blog",
	}
	subcommand := []string{"up", "-d"}

	args := composeArgs(config.Application{ComposeBuildArguments: custom}, subcommand...)

	if want := 1 + 2*len(custom) + len(subcommand); len(args) != want {
		t.Fatalf("got %d args, want %d: %q", len(args), want, args)
	}
	if args[0] != "compose" || !slices.Equal(args[len(args)-len(subcommand):], subcommand) {
		t.Errorf("args = %q, want compose first and %q last", args, subcommand)
	}

	got := map[string]string{}
	for i := 1; i < len(args)-len(subcommand); i += 2 {
		got[args[i]] = args[i+1]
	}
	if !maps.Equal(got, custom) {
		t.Errorf("custom arguments = %v, want %v", got, custom)
	}
}

func TestComposeUpArgs(t *testing.T) {
	app := config.Application{
		ComposeBuildArguments: map[string]string{"--env-file": ".env.prod"},
	}
	want := []string{
		"compose",
		"--env-file", ".env.prod",
		"up", "-d",
	}

	if got := ComposeUpArgs(app); !slices.Equal(got, want) {
		t.Errorf("ComposeUpArgs() = %q, want %q", got, want)
	}
}

func TestParseServices(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []Service
	}{
		{
			name: "no services",
			out:  "",
			want: nil,
		},
		{
			name: "one service per line",
			out:  "web\tnginx:1.27\trunning\tsha256:aaa\ndb\tpostgres:17\trunning\tsha256:bbb\n",
			want: []Service{
				{Name: "web", Image: "nginx:1.27", State: "running", Digest: "sha256:aaa"},
				{Name: "db", Image: "postgres:17", State: "running", Digest: "sha256:bbb"},
			},
		},
		{
			name: "blank lines are skipped",
			out:  "\nweb\tnginx:1.27\trunning\tsha256:aaa\n\n\ndb\tpostgres:17\texited\tsha256:bbb\n\n",
			want: []Service{
				{Name: "web", Image: "nginx:1.27", State: "running", Digest: "sha256:aaa"},
				{Name: "db", Image: "postgres:17", State: "exited", Digest: "sha256:bbb"},
			},
		},
		{
			name: "line with missing fields is skipped",
			out:  "web\tnginx:1.27\ndb\tpostgres:17\trunning\tsha256:bbb\n",
			want: []Service{
				{Name: "db", Image: "postgres:17", State: "running", Digest: "sha256:bbb"},
			},
		},
		{
			name: "empty digest on the last line",
			out:  "web\tnginx:1.27\trunning\tsha256:aaa\ndb\tpostgres:17\trunning\t\n",
			want: []Service{
				{Name: "web", Image: "nginx:1.27", State: "running", Digest: "sha256:aaa"},
				{Name: "db", Image: "postgres:17", State: "running", Digest: ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseServices(tt.out); !slices.Equal(got, tt.want) {
				t.Errorf("parseServices() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestConfiguredImages(t *testing.T) {
	// Shaped like the output of docker compose config --format json, trimmed to the fields that matter
	const project = `{
		"name": "blog",
		"services": {
			"web": {"image": "nginx:1.30-alpine", "networks": {"default": null}},
			"app": {"build": {"context": "/srv/blog", "dockerfile": "Dockerfile"}, "networks": {"default": null}},
			"worker": {"image": "registry.example.com/blog/worker:1.2", "build": {"context": "/srv/blog/worker", "dockerfile": "Dockerfile"}}
		}
	}`

	tests := []struct {
		name    string
		out     string
		want    map[string]string
		wantErr bool
	}{
		{
			name: "services built locally without an image are left out",
			out:  project,
			want: map[string]string{
				"web":    "nginx:1.30-alpine",
				"worker": "registry.example.com/blog/worker:1.2",
			},
		},
		{
			name: "no services",
			out:  `{"name": "blog", "services": {}}`,
			want: map[string]string{},
		},
		{
			name:    "not json",
			out:     "services:\n  web:\n    image: nginx:1.30-alpine\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := configuredImages([]byte(tt.out))
			if (err != nil) != tt.wantErr {
				t.Fatalf("configuredImages() error = %v, wantErr %t", err, tt.wantErr)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("configuredImages() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsUpToDate(t *testing.T) {
	// Shaped like the output of docker buildx imagetools inspect --format "{{json .Manifest}}"
	const multiPlatform = `{
		"mediaType": "application/vnd.oci.image.index.v1+json",
		"digest": "sha256:index",
		"manifests": [
			{"digest": "sha256:amd64", "platform": {"os": "linux", "architecture": "amd64"}},
			{"digest": "sha256:arm64", "platform": {"os": "linux", "architecture": "arm64"}}
		]
	}`
	const singlePlatform = `{
		"mediaType": "application/vnd.oci.image.manifest.v1+json",
		"digest": "sha256:single"
	}`

	tests := []struct {
		name     string
		digest   string
		manifest string
		want     bool
	}{
		{
			name:     "matches the top-level digest",
			digest:   "sha256:single",
			manifest: singlePlatform,
			want:     true,
		},
		{
			name:     "matches a platform manifest",
			digest:   "sha256:arm64",
			manifest: multiPlatform,
			want:     true,
		},
		{
			name:     "outdated single platform image",
			digest:   "sha256:old",
			manifest: singlePlatform,
			want:     false,
		},
		{
			name:     "outdated multi-platform image",
			digest:   "sha256:old",
			manifest: multiPlatform,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var remote RemoteManifest
			if err := json.Unmarshal([]byte(tt.manifest), &remote); err != nil {
				t.Fatal(err)
			}

			if got := isUpToDate(tt.digest, remote); got != tt.want {
				t.Errorf("isUpToDate(%q) = %t, want %t", tt.digest, got, tt.want)
			}
		})
	}
}

func TestFailureReason(t *testing.T) {
	// Every command's context is canceled right after it runs, so a canceled context alone isn't a timeout
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	timedOut, cancelTimedOut := context.WithTimeout(context.Background(), 0)
	defer cancelTimedOut()

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want string
	}{
		{
			name: "timed out",
			ctx:  timedOut,
			err:  exitError(t, "echo 'half a pull' >&2; exit 1"),
			want: "timed out after 30s",
		},
		{
			name: "docker's error output",
			ctx:  canceled,
			err:  exitError(t, "echo 'no configuration file provided: not found' >&2; exit 1"),
			want: "no configuration file provided: not found",
		},
		{
			name: "exit status without output",
			ctx:  canceled,
			err:  exitError(t, "exit 3"),
			want: "exit status 3",
		},
		{
			name: "docker not installed",
			ctx:  canceled,
			err:  &exec.Error{Name: "docker", Err: exec.ErrNotFound},
			want: `exec: "docker": executable file not found in $PATH`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := failureReason(tt.ctx, tt.err, 30*time.Second); got != tt.want {
				t.Errorf("failureReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

// exitError runs a failing shell script, to get the same *exec.ExitError a failed docker command returns
func exitError(t *testing.T, script string) error {
	t.Helper()
	_, err := exec.Command("sh", "-c", script).Output()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("sh -c %q: got %v, want an exit error", script, err)
	}
	return err
}
