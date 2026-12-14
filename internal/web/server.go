package web

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/docker"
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
	// {$} matches only the root, otherwise "/" catches every unknown path and serves the index instead of a 404
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, static, "static/html/index.html")
	})
	mux.HandleFunc("GET /logs", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, static, "static/html/logs.html")
	})
	mux.HandleFunc("GET /logs/{date}", func(w http.ResponseWriter, r *http.Request) {
		// Every date gets the same page and log.js reads the date from the URL, so a malformed one 404s here like any other unknown path
		if _, err := time.Parse(time.DateOnly, r.PathValue("date")); err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, static, "static/html/log.html")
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

type pathsResponse struct {
	ConfigFile string `json:"config-file"`
	LogsDir    string `json:"logs-dir"`
}

type logResponse struct {
	Date    string `json:"date"`
	Content string `json:"content"`
}

type hubLoginResponse struct {
	LoggedIn bool `json:"logged-in"`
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
	api.HandleFunc("GET /paths", func(w http.ResponseWriter, r *http.Request) {
		// Absolute, a relative path doesn't say which folder the app was started from
		configFile, err := filepath.Abs(config.Path())
		if err != nil {
			log.Printf("resolving the config file path: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "can't resolve the paths"})
			return
		}
		logsDir, err := filepath.Abs(logging.Dir())
		if err != nil {
			log.Printf("resolving the logs folder path: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "can't resolve the paths"})
			return
		}
		writeJSON(w, http.StatusOK, pathsResponse{ConfigFile: configFile, LogsDir: logsDir})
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
	api.HandleFunc("GET /docker-hub-login", func(w http.ResponseWriter, r *http.Request) {
		// Read on every request, unlike config.json, so a docker login while the app runs shows up without a restart
		loggedIn, err := docker.HubLoggedIn()
		if err != nil {
			log.Printf("checking the Docker Hub login: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "can't read the docker config"})
			return
		}
		writeJSON(w, http.StatusOK, hubLoginResponse{LoggedIn: loggedIn})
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
	api.HandleFunc("GET /logs/{date}", func(w http.ResponseWriter, r *http.Request) {
		// Parsing into a time.Time also keeps the path safe, a parsed date can't format back into something like ../
		date, err := time.Parse(time.DateOnly, r.PathValue("date"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid date, expected YYYY-MM-DD"})
			return
		}

		content := logging.ReadLog(date)
		// ReadLog returns "" when it can't read the file, and WriteLog always writes a line into the files it creates, so "" means no log for that day
		if content == "" {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "log not found"})
			return
		}
		writeJSON(w, http.StatusOK, logResponse{Date: date.Format(time.DateOnly), Content: content})
	})

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}
