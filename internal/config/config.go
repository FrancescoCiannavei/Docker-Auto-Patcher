package config

import (
	"encoding/json"
	"flag"
	"log"
	"os"
)

type Image struct {
	Image   string `json:"image"`
	Command string `json:"command"`
}

type Application struct {
	Name                  string            `json:"name"`
	Path                  string            `json:"path"`
	ComposeBuildArguments map[string]string `json:"compose-build-arguments"`
}

type Config struct {
	ScheduleMinutes  string        `json:"schedule-minutes"`
	WebListenAddress string        `json:"web-listen-address"`
	LogsDir          string        `json:"logs-dir"`
	Applications     []Application `json:"applications"`
}

var configPath = flag.String("config", "config.json", "path to the config file")

func Path() string {
	return *configPath
}

// Errors go to stderr, the terminal or the journal under systemd, not to logging: the logs folder comes from this file
func GetConfig() Config {
	data, err := os.ReadFile(*configPath)
	if err != nil {
		log.Fatalf("reading config.json: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("parsing config.json: %v", err)
	}

	return cfg
}
