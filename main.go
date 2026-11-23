package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "compose", "ps", "--format", "{{.Service}}\t{{.Image}}\t{{.State}}")
	cmd.Dir = "development/php-app-01" // TODO: make this dynamic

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
