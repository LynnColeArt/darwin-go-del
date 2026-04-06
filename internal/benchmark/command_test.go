package benchmark

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
)

type stubSandbox struct {
	results []sandbox.Result
	errors  []error
	calls   []sandbox.Request
}

func (s *stubSandbox) Run(_ context.Context, req sandbox.Request) (sandbox.Result, error) {
	s.calls = append(s.calls, req)
	index := len(s.calls) - 1
	if index >= len(s.results) {
		return sandbox.Result{}, fmt.Errorf("missing stub result %d", index)
	}
	var err error
	if index < len(s.errors) {
		err = s.errors[index]
	}
	return s.results[index], err
}

func TestCommandRunnerEvaluateSuccessAndFailure(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	runner := &CommandRunner{
		Sandbox: &stubSandbox{
			results: []sandbox.Result{
				{ExitCode: 0, Stdout: "ok", Duration: 10 * time.Millisecond},
				{ExitCode: 9, Stderr: "failed", Duration: 15 * time.Millisecond},
			},
		},
	}

	report, err := runner.Evaluate(context.Background(), Request{
		RunID:         "run_eval_test",
		SuiteName:     "swebench-small",
		WorkspacePath: tempDir,
		ArtifactDir:   tempDir,
		SnapshotRoot:  filepath.Join(tempDir, "snapshot"),
		SandboxSpec:   sandbox.Spec{ImageName: "golang:1.25.4"},
		Tasks: []TaskSpec{
			{TaskID: "task-alpha", Command: "go test ./..."},
			{TaskID: "task-beta", Command: "go test ./..."},
		},
	})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if report.Summary.TaskCount != 2 || report.Summary.ResolvedCount != 1 {
		t.Fatalf("unexpected summary: %#v", report.Summary)
	}
	if report.Summary.AccuracyScore != 0.5 {
		t.Fatalf("expected accuracy 0.5, got %v", report.Summary.AccuracyScore)
	}
	stdoutBytes, err := os.ReadFile(report.StdoutPath)
	if err != nil {
		t.Fatalf("read stdout artifact: %v", err)
	}
	if !strings.Contains(string(stdoutBytes), "task-alpha") {
		t.Fatalf("expected task id in stdout artifact, got %q", string(stdoutBytes))
	}
}

func TestCommandRunnerEvaluateTimeoutTask(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	runner := &CommandRunner{
		Sandbox: &stubSandbox{
			results: []sandbox.Result{
				{ExitCode: -1, TimedOut: true, Duration: 50 * time.Millisecond},
			},
			errors: []error{context.DeadlineExceeded},
		},
	}

	report, err := runner.Evaluate(context.Background(), Request{
		RunID:         "run_eval_timeout",
		SuiteName:     "swebench-small",
		WorkspacePath: tempDir,
		ArtifactDir:   tempDir,
		SnapshotRoot:  filepath.Join(tempDir, "snapshot"),
		SandboxSpec:   sandbox.Spec{ImageName: "golang:1.25.4"},
		Tasks: []TaskSpec{
			{TaskID: "task-timeout", Command: "go test ./..."},
		},
	})
	if err != nil {
		t.Fatalf("evaluate timeout: %v", err)
	}
	if !report.TaskResults[0].TimedOut {
		t.Fatalf("expected timed out task result, got %#v", report.TaskResults[0])
	}
	if report.Summary.ResolvedCount != 0 {
		t.Fatalf("expected zero resolved tasks, got %#v", report.Summary)
	}
}
