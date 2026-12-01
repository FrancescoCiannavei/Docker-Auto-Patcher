package web

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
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
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, static, "static/index.html")
	})
	// The embedded paths already start with static/, so /static/x maps to static/x without stripping the prefix
	mux.Handle("/static/", http.FileServerFS(static))
}

type errorResponse struct {
	Error string `json:"error"`
}

func serveApi(mux *http.ServeMux) {
	// Loaded once at startup, GetApps exits the process on a bad config and that can't happen mid-request
	apps := config.GetApps()

	api := http.NewServeMux()
	api.HandleFunc("GET /apps", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, apps)
	})
	api.HandleFunc("GET /apps/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		for _, app := range apps {
			if app.Name == name {
				writeJSON(w, http.StatusOK, app)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "app not found"})
	})

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}
