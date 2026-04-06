package prompt

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
)

func TestRenderCodingTask(t *testing.T) {
	t.Parallel()

	bundle := agent.PromptBundle{
		SystemPrompt: "You are the coding agent for {{.WorkspaceRoot}}.",
		CodingPrompt: "Solve:\n{{.ProblemStatement}}\n\nTest notes:\n{{.TestDescription}}",
	}

	rendered, err := RenderCodingTask(bundle, CodingTaskInput{
		WorkspaceRoot:    "/workspace",
		ProblemStatement: "Fix failing benchmark case.",
		TestDescription:  "Run go test ./...",
	})
	if err != nil {
		t.Fatalf("render coding task: %v", err)
	}
	if !strings.Contains(rendered.SystemPrompt, "/workspace") {
		t.Fatalf("expected workspace root in system prompt, got %q", rendered.SystemPrompt)
	}
	if !strings.Contains(rendered.UserPrompt, "Fix failing benchmark case.") {
		t.Fatalf("expected problem statement in user prompt, got %q", rendered.UserPrompt)
	}
}

func TestRenderMutation(t *testing.T) {
	t.Parallel()

	bundle := agent.PromptBundle{
		SystemPrompt:   "You are agent {{.AgentID}}.",
		MutationPrompt: "Failures:\n{{bulletList .RecentFailures}}\n\nConstraints:\n{{bulletList .ConstraintSummaries}}",
	}

	rendered, err := RenderMutation(bundle, MutationInput{
		AgentID:             "initial",
		RecentFailures:      []string{"Dropped useful context"},
		ConstraintSummaries: []string{"Do not widen sandbox", "Keep archive law unchanged"},
	})
	if err != nil {
		t.Fatalf("render mutation: %v", err)
	}
	if !strings.Contains(rendered.SystemPrompt, "initial") {
		t.Fatalf("expected agent id in system prompt, got %q", rendered.SystemPrompt)
	}
	if !strings.Contains(rendered.UserPrompt, "- Dropped useful context") {
		t.Fatalf("expected failure bullet in user prompt, got %q", rendered.UserPrompt)
	}
	if !strings.Contains(rendered.UserPrompt, "- Keep archive law unchanged") {
		t.Fatalf("expected constraint bullet in user prompt, got %q", rendered.UserPrompt)
	}
}

func TestReferencePromptBundleRenders(t *testing.T) {
	t.Parallel()

	bundle, err := agent.LoadPromptBundle(filepath.Join("..", "..", "fixtures", "seed", "prompts", "reference.json"))
	if err != nil {
		t.Fatalf("load prompt bundle: %v", err)
	}

	codingPrompt, err := RenderCodingTask(bundle, CodingTaskInput{
		WorkspaceRoot:    "/workspace",
		ProblemStatement: "Fix the failing benchmark instance.",
		TestDescription:  "Run go test ./...",
	})
	if err != nil {
		t.Fatalf("render coding prompt from reference bundle: %v", err)
	}
	if !strings.Contains(codingPrompt.UserPrompt, "/workspace") {
		t.Fatalf("expected workspace root in coding prompt, got %q", codingPrompt.UserPrompt)
	}

	mutationPrompt, err := RenderMutation(bundle, MutationInput{
		AgentID:             "initial",
		ParentAgentID:       "",
		Generation:          0,
		PromptBundleRef:     "fixtures/seed/prompts/reference.json",
		ToolBundleRef:       "fixtures/seed/tools/reference.json",
		WorkspaceManifest:   "fixtures/seed/workspace_manifest.json",
		PolicyConfigRef:     "fixtures/seed/policy_config.json",
		BenchmarkSummary:    "seed baseline",
		ImprovementGoal:     "Increase reliability of mutation proposal generation.",
		RecentFailures:      []string{"Dropped structured output"},
		ConstraintSummaries: []string{"Do not widen sandbox", "Keep archive law unchanged"},
	})
	if err != nil {
		t.Fatalf("render mutation prompt from reference bundle: %v", err)
	}
	if !strings.Contains(mutationPrompt.UserPrompt, "Increase reliability of mutation proposal generation.") {
		t.Fatalf("expected improvement goal in mutation prompt, got %q", mutationPrompt.UserPrompt)
	}
}
