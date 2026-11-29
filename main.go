package main

import (
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/docker"
)

func main() {
	applications := config.GetApps()

	for _, app := range applications {
		docker.CheckForUpdate(app, 0)
	}
}
