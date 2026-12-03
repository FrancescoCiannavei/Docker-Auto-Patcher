package web

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/logging"
)

// Embedded so the binary serves the files from wherever it runs, not only from the repo root
//
//go:embed static
var static embed.FS

const apiPrefix = "/api/v1"

func StartWebServer(addr string) error {
	mux := http.NewServeMux()
	serveStatic(mux)
	serveApi(mux)
	return http.ListenAndServe(addr, mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encoding JSON response: %v", err)
	}
}

func serveStatic(mux *http.ServeMux) {
	// {$} matches only the root, otherwise "/" catches every unknown path (like /logs/{date}) and serves the index instead of a 404
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, static, "static/index.html")
	})
	mux.HandleFunc("GET /logs", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, static, "static/logs.html")
	})
	// The embedded paths already start with static/, so /static/x maps to static/x without stripping the prefix
	mux.Handle("/static/", http.FileServerFS(static))
}

type errorResponse struct {
	Error string `json:"error"`
}

type scheduleResponse struct {
	ScheduleMinutes string `json:"schedule-minutes"`
}

// An empty param returns the zero time, which ListLogs treats as no bound
func parseDateParam(r *http.Request, name string) (time.Time, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.DateOnly, value)
}

func serveApi(mux *http.ServeMux) {
	// Loaded once at startup, GetConfig exits the process on a bad config and that can't happen mid-request
	cfg := config.GetConfig()

	api := http.NewServeMux()
	api.HandleFunc("GET /schedule", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scheduleResponse{ScheduleMinutes: cfg.ScheduleMinutes})
	})
	api.HandleFunc("GET /apps", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, cfg.Applications)
	})
	api.HandleFunc("GET /apps/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		for _, app := range cfg.Applications {
			if app.Name == name {
				writeJSON(w, http.StatusOK, app)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "app not found"})
	})
	api.HandleFunc("GET /logs", func(w http.ResponseWriter, r *http.Request) {
		from, err := parseDateParam(r, "from")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid from date, expected YYYY-MM-DD"})
			return
		}
		to, err := parseDateParam(r, "to")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid to date, expected YYYY-MM-DD"})
			return
		}

		logs := logging.ListLogs(from, to)
		// Formatted here because time.Time encodes as a full RFC 3339 timestamp, and make so no logs encodes as [] instead of null
		dates := make([]string, 0, len(logs))
		for _, date := range logs {
			dates = append(dates, date.Format(time.DateOnly))
		}
		writeJSON(w, http.StatusOK, dates)
	})

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}
