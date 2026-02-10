package lncho

import (
	"io"
	"os"
	"sync"
)

var (
	slog *Logger // Logger singleton
	once sync.Once
)

// Logger is the struct that contains
// all config needed for the logging
type Logger struct {
	mu sync.Mutex

	level  Level
	output io.Writer

	timestamp bool
}

// GetInstance initializes (if not already initialized)
// and returns the [Logger] singleton
func GetInstance() *Logger {
	once.Do(func() {
		slog = newLogger()
	})
	return slog
}

// Level sets the [Logger] level,
// the function is race condition safe
func (log *Logger) Level(l Level) {
	log.mu.Lock()
	defer log.mu.Unlock()

	log.level = l
}

// Output sets the [Logger] output destination,
// the function is race condition safe
func (log *Logger) Output(w io.Writer) {
	log.mu.Lock()
	defer log.mu.Unlock()

	log.output = w
}

// TimeStamp sets the [Logger] timestamp
// boolean (do or do not add time while logging),
// the function is race condition safe
func (log *Logger) TimeStamp(b bool) {
	log.mu.Lock()
	defer log.mu.Unlock()

	log.timestamp = b
}

func (log *Logger) shouldLog(l Level) bool {
	return l >= log.level
}

// newLogger returns a new instance of the Logger
// (with debug level and standard output)
func newLogger() *Logger {
	return &Logger{
		level:     LEVEL_Debug,
		output:    os.Stdout,
		timestamp: true,
	}
}
