package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
)

// We give the update retry a limit, we don't want to create an infinite loop
// The update might fail a second time, better to wait for the next run
const maxUpdateAttempts = 1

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

// composeArgs returns the docker arguments for a compose subcommand, with the app's custom arguments applied
// Flags like -f and --env-file belong to compose itself, so they must come before the subcommand
func composeArgs(app config.Application, subcommand ...string) []string {
	args := []string{"compose"}
	for flag, value := range app.ComposeBuildArguments { // Allows user to choose custom compose files, .env files, etc.
		args = append(args, flag, value)
	}
	return append(args, subcommand...)
}

// ComposeUpArgs returns the docker arguments that start the app's containers
func ComposeUpArgs(app config.Application) []string {
	return composeArgs(app, "up", "-d")
}

func performApplicationUpdate(app config.Application, counter int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	for _, args := range [][]string{
		composeArgs(app, "pull"), // Pulls the udpate
		ComposeUpArgs(app),       // Rebuilds the container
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

func checkForUpdate(app config.Application, counter int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", composeArgs(app, "ps", "--format", "{{.Service}}\t{{.Image}}\t{{.State}}\t{{.Label `com.docker.compose.image`}}")...)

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
			performApplicationUpdate(app, counter+1)
		}
	}
}

func PerformUpdate() {
	return // disabled updates while I work on the web app
	applications := config.GetApps()

	for _, app := range applications {
		checkForUpdate(app, 0)
	}
}
