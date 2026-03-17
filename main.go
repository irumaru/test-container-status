package testcontainerstatus

import (
	"flag"
	"log/slog"
	"os"
	"time"
)

func main() {
	exitStatus := flag.Int("set-exit-status", 0, "Exit status to return")
	runTime := flag.Int("run-time-seconds", 1, "Time in seconds to run before exiting")
	flag.Parse()

	slog.Info("Starting test container with exit status", "exitStatus", *exitStatus, "runTimeSeconds", *runTime)

	time.Sleep(time.Duration(*runTime) * time.Second)

	slog.Info("Exiting test container with exit status", "exitStatus", *exitStatus)
	os.Exit(*exitStatus)
}
