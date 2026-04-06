package codingagent

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/provider"
	"github.com/LynnColeArt/darwin-go-del/internal/tools"
)

type mockProvider struct {
	structured []provider.StructuredResponse
	index      int
}

func (m *mockProvider) GenerateText(ctx context.Context, req provider.TextRequest) (provider.TextResponse, error) {
	return provider.TextResponse{}, nil
}

func (m *mockProvider) GenerateStructured(ctx context.Context, req provider.StructuredRequest) (provider.StructuredResponse, error) {
	response := m.structured[m.index]
	m.index++
	return response, nil
}

func TestRunUsesToolsAndCompletes(t *testing.T) {
	t.Parallel()

	workspaceRoot := t.TempDir()
	writeFile := filepath.Join(workspaceRoot, "README.md")
	if err := os.WriteFile(writeFile, []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("seed workspace file: %v", err)
	}

	client := &mockProvider{
		structured: []provider.StructuredResponse{
			{
				RawText: `{"action_type":"tool_call","tool_name":"editor","tool_input":{"command":"view","path":"/workspace/README.md"}}`,
				ParsedJSON: map[string]any{
					"action_type": "tool_call",
					"tool_name":   "editor",
					"tool_input": map[string]any{
						"command": "view",
						"path":    "/workspace/README.md",
					},
				},
			},
			{
				RawText: `{"action_type":"final","final_summary":"inspected the workspace"}`,
				ParsedJSON: map[string]any{
					"action_type":   "final",
					"final_summary": "inspected the workspace",
				},
			},
		},
	}

	registry := tools.NewRegistry(&tools.EditorTool{WorkspaceRoot: workspaceRoot})
	result, err := Run(context.Background(), client, Request{
		WorkspaceRoot:    workspaceRoot,
		PromptBundle:     agent.PromptBundle{SystemPrompt: "system", CodingPrompt: "workspace {{.WorkspaceRoot}} problem {{.ProblemStatement}}"},
		ToolBundle:       agent.ToolBundle{Tools: []agent.ToolSpec{{Name: "editor"}}},
		ProblemStatement: "inspect the workspace",
		TestDescription:  "none",
		MaxSteps:         4,
		Registry:         registry,
	})
	if err != nil {
		t.Fatalf("run coding agent: %v", err)
	}
	if !result.Completed {
		t.Fatalf("expected completed session")
	}
	if len(result.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(result.Steps))
	}
	if result.Steps[0].ToolName != "editor" {
		t.Fatalf("expected editor tool step, got %q", result.Steps[0].ToolName)
	}
}
