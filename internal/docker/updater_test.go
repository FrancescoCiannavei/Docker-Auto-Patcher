package docker

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
			out:  "web\tnginx:1.27\trunning\t1d6b88913acd\tsha256:aaa\ndb\tpostgres:17\trunning\t0b6b1b53859e\tsha256:bbb\n",
			want: []Service{
				{Name: "web", Image: "nginx:1.27", State: "running", ContainerID: "1d6b88913acd", Digest: "sha256:aaa"},
				{Name: "db", Image: "postgres:17", State: "running", ContainerID: "0b6b1b53859e", Digest: "sha256:bbb"},
			},
		},
		{
			name: "blank lines are skipped",
			out:  "\nweb\tnginx:1.27\trunning\t1d6b88913acd\tsha256:aaa\n\n\ndb\tpostgres:17\texited\t0b6b1b53859e\tsha256:bbb\n\n",
			want: []Service{
				{Name: "web", Image: "nginx:1.27", State: "running", ContainerID: "1d6b88913acd", Digest: "sha256:aaa"},
				{Name: "db", Image: "postgres:17", State: "exited", ContainerID: "0b6b1b53859e", Digest: "sha256:bbb"},
			},
		},
		{
			name: "line with missing fields is skipped",
			out:  "web\tnginx:1.27\trunning\tsha256:aaa\ndb\tpostgres:17\trunning\t0b6b1b53859e\tsha256:bbb\n",
			want: []Service{
				{Name: "db", Image: "postgres:17", State: "running", ContainerID: "0b6b1b53859e", Digest: "sha256:bbb"},
			},
		},
		{
			name: "empty digest on the last line",
			out:  "web\tnginx:1.27\trunning\t1d6b88913acd\tsha256:aaa\ndb\tpostgres:17\trunning\t0b6b1b53859e\t\n",
			want: []Service{
				{Name: "web", Image: "nginx:1.27", State: "running", ContainerID: "1d6b88913acd", Digest: "sha256:aaa"},
				{Name: "db", Image: "postgres:17", State: "running", ContainerID: "0b6b1b53859e", Digest: ""},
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

func TestParseRepoDigests(t *testing.T) {
	tests := []struct {
		name    string
		out     string
		want    []string
		wantErr bool
	}{
		{
			name: "one repository",
			out:  `["nginx@sha256:aaa"]`,
			want: []string{"sha256:aaa"},
		},
		{
			// The classic store keeps the old digest when a pull brings the same image under a new one
			name: "pulled again after the tag's other platforms changed",
			out:  `["nginx@sha256:old","nginx@sha256:new"]`,
			want: []string{"sha256:old", "sha256:new"},
		},
		{
			name: "built locally, never pulled or pushed",
			out:  `[]`,
			want: []string{},
		},
		{
			name:    "not json",
			out:     "nginx@sha256:aaa",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRepoDigests([]byte(tt.out))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseRepoDigests() error = %v, wantErr %t", err, tt.wantErr)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("parseRepoDigests() = %q, want %q", got, tt.want)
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

// fakeDocker stands in for the docker binary: it records each call in $FAKE_DOCKER_DIR/calls and answers from the files next to it
// pull swaps in ps-after-pull, so the check after an update sees what the containers run then
const fakeDocker = `#!/bin/sh
echo "$*" >> "$FAKE_DOCKER_DIR/calls"
case "$1 $2" in
"compose ps") cat "$FAKE_DOCKER_DIR/ps" ;;
"compose config") cat "$FAKE_DOCKER_DIR/config.json" ;;
"compose pull") cp "$FAKE_DOCKER_DIR/ps-after-pull" "$FAKE_DOCKER_DIR/ps" ;;
"buildx imagetools") cat "$FAKE_DOCKER_DIR/manifest-$4" ;;
"inspect --type") cat "$FAKE_DOCKER_DIR/container-$6" ;;
"image inspect") cat "$FAKE_DOCKER_DIR/repo-digests-$5" ;;
esac
`

func TestCheckForUpdate(t *testing.T) {
	// The tags point to a multi-platform index, the containers run one of its platform images
	// On the containerd store a container's image ID is the index digest, and the label is the platform image's digest
	// On the classic store both are the image's config digest, only the repo digests know the index digest
	answers := map[string]string{
		"config.json":                          `{"services": {"web": {"image": "nginx:1.30"}, "app": {"image": "php:8.5"}}}`,
		"manifest-nginx:1.30":                  `{"digest": "sha256:nginx-index-new", "manifests": [{"digest": "sha256:nginx-new"}]}`,
		"manifest-php:8.5":                     `{"digest": "sha256:php-index-new", "manifests": [{"digest": "sha256:php-new"}]}`,
		"container-web-1":                      "sha256:nginx-index-old",
		"container-web-2":                      "sha256:nginx-index-old",
		"container-app-1":                      "sha256:php-index-old",
		"container-classic-1":                  "sha256:nginx-config-old",
		"container-classic-2":                  "sha256:nginx-config-new",
		"repo-digests-sha256:nginx-index-old":  `["nginx@sha256:nginx-index-old"]`,
		"repo-digests-sha256:php-index-old":    `["php@sha256:php-index-old"]`,
		"repo-digests-sha256:nginx-config-old": `["nginx@sha256:nginx-index-old"]`,
		"repo-digests-sha256:nginx-config-new": `["nginx@sha256:nginx-index-new"]`,
	}

	// web runs 2 replicas, so ps lists it twice
	const outdated = "web\tnginx:1.30\trunning\tweb-1\tsha256:nginx-old\nweb\tnginx:1.30\trunning\tweb-2\tsha256:nginx-old\napp\tphp:8.5\trunning\tapp-1\tsha256:php-old\n"
	const updated = "web\tnginx:1.30\trunning\tweb-3\tsha256:nginx-new\nweb\tnginx:1.30\trunning\tweb-4\tsha256:nginx-new\napp\tphp:8.5\trunning\tapp-2\tsha256:php-new\n"
	// web-1 was pulled with the old index, but its platform image is still the one in the new index
	const otherPlatformsChanged = "web\tnginx:1.30\trunning\tweb-1\tsha256:nginx-new\n"
	const classicOutdated = "web\tnginx:1.30\trunning\tclassic-1\tsha256:nginx-config-old\n"
	const classicUpdated = "web\tnginx:1.30\trunning\tclassic-2\tsha256:nginx-config-new\n"

	tests := []struct {
		name        string
		ps          string
		psAfterPull string
		otherApps   int            // Apps checked after this one in the same PerformUpdate, running the same compose project
		want        map[string]int // How many times each docker command ran
	}{
		{
			name:        "up to date",
			ps:          updated,
			psAfterPull: updated,
			want: map[string]int{
				"compose ps":                1,
				"compose config":            1,
				"buildx imagetools inspect": 2,
			},
		},
		{
			name:        "apps sharing images ask the registry once",
			ps:          updated,
			psAfterPull: updated,
			otherApps:   1,
			want: map[string]int{
				"compose ps":                2,
				"compose config":            2,
				"buildx imagetools inspect": 2,
			},
		},
		{
			name:        "outdated services update the app once",
			ps:          outdated,
			psAfterPull: updated,
			want: map[string]int{
				"compose ps":                2,
				"compose config":            2,
				"buildx imagetools inspect": 2,
				"inspect --type container":  3,
				"image inspect":             3,
				"compose pull":              1,
				"compose up":                1,
			},
		},
		{
			name:        "still outdated after the update",
			ps:          outdated,
			psAfterPull: outdated,
			want: map[string]int{
				"compose ps":                2,
				"compose config":            2,
				"buildx imagetools inspect": 2,
				"inspect --type container":  6,
				"image inspect":             6,
				"compose pull":              1,
				"compose up":                1,
			},
		},
		{
			name:        "other platforms of the tag changed",
			ps:          otherPlatformsChanged,
			psAfterPull: otherPlatformsChanged,
			want: map[string]int{
				"compose ps":                1,
				"compose config":            1,
				"buildx imagetools inspect": 1,
			},
		},
		{
			name:        "classic image store, up to date",
			ps:          classicUpdated,
			psAfterPull: classicUpdated,
			want: map[string]int{
				"compose ps":                1,
				"compose config":            1,
				"buildx imagetools inspect": 1,
				"inspect --type container":  1,
				"image inspect":             1,
			},
		},
		{
			name:        "classic image store, outdated",
			ps:          classicOutdated,
			psAfterPull: classicUpdated,
			want: map[string]int{
				"compose ps":                2,
				"compose config":            2,
				"buildx imagetools inspect": 1,
				"inspect --type container":  2,
				"image inspect":             2,
				"compose pull":              1,
				"compose up":                1,
			},
		},
	}

	// WriteLog writes to ./logs, and reads logs-dir from ./config.json on its first call
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.json", []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := maps.Clone(answers)
			files["ps"] = tt.ps
			files["ps-after-pull"] = tt.psAfterPull
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(fakeDocker), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("FAKE_DOCKER_DIR", dir)

			remotes := map[string]RemoteManifest{} // Shared by the apps, like PerformUpdate does
			for range 1 + tt.otherApps {
				checkForUpdate(config.Application{Name: "Shop", Path: t.TempDir()}, 0, remotes)
			}

			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]int{}
			for _, call := range strings.Split(strings.TrimSpace(string(calls)), "\n") {
				for _, command := range []string{"compose ps", "compose config", "buildx imagetools inspect", "inspect --type container", "image inspect", "compose pull", "compose up"} {
					if strings.HasPrefix(call, command) {
						got[command]++
					}
				}
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("docker calls = %v, want %v\n%s", got, tt.want, calls)
			}
		})
	}
}
