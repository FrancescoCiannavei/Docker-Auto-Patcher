package main

import (
	"log"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/web"
)

func main() {
	log.Fatal(web.StartWebServer("127.0.0.1:4000")) // TODO: allow users to choose the port in the .env
	// docker.PerformUpdate()
}
