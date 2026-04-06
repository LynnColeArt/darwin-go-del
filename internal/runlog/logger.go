package runlog

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

type Logger struct {
	mu  sync.Mutex
	out io.Writer
}

type LogEntry struct {
	Timestamp time.Time      `json:"timestamp"`
	Level     string         `json:"level"`
	Message   string         `json:"message"`
	Fields    map[string]any `json:"fields,omitempty"`
}

func NewLogger(out io.Writer) *Logger {
	if out == nil {
		out = os.Stderr
	}
	return &Logger{out: out}
}

func (l *Logger) Info(message string, fields map[string]any) error {
	return l.write("info", message, fields)
}

func (l *Logger) Error(message string, fields map[string]any) error {
	return l.write("error", message, fields)
}

func (l *Logger) write(level, message string, fields map[string]any) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry := LogEntry{
		Timestamp: time.Now().UTC(),
		Level:     level,
		Message:   message,
		Fields:    fields,
	}
	encoder := json.NewEncoder(l.out)
	return encoder.Encode(entry)
}
