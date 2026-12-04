// Starts or stops every app in config.json, so the development apps can be brought up in one go
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/docker"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/dev up|down")
		os.Exit(2)
	}

	failed := 0
	for _, app := range config.GetConfig().Applications {
		args := docker.ComposeUpArgs(app)
		if os.Args[1] == "down" {
			// The project name is enough to find the containers. Reusing the custom up command's -f without its --env-file fails on unset variables
			args = []string{"compose", "-p", filepath.Base(app.Path), "down"}
		}

		fmt.Printf("%s: docker %s\n", app.Name, strings.Join(args, " "))

		cmd := exec.Command("docker", args...)
		cmd.Dir = app.Path
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		// Keep going, one broken app shouldn't stop the others from starting
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", app.Name, err)
			failed++
		}
	}

	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%d app(s) failed\n", failed)
		os.Exit(1)
	}
}
