package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	logMutex sync.Mutex
	// logPath is the file lines are appended to. Empty means console only:
	// that is the case in tests, which never call SetFile, so `go test`
	// no longer leaves .log files inside the package folders.
	logPath string
)

// SetFile makes every log line also go to path, creating its folder if needed.
// Called once from main.go at startup.
func SetFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("cannot create log folder: %w", err)
	}
	logMutex.Lock()
	logPath = path
	logMutex.Unlock()
	return nil
}

func Log(level string, context string, message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	logLine := fmt.Sprintf(
		"[%s] %-5s (%s): %s\n",
		time.Now().Format(time.RFC822),
		level,
		context,
		message,
	)

	fmt.Print(logLine)

	if logPath == "" {
		return
	}
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	_, _ = f.WriteString(logLine)
}

func LogError(context string, err error) {
	if err == nil {
		return
	}
	Log("ERROR", context, err.Error())
}

func LogInfo(context string, message string) {
	Log("INFO", context, message)
}
