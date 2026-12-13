package docker

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// The key docker login saves Docker Hub credentials under in config.json
const hubServer = "https://index.docker.io/v1/"

// HubLoggedIn tells whether docker login saved Docker Hub credentials for the user running the app
// It reads the same config.json the app's docker commands use, so it answers for the right user even under sudo or systemd
func HubLoggedIn() (bool, error) {
	// DOCKER_CONFIG is the folder docker reads config.json from instead of ~/.docker, the app's docker commands inherit it
	dir := os.Getenv("DOCKER_CONFIG")

	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return false, fmt.Errorf("finding the docker config folder: %w", err)
		}
		dir = filepath.Join(home, ".docker")
	}
	path := filepath.Join(dir, "config.json")

	out, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil // docker creates the file on the first login
	}
	if err != nil {
		return false, fmt.Errorf("reading %s: %w", path, err)
	}
	loggedIn, err := hasHubLogin(out)
	if err != nil {
		return false, fmt.Errorf("parsing %s: %w", path, err)
	}
	return loggedIn, nil
}

// hasHubLogin reads a docker config.json and only looks at which registries have an entry, never at the credentials
// With a credential store, like Docker Desktop's, the credentials live outside the file, but docker login still adds an empty entry
func hasHubLogin(out []byte) (bool, error) {
	var cfg struct {
		Auths map[string]struct{} `json:"auths"` // struct{} so the credentials aren't decoded at all
	}
	if err := json.Unmarshal(out, &cfg); err != nil {
		return false, err
	}
	_, ok := cfg.Auths[hubServer]
	return ok, nil
}
