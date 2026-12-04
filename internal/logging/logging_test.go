package logging

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// useTempLogsDir runs the test from an empty temp directory with a logs/ folder, since the package reads and writes ./logs/ relative to the working directory
func useTempLogsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	logs := filepath.Join(dir, "logs")
	if err := os.Mkdir(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	return logs
}

func TestReadLog(t *testing.T) {
	logs := useTempLogsDir(t)

	content := "[10:00:00] [INFO] hello\n"
	if err := os.WriteFile(filepath.Join(logs, "2026-12-03.log"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		date time.Time
		want string
	}{
		{"existing log", time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), content},
		{"missing log", time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReadLog(tt.date); got != tt.want {
				t.Errorf("ReadLog(%s) = %q, want %q", tt.date.Format(time.DateOnly), got, tt.want)
			}
		})
	}
}
