package runlog

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestLoggerWritesStructuredJSON(t *testing.T) {
	t.Parallel()

	var buffer bytes.Buffer
	logger := NewLogger(&buffer)
	if err := logger.Info("archive_listed", map[string]any{"entry_count": 1}); err != nil {
		t.Fatalf("log info: %v", err)
	}

	var entry LogEntry
	if err := json.Unmarshal(buffer.Bytes(), &entry); err != nil {
		t.Fatalf("unmarshal log entry: %v", err)
	}
	if entry.Level != "info" {
		t.Fatalf("expected info level, got %q", entry.Level)
	}
	if entry.Message != "archive_listed" {
		t.Fatalf("expected archive_listed message, got %q", entry.Message)
	}
	if got := entry.Fields["entry_count"]; got != float64(1) {
		t.Fatalf("expected entry_count 1, got %#v", got)
	}
}
