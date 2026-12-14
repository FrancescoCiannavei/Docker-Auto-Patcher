package config

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/logging"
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
	Applications     []Application `json:"applications"`
}

var configPath = flag.String("config", "config.json", "path to the config file")

func Path() string {
	return *configPath
}

func GetConfig() Config {
	data, err := os.ReadFile(*configPath)
	if err != nil {
		logging.Fatal(fmt.Sprintf("reading config.json: %v", err))
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		logging.Fatal(fmt.Sprintf("parsing config.json: %v", err))
	}

	return cfg
}
