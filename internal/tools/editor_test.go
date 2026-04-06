package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorToolViewAndEdit(t *testing.T) {
	t.Parallel()

	workspaceRoot := t.TempDir()
	target := filepath.Join(workspaceRoot, "README.md")
	if err := os.WriteFile(target, []byte("line one\nline two\n"), 0o644); err != nil {
		t.Fatalf("write workspace file: %v", err)
	}

	tool := &EditorTool{WorkspaceRoot: workspaceRoot}
	viewResult, err := tool.Invoke(context.Background(), map[string]any{
		"command": "view",
		"path":    "/workspace/README.md",
	})
	if err != nil {
		t.Fatalf("view file: %v", err)
	}
	if !strings.Contains(viewResult.Output, "line one") {
		t.Fatalf("expected file content in view output, got %q", viewResult.Output)
	}

	if _, err := tool.Invoke(context.Background(), map[string]any{
		"command":   "edit",
		"path":      "/workspace/README.md",
		"file_text": "updated\n",
	}); err != nil {
		t.Fatalf("edit file: %v", err)
	}

	updated, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read updated file: %v", err)
	}
	if string(updated) != "updated\n" {
		t.Fatalf("unexpected file contents: %q", string(updated))
	}
}

func TestEditorToolRejectsPathEscape(t *testing.T) {
	t.Parallel()

	tool := &EditorTool{WorkspaceRoot: t.TempDir()}
	if _, err := tool.Invoke(context.Background(), map[string]any{
		"command": "view",
		"path":    "/etc/passwd",
	}); err == nil {
		t.Fatalf("expected path validation error")
	}
}

func TestEditorToolRejectsWriteOutsideAllowedMutationSurface(t *testing.T) {
	t.Parallel()

	workspaceRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspaceRoot, "workspace"), 0o755); err != nil {
		t.Fatalf("mkdir workspace: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(workspaceRoot, "snapshot", "policy"), 0o755); err != nil {
		t.Fatalf("mkdir policy: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workspaceRoot, "snapshot", "policy", "policy_config.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write policy file: %v", err)
	}

	tool := &EditorTool{
		WorkspaceRoot: workspaceRoot,
		AllowedPaths:  []string{"workspace"},
	}
	if _, err := tool.Invoke(context.Background(), map[string]any{
		"command": "view",
		"path":    "/workspace/snapshot/policy/policy_config.json",
	}); err == nil {
		t.Fatalf("expected allowed-surface validation error")
	}
}
