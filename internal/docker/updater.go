package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/logging"
)

// We give the update retry a limit, we don't want to create an infinite loop
// The update might fail a second time, better to wait for the next run
const maxUpdateAttempts = 1

// Every docker command gets its own timeout sized for what it does, a shared one ran out during a pull and failed the commands after it
const (
	psTimeout           = 30 * time.Second // Local call to the daemon, the extra room is for a busy daemon
	configTimeout       = 30 * time.Second // Only reads the compose files, same room as ps
	inspectTimeout      = 30 * time.Second // Network call to the registry, including the auth token request
	localInspectTimeout = 30 * time.Second // docker inspect and docker image inspect only ask the daemon, same room as ps
	pullTimeout         = 10 * time.Minute // Large images on a slow link take minutes, and killing a pull halfway wastes it
	upTimeout           = 5 * time.Minute  // Containers with a slow shutdown or health checks need time to stop and start
)

type Service struct {
	Name        string
	Image       string
	State       string
	ContainerID string
	Digest      string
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

// failureReason explains why a docker command failed, for the log
// A killed command only reports "signal: killed", so a timeout has to be read from the context
func failureReason(ctx context.Context, err error, timeout time.Duration) string {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Sprintf("timed out after %s", timeout)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if stderr := strings.TrimSpace(string(exitErr.Stderr)); stderr != "" {
			return stderr
		}
	}
	return err.Error() // e.g. the docker binary isn't installed
}

// outdated lists the services that triggered the update as "name (image)", only used to log them
func performApplicationUpdate(app config.Application, outdated []string, counter int, remotes map[string]RemoteManifest) {
	for _, step := range []struct {
		args    []string
		timeout time.Duration
	}{
		{composeArgs(app, "pull"), pullTimeout}, // Pulls the udpate
		{ComposeUpArgs(app), upTimeout},         // Rebuilds the container
	} {
		// cancel right after the command, a defer in the loop would keep every timer alive until the function returns
		ctx, cancel := context.WithTimeout(context.Background(), step.timeout)
		cmd := exec.CommandContext(ctx, "docker", step.args...)
		cmd.Dir = app.Path

		out, err := cmd.Output()
		cancel()
		if err != nil {
			logging.WriteLog(fmt.Sprintf("%s: docker %s failed: %s", app.Name, strings.Join(step.args, " "), failureReason(ctx, err, step.timeout)), logging.LevelError)
			return
		}
		fmt.Println(string(out))
	}
	logging.WriteLog(fmt.Sprintf("%s updated, outdated services: %s", app.Name, strings.Join(outdated, ", ")), logging.LevelNotice)

	checkForUpdate(app, counter, remotes) // Need to loop back to the caller function, the update might fail
}

// remotes holds the manifests the registry already returned during this PerformUpdate, keyed by image
func checkForUpdate(app config.Application, counter int, remotes map[string]RemoteManifest) {
	ctx, cancel := context.WithTimeout(context.Background(), psTimeout)
	cmd := exec.CommandContext(ctx, "docker", composeArgs(app, "ps", "--format", "{{.Service}}\t{{.Image}}\t{{.State}}\t{{.ID}}\t{{.Label `com.docker.compose.image`}}")...)

	cmd.Dir = app.Path

	out, err := cmd.Output()
	cancel()
	if err != nil {
		logging.WriteLog(fmt.Sprintf("%s: docker compose ps failed: %s", app.Name, failureReason(ctx, err, psTimeout)), logging.LevelError)
		return
	}

	// The image each service should run, ps only tells what the containers run right now
	ctx, cancel = context.WithTimeout(context.Background(), configTimeout)
	configCmd := exec.CommandContext(ctx, "docker", composeArgs(app, "config", "--format", "json")...)
	configCmd.Dir = app.Path

	configOut, err := configCmd.Output()
	cancel()
	if err != nil {
		logging.WriteLog(fmt.Sprintf("%s: docker compose config failed: %s", app.Name, failureReason(ctx, err, configTimeout)), logging.LevelError)
		return
	}
	images, err := configuredImages(configOut)
	if err != nil {
		logging.WriteLog(fmt.Sprintf("%s: parsing docker compose config: %v", app.Name, err), logging.LevelError)
		return
	}

	// One update covers the whole app, so the outdated services are collected first and updated together after the loop
	// Updating inside the loop left it going over the ps output from before the update, and each stale line updated the app again
	var outdated []string
	for _, service := range parseServices(string(out)) {
		image, ok := images[service.Name]
		if !ok {
			fmt.Printf("%s (%s) skipped: the compose file has no registry image for it\n", service.Name, service.Image)
			continue
		}

		remote, ok := remotes[image]
		if !ok {
			// A fresh timeout per image, the registry calls of an app with many images would run a shared one out
			ctx, cancel := context.WithTimeout(context.Background(), inspectTimeout)
			remoteCmd := exec.CommandContext(ctx, "docker", "buildx", "imagetools", "inspect", image, "--format", "{{json .Manifest}}")
			remoteOut, err := remoteCmd.Output()
			cancel()
			if err != nil {
				logging.WriteLog(fmt.Sprintf("%s: docker buildx imagetools inspect %s failed: %s", app.Name, image, failureReason(ctx, err, inspectTimeout)), logging.LevelError)
				return
			}
			if err := json.Unmarshal(remoteOut, &remote); err != nil {
				logging.WriteLog(fmt.Sprintf("%s: parsing manifest of %s: %v", app.Name, image, err), logging.LevelError)
				return
			}
			remotes[image] = remote
		}

		// On the containerd image store the label is the digest of the container's platform image, so changes to the tag's other platforms don't count as an update
		// On the classic store it's the image's config digest, which never matches the registry, so it falls back to the repo digests: the digest of the whole tag when it was pulled
		upToDate := isUpToDate(service.Digest, remote)
		if !upToDate {
			digests, err := repoDigests(service.ContainerID)
			if err != nil {
				logging.WriteLog(fmt.Sprintf("%s: %v", app.Name, err), logging.LevelError)
				return
			}
			upToDate = slices.Contains(digests, remote.Digest)
		}
		fmt.Printf("%s (%s) up to date: %t\n", service.Name, image, upToDate)
		// Each replica has its own ps line, the service only needs to be listed once
		if outdatedService := fmt.Sprintf("%s (%s)", service.Name, image); !upToDate && !slices.Contains(outdated, outdatedService) {
			outdated = append(outdated, outdatedService)
		}
	}

	if len(outdated) == 0 {
		return
	}
	if counter >= maxUpdateAttempts {
		logging.WriteLog(fmt.Sprintf("%s: %s still outdated after %d update(s), giving up until the next check", app.Name, strings.Join(outdated, ", "), counter), logging.LevelWarn)
		return
	}
	performApplicationUpdate(app, outdated, counter+1, remotes)
}

// repoDigests returns the registry digests of the image a container runs
func repoDigests(containerID string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), localInspectTimeout)
	containerCmd := exec.CommandContext(ctx, "docker", "inspect", "--type", "container", "--format", "{{.Image}}", containerID)
	out, err := containerCmd.Output()
	cancel()
	if err != nil {
		return nil, fmt.Errorf("docker inspect %s failed: %s", containerID, failureReason(ctx, err, localInspectTimeout))
	}
	imageID := strings.TrimSpace(string(out))

	ctx, cancel = context.WithTimeout(context.Background(), localInspectTimeout)
	imageCmd := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{json .RepoDigests}}", imageID)
	out, err = imageCmd.Output()
	cancel()
	if err != nil {
		return nil, fmt.Errorf("docker image inspect %s failed: %s", imageID, failureReason(ctx, err, localInspectTimeout))
	}
	digests, err := parseRepoDigests(out)
	if err != nil {
		return nil, fmt.Errorf("parsing repo digests of %s: %w", imageID, err)
	}
	return digests, nil
}

// parseServices reads the output of checkForUpdate's docker compose ps, one tab-separated service per line
// Lines without all 5 fields are logged and skipped instead of crashing the run
func parseServices(out string) []Service {
	var services []Service
	for _, line := range strings.Split(out, "\n") {
		// Trimming the whole output would also strip the trailing tab of an empty last field
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 5 {
			log.Printf("skipping unexpected docker compose ps line: %q", line)
			continue
		}
		services = append(services, Service{Name: fields[0], Image: fields[1], State: fields[2], ContainerID: fields[3], Digest: fields[4]})
	}
	return services
}

// configuredImages maps each service to the image its compose file asks for, from the output of docker compose config --format json
func configuredImages(out []byte) (map[string]string, error) {
	var project struct {
		Services map[string]struct {
			Image string `json:"image"`
		} `json:"services"`
	}
	if err := json.Unmarshal(out, &project); err != nil {
		return nil, err
	}

	images := make(map[string]string, len(project.Services))
	for name, service := range project.Services {
		if service.Image != "" {
			images[name] = service.Image
		}
	}
	return images, nil
}

// parseRepoDigests keeps the digests from the output of docker image inspect --format "{{json .RepoDigests}}", e.g. ["nginx@sha256:…"]
func parseRepoDigests(out []byte) ([]string, error) {
	var references []string
	if err := json.Unmarshal(out, &references); err != nil {
		return nil, err
	}

	digests := make([]string, 0, len(references))
	for _, reference := range references {
		if _, digest, ok := strings.Cut(reference, "@"); ok {
			digests = append(digests, digest)
		}
	}
	return digests, nil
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

	// Apps and services sharing an image, replicas of a service, and the check after an update only ask the registry once
	// The cache only lives for this call, a tag that moves while it runs is picked up by the next one
	remotes := map[string]RemoteManifest{}
	for _, app := range applications {
		checkForUpdate(app, 0, remotes)
	}
}
