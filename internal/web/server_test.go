package web

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPaths(t *testing.T) {
	// serveApi reads config.json from the working directory, and the paths resolve against it
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("config.json", []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	serveApi(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, apiPrefix+"/paths", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusOK, rec.Body)
	}

	// A map instead of pathsResponse, so the keys script.js reads are checked too
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"config-file": filepath.Join(dir, "config.json"),
		"logs-dir":    filepath.Join(dir, "logs"),
	}
	if !maps.Equal(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
}
