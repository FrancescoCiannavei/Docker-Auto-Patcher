package logging

import (
	"fmt"
	"log"
	"os"
	"time"
)

// 10 commandments of logging: https://www.masterzen.fr/2013/01/13/the-10-commandments-of-logging/
func WriteLog(message string, level Level) {
	name := "./logs/" + time.Now().Format(time.DateOnly) + ".log"

	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if level == (Level{}) { // Level{} still compiles, don't write an empty level
		level = LevelInfo
	}

	fmt.Fprintln(f, "["+time.Now().Format(time.TimeOnly)+"]", "["+level.String()+"]", message)
}

// TODO: Build a read logs function
// func ReadLogs() {}
