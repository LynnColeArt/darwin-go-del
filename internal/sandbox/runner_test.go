package sandbox

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDockerRunnerSuccess(t *testing.T) {
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "args.log")
	binaryPath := filepath.Join(tempDir, "docker")
	script := "#!/bin/sh\n" +
		"printf '%s\n' \"$@\" >" + logPath + "\n" +
		"echo sandbox-ok\n"
	if err := os.WriteFile(binaryPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake docker: %v", err)
	}

	runner := &DockerRunner{Binary: binaryPath}
	result, err := runner.Run(context.Background(), Request{
		RunID:   "run_sandbox_success",
		Spec:    Spec{ImageName: "golang:1.25.4", CPUCount: 2, MemoryMB: 512},
		WorkDir: "/workspace",
		Command: "go test ./...",
		Mounts: []Mount{
			{Source: "/tmp/workspace", Target: "/workspace", ReadOnly: false},
			{Source: "/tmp/fixtures", Target: "/fixtures", ReadOnly: true},
		},
	})
	if err != nil {
		t.Fatalf("run sandbox: %v", err)
	}
	if strings.TrimSpace(result.Stdout) != "sandbox-ok" {
		t.Fatalf("expected sandbox-ok stdout, got %q", result.Stdout)
	}
	argsBytes, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read docker args: %v", err)
	}
	args := string(argsBytes)
	if !strings.Contains(args, "--network\nnone") {
		t.Fatalf("expected network none in args, got %q", args)
	}
	if !strings.Contains(args, "/tmp/fixtures:/fixtures:ro") {
		t.Fatalf("expected read-only mount in args, got %q", args)
	}
}

func TestDockerRunnerTimeout(t *testing.T) {
	tempDir := t.TempDir()
	binaryPath := filepath.Join(tempDir, "docker")
	script := "#!/bin/sh\nsleep 2\n"
	if err := os.WriteFile(binaryPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake docker: %v", err)
	}

	runner := &DockerRunner{Binary: binaryPath}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	result, err := runner.Run(ctx, Request{
		RunID:   "run_sandbox_timeout",
		Spec:    Spec{ImageName: "golang:1.25.4"},
		Command: "sleep 2",
	})
	if err == nil {
		t.Fatalf("expected timeout error")
	}
	if !result.TimedOut {
		t.Fatalf("expected timed out result, got %#v", result)
	}
}

func TestDockerRunnerFailedCommandReturnsExitCode(t *testing.T) {
	tempDir := t.TempDir()
	binaryPath := filepath.Join(tempDir, "docker")
	script := "#!/bin/sh\necho failed >&2\nexit 17\n"
	if err := os.WriteFile(binaryPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake docker: %v", err)
	}

	runner := &DockerRunner{Binary: binaryPath}
	result, err := runner.Run(context.Background(), Request{
		RunID:   "run_sandbox_failure",
		Spec:    Spec{ImageName: "golang:1.25.4"},
		Command: "false",
	})
	if err != nil {
		t.Fatalf("expected captured failure result, got error: %v", err)
	}
	if result.ExitCode != 17 {
		t.Fatalf("expected exit code 17, got %d", result.ExitCode)
	}
	if !strings.Contains(result.Stderr, "failed") {
		t.Fatalf("expected stderr capture, got %q", result.Stderr)
	}
}
