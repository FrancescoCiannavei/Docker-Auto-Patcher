package logging

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	// The temp folders have no config.json, marking logs-dir as loaded keeps Dir on ./logs/ instead of exiting
	loadLogsDir.Do(func() {})
	os.Exit(m.Run())
}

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

func readTodayLog(t *testing.T, logs string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(logs, time.Now().Format(time.DateOnly)+".log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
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
		{"time of day is ignored", time.Date(2026, 12, 3, 15, 30, 0, 0, time.UTC), content},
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

func TestWriteLog(t *testing.T) {
	tests := []struct {
		name  string
		level Level
		want  string
	}{
		{"given level", LevelError, "[ERROR] hello"},
		{"empty level defaults to info", Level{}, "[INFO] hello"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := useTempLogsDir(t)

			WriteLog("hello", tt.level)

			pattern := `^\[\d{2}:\d{2}:\d{2}\] ` + regexp.QuoteMeta(tt.want) + `\n$`
			if got := readTodayLog(t, logs); !regexp.MustCompile(pattern).MatchString(got) {
				t.Errorf("log = %q, want a single line matching %q", got, pattern)
			}
		})
	}
}

func TestWriteLogAppends(t *testing.T) {
	logs := useTempLogsDir(t)

	WriteLog("first", LevelInfo)
	WriteLog("second", LevelWarn)

	lines := strings.Split(strings.TrimSuffix(readTodayLog(t, logs), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(lines), lines)
	}
	if !strings.HasSuffix(lines[0], "[INFO] first") || !strings.HasSuffix(lines[1], "[WARN] second") {
		t.Errorf("lines = %q, want [INFO] first then [WARN] second", lines)
	}
}

func TestWriteLogMissingDir(t *testing.T) {
	// No logs/ folder here, unlike useTempLogsDir, so WriteLog has to create it
	dir := t.TempDir()
	t.Chdir(dir)

	WriteLog("hello", LevelInfo)

	if got := readTodayLog(t, filepath.Join(dir, "logs")); !strings.HasSuffix(got, "[INFO] hello\n") {
		t.Errorf("log = %q, want it to end with %q", got, "[INFO] hello\n")
	}
}

func TestWriteLogDirError(t *testing.T) {
	// A file named logs makes the folder impossible to create
	t.Chdir(t.TempDir())
	if err := os.WriteFile("logs", nil, 0o644); err != nil {
		t.Fatal(err)
	}

	var stderr strings.Builder
	prev := log.Writer()
	log.SetOutput(&stderr)
	t.Cleanup(func() { log.SetOutput(prev) })

	WriteLog("hello", LevelInfo)

	if got := stderr.String(); !strings.Contains(got, "creating logs dir") || !strings.Contains(got, "[INFO] hello") {
		t.Errorf("stderr = %q, want the mkdir error and the lost message", got)
	}
}

func TestListLogs(t *testing.T) {
	logs := useTempLogsDir(t)

	for _, name := range []string{"2026-12-01.log", "2026-12-02.log", "2026-12-03.log", "notes.txt", "foo.log"} {
		if err := os.WriteFile(filepath.Join(logs, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Named like a log file so only the IsDir check keeps it out
	if err := os.Mkdir(filepath.Join(logs, "2026-12-04.log"), 0o755); err != nil {
		t.Fatal(err)
	}

	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }

	tests := []struct {
		name     string
		from, to time.Time
		want     []time.Time
	}{
		{"no bounds", time.Time{}, time.Time{}, []time.Time{day(1), day(2), day(3)}},
		{"from only", day(2), time.Time{}, []time.Time{day(2), day(3)}},
		{"to only", time.Time{}, day(2), []time.Time{day(1), day(2)}},
		{"same day bounds", day(2), day(2), []time.Time{day(2)}},
		{"no match", day(10), time.Time{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ListLogs(tt.from, tt.to); !slices.EqualFunc(got, tt.want, time.Time.Equal) {
				t.Errorf("ListLogs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDirFromConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	// No trailing slash, like a logs-dir of /var/log/docker-auto-patcher
	logs := filepath.Join(dir, "custom")
	data, err := json.Marshal(map[string]string{"logs-dir": logs})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("config.json", data, 0o644); err != nil {
		t.Fatal(err)
	}
	// TestMain marked logs-dir as loaded, start over so Dir reads the config.json above
	previous := logsDir
	loadLogsDir = sync.Once{}
	t.Cleanup(func() {
		logsDir = previous
		loadLogsDir.Do(func() {})
	})

	WriteLog("hello", LevelInfo)

	if got := readTodayLog(t, logs); !strings.HasSuffix(got, "[INFO] hello\n") {
		t.Errorf("log = %q, want it to end with %q", got, "[INFO] hello\n")
	}
	if got := ListLogs(time.Time{}, time.Time{}); len(got) != 1 {
		t.Errorf("ListLogs() = %v, want today's log only", got)
	}
	if got := ReadLog(time.Now()); !strings.HasSuffix(got, "[INFO] hello\n") {
		t.Errorf("ReadLog() = %q, want it to end with %q", got, "[INFO] hello\n")
	}
}

func TestListLogsMissingDir(t *testing.T) {
	t.Chdir(t.TempDir())

	if got := ListLogs(time.Time{}, time.Time{}); got != nil {
		t.Errorf("ListLogs() = %v, want nil", got)
	}
}
