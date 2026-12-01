//go:build windows

package logger

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRotateLog(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "openuem-log.txt")

	// A small log is kept as it is
	if err := os.WriteFile(logPath, []byte("small"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := rotateLog(logPath); err != nil {
		t.Fatalf("could not check a small log: %v", err)
	}
	if _, err := os.Stat(logPath); err != nil {
		t.Error("a small log was rotated")
	}
	if _, err := os.Stat(logPath + rotatedLogSuffix); !os.IsNotExist(err) {
		t.Error("a small log has an old copy")
	}

	// A log past the limit is rotated, replacing the previous old copy
	if err := os.WriteFile(logPath, make([]byte, maxLogSizeBytes), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logPath+rotatedLogSuffix, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := rotateLog(logPath); err != nil {
		t.Fatalf("could not rotate a big log: %v", err)
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Error("a big log was not rotated away")
	}
	data, err := os.ReadFile(logPath + rotatedLogSuffix)
	if err != nil || len(data) != maxLogSizeBytes {
		t.Error("the big log didn't replace the previous old copy")
	}
}
