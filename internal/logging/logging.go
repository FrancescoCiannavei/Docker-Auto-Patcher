package logging

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/FrancescoCiannavei/Docker-Auto-Patcher/internal/config"
)

var (
	logsDir     = "./logs/"
	loadLogsDir sync.Once
)

const logsFormat = ".log"

// Reads logs-dir from config.json on the first call only, so the folder can't change while the updater and the web server write logs
// The first call has to come after flag.Parse in main, or it reads the default config.json
func Dir() string {
	loadLogsDir.Do(func() {
		if dir := config.GetConfig().LogsDir; dir != "" {
			logsDir = dir
		}
	})
	return logsDir
}

// 10 commandments of logging: https://www.masterzen.fr/2013/01/13/the-10-commandments-of-logging/
func WriteLog(message string, level Level) {
	if level == (Level{}) { // Level{} still compiles, don't write an empty level
		level = LevelInfo
	}

	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("creating logs dir: %v, message was: [%s] %s", err, level, message)
		return
	}

	name := filepath.Join(dir, time.Now().Format(time.DateOnly)+logsFormat)

	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("writing log file: %v, message was: [%s] %s", err, level, message)
		return
	}
	defer f.Close()

	fmt.Fprintln(f, "["+time.Now().Format(time.TimeOnly)+"]", "["+level.String()+"]", message)
}

// Fatal writes the message at FATAL level and exits
// The file keeps the reason once the app is gone, stderr shows it to whoever started the app
func Fatal(message string) {
	WriteLog(message, LevelFatal)
	log.Fatal(message)
}

// Returns a list of dates based on the log files we have
// If we have a log on date 2026-12-03 we get the 2026-12-03.log file, we return an array with that date included
func ListLogs(fromDate time.Time, toDate time.Time) []time.Time {
	var logsList []time.Time
	logFiles, err := os.ReadDir(Dir())
	if err != nil {
		return nil
	}
	for _, file := range logFiles {
		if file.IsDir() {
			continue
		}
		if strings.HasSuffix(file.Name(), ".log") { // We only care about .log files, there might be other file types
			logName := strings.Replace(file.Name(), ".log", "", 1)
			date, err := time.Parse(time.DateOnly, logName)
			if err != nil {
				continue
			}
			// A zero time leaves that side of the range open, both bounds are inclusive
			if !fromDate.IsZero() && date.Before(fromDate) {
				continue
			}
			if !toDate.IsZero() && date.After(toDate) {
				continue
			}
			logsList = append(logsList, date)
		}
	}
	return logsList
}

func ReadLog(date time.Time) string {
	name := filepath.Join(Dir(), date.Format(time.DateOnly)+logsFormat)
	data, err := os.ReadFile(name)
	if err != nil {
		return ""
	}
	return string(data)
}
