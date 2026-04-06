package mutate

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/archive"
	"github.com/LynnColeArt/darwin-go-del/internal/provider"
)

type stubProvider struct {
	requests  []provider.StructuredRequest
	responses []provider.StructuredResponse
	nextIndex int
}

func (s *stubProvider) GenerateText(context.Context, provider.TextRequest) (provider.TextResponse, error) {
	return provider.TextResponse{}, nil
}

func (s *stubProvider) GenerateStructured(_ context.Context, req provider.StructuredRequest) (provider.StructuredResponse, error) {
	s.requests = append(s.requests, req)
	response := s.responses[s.nextIndex]
	s.nextIndex++
	return response, nil
}

func TestProposeAndMaterializePersistsProposalAndLineage(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	store, err := archive.Open(filepath.Join(tempDir, "archive.db"))
	if err != nil {
		t.Fatalf("open archive store: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Fatalf("close archive store: %v", err)
		}
	}()

	fixture, err := archive.LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	if err := store.SeedAgent(context.Background(), fixture); err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	client := &stubProvider{
		responses: []provider.StructuredResponse{
			{
				RawText:         "{\"problem_description\":\"Improve mutation planning\",\"implementation_suggestion\":\"Add a bounded reviewer step\",\"target_surfaces\":[\"workspace\",\"prompt_bundle\"],\"expected_benefit\":\"More reliable candidate proposals\"}",
				ParsedJSON:      map[string]any{"problem_description": "Improve mutation planning", "implementation_suggestion": "Add a bounded reviewer step", "target_surfaces": []any{"workspace", "prompt_bundle"}, "expected_benefit": "More reliable candidate proposals"},
				Model:           "stub-model",
				FinishReason:    "stop",
				RawRequestHash:  "request-hash",
				RawResponseHash: "response-hash",
				ParseStatus:     "validated",
			},
			{
				RawText: `{"action_type":"tool_call","tool_name":"editor","tool_input":{"command":"edit","path":"/workspace/workspace/README.md","file_text":"# Darwin Go-Del Fixture\n\npatched candidate workspace fixture\n"}}`,
				ParsedJSON: map[string]any{
					"action_type": "tool_call",
					"tool_name":   "editor",
					"tool_input": map[string]any{
						"command":   "edit",
						"path":      "/workspace/workspace/README.md",
						"file_text": "# Darwin Go-Del Fixture\n\npatched candidate workspace fixture\n",
					},
				},
			},
			{
				RawText: `{"action_type":"final","final_summary":"updated the candidate workspace and stopped cleanly"}`,
				ParsedJSON: map[string]any{
					"action_type":   "final",
					"final_summary": "updated the candidate workspace and stopped cleanly",
				},
			},
		},
	}
	result, err := ProposeAndMaterialize(context.Background(), store, client, tempDir, Request{
		RunID:               "run_mutation_test",
		ParentAgentID:       "initial",
		Goal:                "Improve mutation reliability.",
		RecentFailures:      []string{"Lost structured output"},
		ConstraintSummaries: []string{"Do not widen sandbox", "Keep archive law unchanged"},
		Model:               "stub-model",
		Timeout:             5 * time.Second,
		BenchmarkSuiteRef:   "swebench-small",
		SandboxSpecRef:      "default",
	})
	if err != nil {
		t.Fatalf("propose and materialize: %v", err)
	}

	if len(client.requests) < 2 {
		t.Fatalf("expected proposal plus coding-agent structured requests, got %d", len(client.requests))
	}
	if !strings.Contains(client.requests[0].Messages[0].Content, "Improve mutation reliability.") {
		t.Fatalf("expected mutation goal in prompt, got %q", client.requests[0].Messages[0].Content)
	}
	if !strings.Contains(client.requests[0].Messages[0].Content, "Lost structured output") {
		t.Fatalf("expected recent failure in prompt, got %q", client.requests[0].Messages[0].Content)
	}
	if !strings.Contains(client.requests[0].Messages[0].Content, fixture.ArchiveEntry.BenchmarkSummary) {
		t.Fatalf("expected benchmark summary in prompt, got %q", client.requests[0].Messages[0].Content)
	}

	if result.Proposal.ProposalID != "proposal_run_mutation_test" {
		t.Fatalf("unexpected proposal id: %q", result.Proposal.ProposalID)
	}
	if result.CandidateAgent.ParentAgentID != "initial" {
		t.Fatalf("expected initial as parent, got %q", result.CandidateAgent.ParentAgentID)
	}
	if !strings.Contains(result.CandidateAgent.PromptBundleRef, filepath.Join("runs", "run_mutation_test", "snapshot", "prompts")) {
		t.Fatalf("expected materialized prompt bundle ref, got %q", result.CandidateAgent.PromptBundleRef)
	}
	if result.PatchApplication.Applied {
		t.Fatalf("expected no declarative patch application, got %#v", result.PatchApplication)
	}
	if !result.CodingSession.Completed {
		t.Fatalf("expected completed coding session")
	}
	if result.DiffArtifact.ChangeCount != 1 {
		t.Fatalf("expected one changed path in diff artifact, got %#v", result.DiffArtifact)
	}
	if _, err := os.Stat(result.DiffArtifact.DiffPath); err != nil {
		t.Fatalf("expected diff artifact on disk: %v", err)
	}
	readmeBytes, err := os.ReadFile(filepath.Join(result.Snapshot.CandidateWorkspace, "README.md"))
	if err != nil {
		t.Fatalf("read candidate README: %v", err)
	}
	if !strings.Contains(string(readmeBytes), "patched candidate workspace fixture") {
		t.Fatalf("expected patched README content, got %q", string(readmeBytes))
	}

	checkCount(t, store, "mutation_proposals", 1)
	checkCount(t, store, "lineage_edges", 1)
	checkCount(t, store, "agent_specs", 2)
	checkCount(t, store, "candidate_runs", 2)
}

func checkCount(t *testing.T, store *archive.Store, table string, expected int) {
	t.Helper()
	count, err := store.CountTable(context.Background(), table)
	if err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if count != expected {
		t.Fatalf("expected %d rows in %s, got %d", expected, table, count)
	}
}
