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

// We give the update retry a limit, we don't want to create an infinite loop
// The update might fail a second time, better to wait for the next run
const maxUpdateAttempts = 1

type Config struct {
	ScheduleMinutes string        `json:"schedule-minutes"`
	Applications    []Application `json:"applications"`
}

type Application struct {
	Name                string  `json:"name"`
	Path                string  `json:"path"`
	ComposeBuildCommand string  `json:"compose-build-command"`
	Images              []Image `json:"images"`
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

// A struct instead of a string type so a bare string literal can't be passed as a Level
type Level struct {
	name string
}

func (l Level) String() string { return l.name }

var (
	LevelTrace  = Level{"TRACE"}  // Development only, never commit calls at this level
	LevelDebug  = Level{"DEBUG"}  // Anything that happens, trim down before production
	LevelInfo   = Level{"INFO"}   // User-driven actions and scheduled operations
	LevelNotice = Level{"NOTICE"} // Notable events that aren't errors, the usual production level
	LevelWarn   = Level{"WARN"}   // Events that could turn into an error (slow calls, near capacity)
	LevelError  = Level{"ERROR"}  // Error conditions, e.g. failed API calls
	LevelFatal  = Level{"FATAL"}  // The program can't continue and should exit
)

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

func performUpdate(app Application, counter int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	dockerComposeCommand := []string{"compose", "up", "-d"}
	if app.ComposeBuildCommand != "" { // Allows user to choose custom docker compose build commands (custom .env, custom compose files, etc.)
		dockerComposeCommand = strings.Fields(app.ComposeBuildCommand)
	}

	for _, args := range [][]string{
		{"compose", "pull"},  // Pulls the udpate
		dockerComposeCommand, // Rebuilds the container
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
	fmt.Println("performed update")

	checkForUpdate(app, counter) // Need to loop back to the caller function, the update might fail
}

func checkForUpdate(app Application, counter int) {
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
			if counter >= maxUpdateAttempts {
				log.Printf("%s (%s) still outdated after %d update(s), giving up until the next run", fields[0], fields[1], counter)
				continue
			}
			performUpdate(app, counter+1)
		}
	}
}

// func main() {
// 	applications := getApps()

// 	for _, app := range applications {
// 		checkForUpdate(app, 0)
// 	}
// }

// 10 commandments of logging: https://www.masterzen.fr/2013/01/13/the-10-commandments-of-logging/
func writeLog(message string, level Level) {
	name := "./logs/" + time.Now().Format(time.DateOnly) + ".log"

	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if level == (Level{}) { // Level{} still compiles, don't write an empty level
		level = LevelInfo
	}

	fmt.Fprintln(f, "["+time.Now().Format(time.TimeOnly)+"]", "["+level.String()+"]", message)
}

func main() {
	writeLog("test123", LevelInfo)
}
