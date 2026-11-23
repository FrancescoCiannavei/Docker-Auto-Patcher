package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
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

type Service struct {
	Name   string
	Image  string
	State  string
	Digest string
}

type ImageInfo struct {
	RepoTags    []string `json:"RepoTags"`
	RepoDigests []string `json:"RepoDigests"`
}

type RemoteManifest struct {
	Digest    string `json:"digest"`
	Manifests []struct {
		Digest string `json:"digest"`
	} `json:"manifests"`
}

func getApps() []Application {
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

func performUpdate(app Application) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	for _, args := range [][]string{
		{"compose", "pull"},     // Pulls the udpate
		{"compose", "up", "-d"}, // Rebuilds the container // TODO: allow custom commands here
	} {
		cmd := exec.CommandContext(ctx, "docker", args...)
		cmd.Dir = app.Path

		out, err := cmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				log.Fatalf("docker %s failed: %s", strings.Join(args, " "), exitErr.Stderr)
			}
			log.Fatal(err)
		}
		fmt.Println(string(out))
	}
	checkForUpdate(app) // Need to loop back to the caller function, the update might fail // TODO: add a limit or something to prevent infinite loops :D
	fmt.Println("performed update")
}

func checkForUpdate(app Application) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "compose", "ps", "--format", "{{.Service}}\t{{.Image}}\t{{.State}}\t{{.Label `com.docker.compose.image`}}")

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

	var services []Service
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		services = append(services, Service{Name: fields[0], Image: fields[1], State: fields[2], Digest: fields[3]})

		remoteCmd := exec.CommandContext(ctx, "docker", "buildx", "imagetools", "inspect", fields[1], "--format", "{{json .Manifest}}")
		remoteOut, err := remoteCmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				log.Fatalf("docker buildx imagetools inspect %s failed: %s", fields[1], exitErr.Stderr)
			}
			log.Fatal(err)
		}
		var remote RemoteManifest
		if err := json.Unmarshal(remoteOut, &remote); err != nil {
			log.Fatalf("parsing manifest of %s: %v", fields[1], err)
		}

		upToDate := fields[3] == remote.Digest
		for _, m := range remote.Manifests {
			if m.Digest == fields[3] {
				upToDate = true
				break
			}
		}
		fmt.Printf("%s (%s) up to date: %t\n", fields[0], fields[1], upToDate)
		if !upToDate {
			performUpdate(app)
		}
	}
}

func main() {
	applications := getApps()

	for _, app := range applications {
		checkForUpdate(app)
	}
}
