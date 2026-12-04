package docker

import (
	"maps"
	"slices"
	"testing"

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
