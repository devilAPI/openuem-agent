//go:build windows

package logger

import (
	"log"
	"os"
	"path/filepath"
)

// maxLogSizeBytes is when the log is rotated: it's checked when the agent
// starts, so a long session isn't interrupted, and the worst case on disk is
// the limit plus one full previous log
const maxLogSizeBytes = 5 * 1024 * 1024

// rotatedLogSuffix is the name of the previous session's log after a rotation
const rotatedLogSuffix = ".old"

func New() *OpenUEMLogger {
	logger := OpenUEMLogger{}

	// Get executable path to store logs
	ex, err := os.Executable()
	if err != nil {
		log.Fatalf("could not get executable info: %v", err)
	}
	wd := filepath.Dir(ex)

	logsDir := filepath.Join(wd, "logs")
	if _, err := os.Stat(logsDir); os.IsNotExist(err) {
		if err := os.MkdirAll(logsDir, 0755); err != nil {
			log.Fatalf("[FATAL]: could not create log directory, reason: %v", err)
		}
	}

	logPath := filepath.Join(logsDir, "openuem-log.txt")
	rotateErr := rotateLog(logPath)

	// The log is appended to, not truncated: the log of the last session
	// survives the restarts of the service, e.g. to see why an update run was
	// interrupted by one
	logger.LogFile, err = os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		log.Fatalf("could not create log file: %v", err)
	}

	log.SetOutput(logger.LogFile)
	log.SetPrefix("openuem-agent: ")
	log.SetFlags(log.Ldate | log.Ltime)

	// The agent has been (re)started: a session boundary in the log makes the
	// previous session's end diagnosable, e.g. an interrupted update run
	log.Println("[INFO]: agent log session starts")

	if rotateErr != nil {
		// The rotation may fail e.g. while a text editor holds the file: the
		// log keeps being appended to, nothing is lost
		log.Printf("[WARN]: could not rotate the log file, reason: %v", rotateErr)
	}

	return &logger
}

// rotateLog moves the log of the previous sessions out of the way when it grew
// past maxLogSizeBytes, so the log directory keeps a bounded size while the
// latest sessions stay readable
func rotateLog(logPath string) error {
	info, err := os.Stat(logPath)
	if err != nil || info.Size() < maxLogSizeBytes {
		return nil
	}
	return os.Rename(logPath, logPath+rotatedLogSuffix)
}
