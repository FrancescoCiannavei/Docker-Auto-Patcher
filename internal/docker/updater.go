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
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/logging"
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
				logging.WriteLog(fmt.Sprintf("docker %s failed: %s", strings.Join(args, " "), exitErr.Stderr), logging.LevelError)
				return
			}
			logging.WriteLog(fmt.Sprint(err), logging.LevelError)
			return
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
			logging.WriteLog(fmt.Sprintf("docker compose ps failed: %s", exitErr.Stderr), logging.LevelError)
			return
		}
		// TODO: test this without docker
		logging.WriteLog(fmt.Sprint(err), logging.LevelError)
		return // smt like docker binary not found
	}

	for _, service := range parseServices(string(out)) {
		remoteCmd := exec.CommandContext(ctx, "docker", "buildx", "imagetools", "inspect", service.Image, "--format", "{{json .Manifest}}")
		remoteOut, err := remoteCmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				logging.WriteLog(fmt.Sprintf("docker buildx imagetools inspect %s failed: %s", service.Image, exitErr.Stderr), logging.LevelError)
				return
			}
			logging.WriteLog(fmt.Sprint(err), logging.LevelError)
			return
		}
		var remote RemoteManifest
		if err := json.Unmarshal(remoteOut, &remote); err != nil {
			logging.WriteLog(fmt.Sprintf("parsing manifest of %s: %v", service.Image, err), logging.LevelError)
			return
		}

		upToDate := isUpToDate(service.Digest, remote)
		fmt.Printf("%s (%s) up to date: %t\n", service.Name, service.Image, upToDate)
		if !upToDate {
			if counter >= maxUpdateAttempts {
				log.Printf("%s (%s) still outdated after %d update(s), giving up until the next run", service.Name, service.Image, counter)
				continue
			}
			performApplicationUpdate(app, counter+1)
		}
	}
}

// parseServices reads the output of checkForUpdate's docker compose ps, one tab-separated service per line
// Lines without all 4 fields are logged and skipped instead of crashing the run
func parseServices(out string) []Service {
	var services []Service
	for _, line := range strings.Split(out, "\n") {
		// Trimming the whole output would also strip the trailing tab of an empty last field
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 4 {
			log.Printf("skipping unexpected docker compose ps line: %q", line)
			continue
		}
		services = append(services, Service{Name: fields[0], Image: fields[1], State: fields[2], Digest: fields[3]})
	}
	return services
}

// A multi-platform image has a digest per platform, so the local digest can match one of the manifests instead of the top-level one
func isUpToDate(digest string, remote RemoteManifest) bool {
	if digest == remote.Digest {
		return true
	}
	for _, m := range remote.Manifests {
		if m.Digest == digest {
			return true
		}
	}
	return false
}

func PerformUpdate() {
	applications := config.GetConfig().Applications

	for _, app := range applications {
		checkForUpdate(app, 0)
	}
}
