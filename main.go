package main

import (
	"flag"
	"fmt"
	"strconv"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/docker"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/logging"
	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/web"
)

func main() {
	flag.Parse()

	cfg := config.GetConfig()
	scheduleMinutes, err := strconv.Atoi(cfg.ScheduleMinutes)
	if err != nil || scheduleMinutes <= 0 {
		logging.Fatal(fmt.Sprintf("schedule-minutes must be a positive whole number, got %q", cfg.ScheduleMinutes))
	}
	interval := time.Duration(scheduleMinutes) * time.Minute

	// Marks every start in the log, so a restart or a crash shows up as a gap between two of these
	logging.WriteLog(fmt.Sprintf("starting, checking %d app(s) every %d minute(s), dashboard on %s", len(cfg.Applications), scheduleMinutes, cfg.WebListenAddress), logging.LevelNotice)

	//! We run the updater in the background, so the webserver below can keep main blocked
	go func() {
		docker.PerformUpdate()
		for range time.Tick(interval) {
			docker.PerformUpdate()
		}
	}()

	//! We run the webserver
	webListenAddress := cfg.WebListenAddress
	err = web.StartWebServer(webListenAddress)
	logging.Fatal(fmt.Sprintf("web server stopped: %v", err))
}
