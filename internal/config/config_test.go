package config

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

// A renamed or mistyped json tag doesn't error, it just leaves the field empty, so pin the keys users write in config.json
func TestConfigKeys(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  []string
	}{
		{
			name:  "config",
			value: Config{},
			want: []string{
				"applications",
				"logs-dir",
				"schedule-minutes",
				"web-listen-address",
			},
		},
		{
			name:  "application",
			value: Application{},
			want: []string{
				"compose-build-arguments",
				"name",
				"path",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}

			if got := slices.Sorted(maps.Keys(fields)); !slices.Equal(got, tt.want) {
				t.Errorf("keys = %v, want %v", got, tt.want)
			}
		})
	}
}
