package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

type Config struct {
	ScheduleMinutes string        `json:"schedule-minutes"`
	Applications    []Application `json:"applications"`
}

type Application struct {
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Images []Image `json:"images"`
}

type Image struct {
	Image   string `json:"image"`
	Command string `json:"command"`
}

func main() {
	data, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatal(err)
	}

	applications := cfg.Applications

	for _, app := range applications {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cmd := exec.CommandContext(ctx, "docker", "compose", "ps", "--format", "{{.Service}}\t{{.Image}}\t{{.State}}")
		cmd.Dir = app.Path

		out, err := cmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				log.Fatalf("docker compose ps failed: %s", exitErr.Stderr)
			}
			// TODO: test this without docker
			log.Fatal(err) // smt like docker binary not found
		}

		fmt.Print(string(out))
	}

}
