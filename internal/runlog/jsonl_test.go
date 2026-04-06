package runlog

import (
	"path/filepath"
	"testing"
)

func TestAppendAndFindByRunID(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "runlog.jsonl")
	writer, err := NewWriter(path)
	if err != nil {
		t.Fatalf("new writer: %v", err)
	}

	if err := writer.Append(Record{
		RunID: "run_alpha",
		Kind:  "seed_initialized",
		Payload: map[string]any{
			"agent_id": "initial",
		},
	}); err != nil {
		t.Fatalf("append first record: %v", err)
	}

	if err := writer.Append(Record{
		RunID: "run_beta",
		Kind:  "other_event",
		Payload: map[string]any{
			"value": 42,
		},
	}); err != nil {
		t.Fatalf("append second record: %v", err)
	}

	records, err := FindByRunID(path, "run_alpha")
	if err != nil {
		t.Fatalf("find by run id: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record for run_alpha, got %d", len(records))
	}
}
