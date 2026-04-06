package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
)

func TestBashToolRunsInSandbox(t *testing.T) {
	t.Parallel()

	workspaceRoot := t.TempDir()
	fakeDocker := filepath.Join(t.TempDir(), "docker")
	if err := os.WriteFile(fakeDocker, []byte("#!/bin/sh\necho sandbox-tool-ok\n"), 0o755); err != nil {
		t.Fatalf("write fake docker: %v", err)
	}

	tool := &BashTool{
		WorkspaceRoot: workspaceRoot,
		Runner:        &sandbox.DockerRunner{Binary: fakeDocker},
		SpecConfig: sandbox.Spec{
			ImageName: "golang:1.25.4",
		},
	}

	result, err := tool.Invoke(context.Background(), map[string]any{
		"command": "pwd",
	})
	if err != nil {
		t.Fatalf("invoke bash tool: %v", err)
	}
	if !strings.Contains(result.Output, "sandbox-tool-ok") {
		t.Fatalf("expected sandbox output, got %q", result.Output)
	}
}
