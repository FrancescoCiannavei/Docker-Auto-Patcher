package config

import (
	"encoding/json"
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
	Images                []Image           `json:"images"`
}

type Config struct {
	ScheduleMinutes string        `json:"schedule-minutes"`
	Applications    []Application `json:"applications"`
}

func GetApps() []Application {
	data, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatal(err)
	}

	return cfg.Applications
}
