package main

import (
	"log"
	"strconv"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/docker"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/web"
)

func main() {
	cfg := config.GetConfig()
	scheduleMinutes, err := strconv.Atoi(cfg.ScheduleMinutes)
	if err != nil || scheduleMinutes <= 0 {
		log.Fatalf("schedule-minutes must be a positive whole number, got %q", cfg.ScheduleMinutes)
	}
	interval := time.Duration(scheduleMinutes) * time.Minute

	//! We run the updater in the background, so the webserver below can keep main blocked
	go func() {
		docker.PerformUpdate()
		for range time.Tick(interval) {
			docker.PerformUpdate()
		}
	}()

	//! We run the webserver
	log.Fatal(web.StartWebServer("127.0.0.1:4000")) // TODO: allow users to choose the port in the .env
}
