package archive

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/LynnColeArt/darwin-go-del/internal/runlog"
)

func TestSeedAgentInitializesArchiveAndRunlog(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	store, err := Open(filepath.Join(tempDir, "archive.db"))
	if err != nil {
		t.Fatalf("open archive store: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Fatalf("close archive store: %v", err)
		}
	}()

	fixture := SeedFixture{
		RunID: "run_seed_initial",
		Agent: AgentSnapshot{
			AgentID:               "initial",
			ParentAgentID:         "",
			Generation:            0,
			PromptBundleRef:       "prompts/reference",
			ToolBundleRef:         "tools/reference",
			WorkspaceManifestRef:  "fixtures/seed/workspace_manifest.json",
			PolicyConfigRef:       "fixtures/seed/policy_config.json",
			CreatedFromProposalID: "",
			CreatedAt:             "2026-04-05T00:00:00Z",
		},
		ArchiveEntry: ArchiveEntry{
			ArchiveEntryID:   "archive_initial",
			AgentID:          "initial",
			EvaluationID:     "",
			QualityScore:     0.0,
			NoveltyScore:     1.0,
			SelectionWeight:  1.0,
			BenchmarkSummary: `{"suite_name":"seed","task_count":0,"accuracy_score":0}`,
			LineagePath:      `["initial"]`,
			AdmittedAt:       "2026-04-05T00:00:00Z",
		},
		Decision: ArchiveDecision{
			DecisionID:       "decision_seed_initial",
			RunID:            "run_seed_initial",
			CandidateAgentID: "initial",
			Decision:         "admit",
			Reason:           "Initial seed archive entry.",
			PolicyVersion:    "seed-v1",
			DecidedAt:        "2026-04-05T00:00:00Z",
		},
	}

	if err := store.SeedAgent(context.Background(), fixture); err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	agentCount, err := store.CountTable(context.Background(), "agent_specs")
	if err != nil {
		t.Fatalf("count agent_specs: %v", err)
	}
	if agentCount != 1 {
		t.Fatalf("expected 1 agent spec, got %d", agentCount)
	}

	entryCount, err := store.CountTable(context.Background(), "archive_entries")
	if err != nil {
		t.Fatalf("count archive_entries: %v", err)
	}
	if entryCount != 1 {
		t.Fatalf("expected 1 archive entry, got %d", entryCount)
	}

	runlogPath := filepath.Join(tempDir, "runlog.jsonl")
	writer, err := runlog.NewWriter(runlogPath)
	if err != nil {
		t.Fatalf("new runlog writer: %v", err)
	}
	if err := writer.Append(runlog.Record{
		RunID: "run_seed_initial",
		Kind:  "seed_initialized",
		Payload: map[string]any{
			"agent_id": "initial",
		},
	}); err != nil {
		t.Fatalf("append runlog record: %v", err)
	}

	records, err := runlog.FindByRunID(runlogPath, "run_seed_initial")
	if err != nil {
		t.Fatalf("find runlog records: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 runlog record, got %d", len(records))
	}
}

func TestLoadSeedFixtureResolvesRelativeArtifactPaths(t *testing.T) {
	t.Parallel()

	fixture, err := LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}

	if filepath.Base(fixture.Agent.PromptBundleRef) != "reference.json" {
		t.Fatalf("expected prompt bundle ref to resolve to reference.json, got %q", fixture.Agent.PromptBundleRef)
	}
	if filepath.Base(fixture.Agent.WorkspaceManifestRef) != "workspace_manifest.json" {
		t.Fatalf("expected workspace manifest ref to resolve, got %q", fixture.Agent.WorkspaceManifestRef)
	}
}

func TestRecordEvaluationPersistsArtifactsAndUpdatesRunStatus(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	store, err := Open(filepath.Join(tempDir, "archive.db"))
	if err != nil {
		t.Fatalf("open archive store: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Fatalf("close archive store: %v", err)
		}
	}()

	fixture, err := LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	if err := store.SeedAgent(context.Background(), fixture); err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	proposal := MutationProposal{
		ProposalID:               "proposal_eval_test",
		ParentAgentID:            "initial",
		TargetSurfacesJSON:       `["workspace"]`,
		ProblemDescription:       "Improve tests",
		ImplementationSuggestion: "Add more assertions",
		ExpectedBenefit:          "Better reliability",
		Rationale:                "seed rationale",
		PromptHash:               "prompt-hash",
		ProviderResponseHash:     "response-hash",
		ProposalTextRef:          filepath.Join(tempDir, "proposal.json"),
		CreatedAt:                "2026-04-05T00:00:00Z",
	}
	candidate := AgentSnapshot{
		AgentID:               "agent_eval_test",
		ParentAgentID:         "initial",
		Generation:            1,
		PromptBundleRef:       fixture.Agent.PromptBundleRef,
		ToolBundleRef:         fixture.Agent.ToolBundleRef,
		WorkspaceManifestRef:  fixture.Agent.WorkspaceManifestRef,
		PolicyConfigRef:       fixture.Agent.PolicyConfigRef,
		CreatedFromProposalID: proposal.ProposalID,
		CreatedAt:             "2026-04-05T00:00:01Z",
	}
	run := CandidateRun{
		RunID:             "run_eval_test",
		ProposalID:        proposal.ProposalID,
		ParentAgentID:     "initial",
		CandidateAgentID:  candidate.AgentID,
		SandboxSpecRef:    "default",
		BenchmarkSuiteRef: "swebench-small",
		Status:            "materialized",
		StartedAt:         "2026-04-05T00:00:01Z",
		CompletedAt:       "2026-04-05T00:00:01Z",
	}
	edge := LineageEdge{
		EdgeID:           "edge_eval_test",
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

	manifest := ArtifactManifest{
		ArtifactManifestID:    "artifact_eval_test",
		RunID:                 run.RunID,
		RootPath:              filepath.Join(tempDir, "artifacts"),
		PromptInputPath:       filepath.Join(tempDir, "prompt_input.json"),
		PromptOutputPath:      filepath.Join(tempDir, "prompt_output.json"),
		WorkspaceSnapshotPath: filepath.Join(tempDir, "snapshot"),
		PatchBundlePath:       filepath.Join(tempDir, "patch.json"),
		StdoutPath:            filepath.Join(tempDir, "stdout.log"),
		StderrPath:            filepath.Join(tempDir, "stderr.log"),
		BenchmarkReportPath:   filepath.Join(tempDir, "report.json"),
		MetadataPath:          filepath.Join(tempDir, "metadata.json"),
		CreatedAt:             "2026-04-05T00:00:02Z",
	}
	evaluation := EvaluationResult{
		EvaluationID:       "evaluation_eval_test",
		RunID:              run.RunID,
		CandidateAgentID:   candidate.AgentID,
		BenchmarkScore:     1.0,
		BenchmarkBreakdown: `{"suite_name":"swebench-small","task_count":1,"resolved_count":1}`,
		SafetyPassed:       true,
		NoveltyScore:       0.0,
		ArtifactManifestID: manifest.ArtifactManifestID,
		CompletedAt:        "2026-04-05T00:00:02Z",
	}
	if err := store.RecordEvaluation(context.Background(), run.RunID, manifest, evaluation, "evaluated"); err != nil {
		t.Fatalf("record evaluation: %v", err)
	}

	checkTableCount(t, store, "artifact_manifests", 1)
	checkTableCount(t, store, "evaluation_results", 1)

	recordedRun, err := store.GetCandidateRun(context.Background(), run.RunID)
	if err != nil {
		t.Fatalf("get candidate run: %v", err)
	}
	if recordedRun.Status != "evaluated" {
		t.Fatalf("expected evaluated run status, got %q", recordedRun.Status)
	}
}

func TestRecordSelectionAndArchiveOutcomePersistDecisionAndAdmission(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	store, err := Open(filepath.Join(tempDir, "archive.db"))
	if err != nil {
		t.Fatalf("open archive store: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Fatalf("close archive store: %v", err)
		}
	}()

	fixture, err := LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	if err := store.SeedAgent(context.Background(), fixture); err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	proposal := MutationProposal{
		ProposalID:               "proposal_archive_test",
		ParentAgentID:            "initial",
		TargetSurfacesJSON:       `["workspace"]`,
		ProblemDescription:       "Improve tests",
		ImplementationSuggestion: "Add more assertions",
		ExpectedBenefit:          "Better reliability",
		Rationale:                "seed rationale",
		PromptHash:               "prompt-hash",
		ProviderResponseHash:     "response-hash",
		ProposalTextRef:          filepath.Join(tempDir, "proposal.json"),
		CreatedAt:                "2026-04-05T00:00:00Z",
	}
	candidate := AgentSnapshot{
		AgentID:               "agent_archive_test",
		ParentAgentID:         "initial",
		Generation:            1,
		PromptBundleRef:       fixture.Agent.PromptBundleRef,
		ToolBundleRef:         fixture.Agent.ToolBundleRef,
		WorkspaceManifestRef:  fixture.Agent.WorkspaceManifestRef,
		PolicyConfigRef:       fixture.Agent.PolicyConfigRef,
		CreatedFromProposalID: proposal.ProposalID,
		CreatedAt:             "2026-04-05T00:00:01Z",
	}
	run := CandidateRun{
		RunID:             "run_archive_test",
		ProposalID:        proposal.ProposalID,
		ParentAgentID:     "initial",
		CandidateAgentID:  candidate.AgentID,
		SandboxSpecRef:    "default",
		BenchmarkSuiteRef: "swebench-small",
		Status:            "materialized",
		StartedAt:         "2026-04-05T00:00:01Z",
		CompletedAt:       "2026-04-05T00:00:01Z",
	}
	edge := LineageEdge{
		EdgeID:           "edge_archive_test",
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

	manifest := ArtifactManifest{
		ArtifactManifestID:    "artifact_archive_test",
		RunID:                 run.RunID,
		RootPath:              filepath.Join(tempDir, "artifacts"),
		PromptInputPath:       filepath.Join(tempDir, "prompt_input.json"),
		PromptOutputPath:      filepath.Join(tempDir, "prompt_output.json"),
		WorkspaceSnapshotPath: filepath.Join(tempDir, "snapshot"),
		PatchBundlePath:       filepath.Join(tempDir, "patch.json"),
		StdoutPath:            filepath.Join(tempDir, "stdout.log"),
		StderrPath:            filepath.Join(tempDir, "stderr.log"),
		BenchmarkReportPath:   filepath.Join(tempDir, "report.json"),
		MetadataPath:          filepath.Join(tempDir, "metadata.json"),
		CreatedAt:             "2026-04-05T00:00:02Z",
	}
	evaluation := EvaluationResult{
		EvaluationID:       "evaluation_archive_test",
		RunID:              run.RunID,
		CandidateAgentID:   candidate.AgentID,
		BenchmarkScore:     1.0,
		BenchmarkBreakdown: `{"suite_name":"swebench-small","task_count":1,"resolved_count":1}`,
		SafetyPassed:       true,
		NoveltyScore:       0.0,
		ArtifactManifestID: manifest.ArtifactManifestID,
		CompletedAt:        "2026-04-05T00:00:02Z",
	}
	if err := store.RecordEvaluation(context.Background(), run.RunID, manifest, evaluation, "evaluated"); err != nil {
		t.Fatalf("record evaluation: %v", err)
	}

	if err := store.RecordSelection(context.Background(), SelectionRecord{
		SelectionID:        "selection_archive_test",
		SelectedAgentID:    "initial",
		ArchiveEntryID:     fixture.ArchiveEntry.ArchiveEntryID,
		SelectionPolicy:    "weight_quality_recency_v1",
		SelectionScoreJSON: `{"selection_weight":1}`,
		RunGroupID:         "group_archive_test",
		SelectedAt:         "2026-04-05T00:00:03Z",
	}); err != nil {
		t.Fatalf("record selection: %v", err)
	}

	entry := &ArchiveEntry{
		ArchiveEntryID:   "archive_archive_test",
		AgentID:          candidate.AgentID,
		EvaluationID:     evaluation.EvaluationID,
		QualityScore:     1.0,
		NoveltyScore:     0.4,
		SelectionWeight:  2.25,
		BenchmarkSummary: evaluation.BenchmarkBreakdown,
		LineagePath:      `["initial","agent_archive_test"]`,
		AdmittedAt:       "2026-04-05T00:00:03Z",
	}
	decision := ArchiveDecision{
		DecisionID:       "decision_archive_test",
		RunID:            run.RunID,
		CandidateAgentID: candidate.AgentID,
		Decision:         "admit",
		Reason:           "benchmark score improved",
		PolicyVersion:    "benchmark_gate_v1",
		DecidedAt:        "2026-04-05T00:00:03Z",
	}
	if err := store.RecordArchiveOutcome(context.Background(), run.RunID, decision, entry, "admitted", 0.4); err != nil {
		t.Fatalf("record archive outcome: %v", err)
	}

	checkTableCount(t, store, "selection_records", 1)
	checkTableCount(t, store, "archive_decisions", 2)
	checkTableCount(t, store, "archive_entries", 2)

	recordedRun, err := store.GetCandidateRun(context.Background(), run.RunID)
	if err != nil {
		t.Fatalf("get candidate run: %v", err)
	}
	if recordedRun.Status != "admitted" {
		t.Fatalf("expected admitted run status, got %q", recordedRun.Status)
	}

	recordedEval, err := store.GetEvaluationResultByRunID(context.Background(), run.RunID)
	if err != nil {
		t.Fatalf("get evaluation result: %v", err)
	}
	if recordedEval.NoveltyScore != 0.4 {
		t.Fatalf("expected evaluation novelty score 0.4, got %v", recordedEval.NoveltyScore)
	}
}

func checkTableCount(t *testing.T, store *Store, table string, expected int) {
	t.Helper()
	count, err := store.CountTable(context.Background(), table)
	if err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if count != expected {
		t.Fatalf("expected %d rows in %s, got %d", expected, table, count)
	}
}
