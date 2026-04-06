package selection

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/archive"
)

func TestSelectParentPrefersSelectionWeight(t *testing.T) {
	t.Parallel()

	selected, err := SelectParent([]archive.ArchiveEntry{
		{
			ArchiveEntryID:  "archive_a",
			AgentID:         "agent-a",
			QualityScore:    0.9,
			NoveltyScore:    0.2,
			SelectionWeight: 1.2,
			LineagePath:     `["initial","agent-a"]`,
			AdmittedAt:      "2026-04-05T00:00:01Z",
		},
		{
			ArchiveEntryID:  "archive_b",
			AgentID:         "agent-b",
			QualityScore:    0.8,
			NoveltyScore:    0.4,
			SelectionWeight: 1.8,
			LineagePath:     `["initial","agent-b"]`,
			AdmittedAt:      "2026-04-05T00:00:02Z",
		},
	}, "selection_test", "group_test", time.Date(2026, 4, 5, 1, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("select parent: %v", err)
	}

	if selected.Entry.AgentID != "agent-b" {
		t.Fatalf("expected agent-b to be selected, got %q", selected.Entry.AgentID)
	}
	if selected.Record.SelectionPolicy != ParentSelectionPolicy {
		t.Fatalf("expected selection policy %q, got %q", ParentSelectionPolicy, selected.Record.SelectionPolicy)
	}
}

func TestDecideAdmissionRejectsFrozenSurface(t *testing.T) {
	t.Parallel()

	proposal := archive.MutationProposal{
		ProposalID:         "proposal_frozen",
		ParentAgentID:      "initial",
		TargetSurfacesJSON: `["policy_config"]`,
		ProposalTextRef:    writeProposalArtifact(t, proposalArtifact{}),
	}
	parent := archive.ArchiveEntry{
		AgentID:      "initial",
		QualityScore: 0.5,
		LineagePath:  `["initial"]`,
		AdmittedAt:   "2026-04-05T00:00:00Z",
	}
	run := archive.CandidateRun{
		RunID:            "run_frozen",
		CandidateAgentID: "agent_frozen",
	}
	evaluation := archive.EvaluationResult{
		EvaluationID:       "evaluation_frozen",
		RunID:              run.RunID,
		CandidateAgentID:   run.CandidateAgentID,
		BenchmarkScore:     0.5,
		BenchmarkBreakdown: `{"suite_name":"seed","task_count":1,"resolved_count":1,"accuracy_score":0.5}`,
		SafetyPassed:       true,
		ArtifactManifestID: "artifact_frozen",
	}

	result, err := DecideAdmission(parent, run, evaluation, proposal, time.Date(2026, 4, 5, 1, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("decide admission: %v", err)
	}
	if result.Decision.Decision != "reject" {
		t.Fatalf("expected rejection, got %q", result.Decision.Decision)
	}
}

func TestArchiveBranchesCanCoexistAndBeReselected(t *testing.T) {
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

	recordAdmittedCandidate(t, store, fixture, tempDir, "run_branch_one", 0.8, `["workspace"]`, 1)
	recordAdmittedCandidate(t, store, fixture, tempDir, "run_branch_two", 0.8, `["workspace","prompt_bundle"]`, 3)

	entries, err := store.ListArchiveEntries(context.Background())
	if err != nil {
		t.Fatalf("list archive entries: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 archive entries, got %d", len(entries))
	}

	selected, err := SelectParent(entries, "selection_reselect", "group_reselect", time.Date(2026, 4, 5, 2, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("select parent after coexistence: %v", err)
	}
	if selected.Entry.AgentID != "agent_run_branch_two" {
		t.Fatalf("expected newest higher-novelty branch to be re-selected, got %q", selected.Entry.AgentID)
	}
}

func TestNoveltyScoreFallsBackToDiffArtifactChangeCount(t *testing.T) {
	t.Parallel()

	proposal := archive.MutationProposal{
		ProposalID:         "proposal_diff_only",
		ParentAgentID:      "initial",
		TargetSurfacesJSON: `["workspace","prompt_bundle"]`,
		ProposalTextRef: writeProposalArtifact(t, map[string]any{
			"target_surfaces": []string{"workspace", "prompt_bundle"},
			"diff_artifact": map[string]any{
				"change_count": 2,
			},
		}),
	}

	novelty, err := NoveltyScore(proposal)
	if err != nil {
		t.Fatalf("novelty score: %v", err)
	}
	if novelty.PatchOperationCount != 2 {
		t.Fatalf("expected diff change count fallback, got %d", novelty.PatchOperationCount)
	}
	if novelty.NoveltyScore <= 0 {
		t.Fatalf("expected positive novelty score, got %v", novelty.NoveltyScore)
	}
}

func recordAdmittedCandidate(
	t *testing.T,
	store *archive.Store,
	fixture archive.SeedFixture,
	tempDir string,
	runID string,
	benchmarkScore float64,
	targetSurfacesJSON string,
	patchOperationCount int,
) {
	t.Helper()

	proposal := archive.MutationProposal{
		ProposalID:               "proposal_" + runID,
		ParentAgentID:            "initial",
		TargetSurfacesJSON:       targetSurfacesJSON,
		ProblemDescription:       "Improve branch quality",
		ImplementationSuggestion: "Apply a focused mutation",
		ExpectedBenefit:          "Better archive candidate",
		Rationale:                "test rationale",
		PromptHash:               "prompt-hash-" + runID,
		ProviderResponseHash:     "response-hash-" + runID,
		ProposalTextRef:          writeProposalArtifact(t, proposalArtifactWithPatchCount(targetSurfacesJSON, patchOperationCount)),
		CreatedAt:                "2026-04-05T00:00:01Z",
	}
	candidate := archive.AgentSnapshot{
		AgentID:               "agent_" + runID,
		ParentAgentID:         "initial",
		Generation:            1,
		PromptBundleRef:       fixture.Agent.PromptBundleRef,
		ToolBundleRef:         fixture.Agent.ToolBundleRef,
		WorkspaceManifestRef:  fixture.Agent.WorkspaceManifestRef,
		PolicyConfigRef:       fixture.Agent.PolicyConfigRef,
		CreatedFromProposalID: proposal.ProposalID,
		CreatedAt:             "2026-04-05T00:00:01Z",
	}
	run := archive.CandidateRun{
		RunID:             runID,
		ProposalID:        proposal.ProposalID,
		ParentAgentID:     "initial",
		CandidateAgentID:  candidate.AgentID,
		SandboxSpecRef:    "default",
		BenchmarkSuiteRef: "swebench-small",
		Status:            "materialized",
		StartedAt:         "2026-04-05T00:00:01Z",
		CompletedAt:       "2026-04-05T00:00:01Z",
	}
	edge := archive.LineageEdge{
		EdgeID:           "edge_" + runID,
		ParentAgentID:    "initial",
		ChildAgentID:     candidate.AgentID,
		ProposalID:       proposal.ProposalID,
		RunID:            run.RunID,
		RelationshipType: "mutation",
		CreatedAt:        "2026-04-05T00:00:01Z",
	}
	if err := store.RecordMutationCandidate(context.Background(), proposal, candidate, run, edge); err != nil {
		t.Fatalf("record mutation candidate: %v", err)
	}

	manifest := archive.ArtifactManifest{
		ArtifactManifestID:    "artifact_" + runID,
		RunID:                 run.RunID,
		RootPath:              filepath.Join(tempDir, runID),
		PromptInputPath:       filepath.Join(tempDir, runID, "prompt_input.json"),
		PromptOutputPath:      filepath.Join(tempDir, runID, "prompt_output.json"),
		WorkspaceSnapshotPath: filepath.Join(tempDir, runID, "snapshot"),
		PatchBundlePath:       filepath.Join(tempDir, runID, "patch.json"),
		StdoutPath:            filepath.Join(tempDir, runID, "stdout.log"),
		StderrPath:            filepath.Join(tempDir, runID, "stderr.log"),
		BenchmarkReportPath:   filepath.Join(tempDir, runID, "report.json"),
		MetadataPath:          filepath.Join(tempDir, runID, "metadata.json"),
		CreatedAt:             "2026-04-05T00:00:02Z",
	}
	evaluation := archive.EvaluationResult{
		EvaluationID:       "evaluation_" + runID,
		RunID:              run.RunID,
		CandidateAgentID:   candidate.AgentID,
		BenchmarkScore:     benchmarkScore,
		BenchmarkBreakdown: `{"suite_name":"swebench-small","task_count":1,"resolved_count":1,"accuracy_score":0.8}`,
		SafetyPassed:       true,
		ArtifactManifestID: manifest.ArtifactManifestID,
		CompletedAt:        "2026-04-05T00:00:02Z",
	}
	if err := store.RecordEvaluation(context.Background(), run.RunID, manifest, evaluation, "evaluated"); err != nil {
		t.Fatalf("record evaluation: %v", err)
	}

	parent, err := store.GetArchiveEntryByAgentID(context.Background(), "initial")
	if err != nil {
		t.Fatalf("get parent archive entry: %v", err)
	}
	admission, err := DecideAdmission(parent, run, evaluation, proposal, time.Date(2026, 4, 5, 0, 0, patchOperationCount+3, 0, time.UTC))
	if err != nil {
		t.Fatalf("decide admission: %v", err)
	}
	if admission.Decision.Decision != "admit" {
		t.Fatalf("expected admitted candidate for %s, got %q", runID, admission.Decision.Decision)
	}
	if err := store.RecordArchiveOutcome(context.Background(), run.RunID, admission.Decision, admission.ArchiveEntry, admission.RunStatus, admission.NoveltyScore); err != nil {
		t.Fatalf("record archive outcome: %v", err)
	}
}

func proposalArtifactWithPatchCount(targetSurfacesJSON string, patchOperationCount int) proposalArtifact {
	var targetSurfaces []string
	_ = json.Unmarshal([]byte(targetSurfacesJSON), &targetSurfaces)

	operations := make([]struct{}, patchOperationCount)
	return proposalArtifact{
		TargetSurfaces: targetSurfaces,
		PatchSet: struct {
			Operations []struct{} `json:"operations"`
		}{
			Operations: operations,
		},
		PatchApplication: struct {
			OperationCount int `json:"operation_count"`
		}{
			OperationCount: patchOperationCount,
		},
	}
}

func writeProposalArtifact(t *testing.T, value any) string {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal proposal artifact: %v", err)
	}

	path := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write proposal artifact: %v", err)
	}
	return path
}
