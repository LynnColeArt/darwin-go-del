package archive

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	store := &Store{db: db}
	if err := store.ensureSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) ensureSchema() error {
	schema := `
CREATE TABLE IF NOT EXISTS agent_specs (
  agent_id TEXT PRIMARY KEY,
  parent_agent_id TEXT NOT NULL,
  generation INTEGER NOT NULL,
  prompt_bundle_ref TEXT NOT NULL,
  tool_bundle_ref TEXT NOT NULL,
  workspace_manifest_ref TEXT NOT NULL,
  policy_config_ref TEXT NOT NULL,
  created_from_proposal_id TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS mutation_proposals (
  proposal_id TEXT PRIMARY KEY,
  parent_agent_id TEXT NOT NULL,
  target_surfaces_json TEXT NOT NULL,
  problem_description TEXT NOT NULL,
  implementation_suggestion TEXT NOT NULL,
  expected_benefit TEXT NOT NULL,
  rationale TEXT NOT NULL,
  prompt_hash TEXT NOT NULL,
  provider_response_hash TEXT NOT NULL,
  proposal_text_ref TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS candidate_runs (
  run_id TEXT PRIMARY KEY,
  proposal_id TEXT NOT NULL,
  parent_agent_id TEXT NOT NULL,
  candidate_agent_id TEXT NOT NULL,
  sandbox_spec_ref TEXT NOT NULL,
  benchmark_suite_ref TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TEXT NOT NULL,
  completed_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS evaluation_results (
  evaluation_id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  candidate_agent_id TEXT NOT NULL,
  benchmark_score REAL NOT NULL,
  benchmark_breakdown_json TEXT NOT NULL,
  safety_passed INTEGER NOT NULL,
  novelty_score REAL NOT NULL,
  artifact_manifest_id TEXT NOT NULL,
  completed_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS artifact_manifests (
  artifact_manifest_id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  root_path TEXT NOT NULL,
  prompt_input_path TEXT NOT NULL,
  prompt_output_path TEXT NOT NULL,
  workspace_snapshot_path TEXT NOT NULL,
  patch_bundle_path TEXT NOT NULL,
  stdout_path TEXT NOT NULL,
  stderr_path TEXT NOT NULL,
  benchmark_report_path TEXT NOT NULL,
  metadata_path TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS selection_records (
  selection_id TEXT PRIMARY KEY,
  selected_agent_id TEXT NOT NULL,
  archive_entry_id TEXT NOT NULL,
  selection_policy TEXT NOT NULL,
  selection_score_json TEXT NOT NULL,
  run_group_id TEXT NOT NULL,
  selected_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS lineage_edges (
  edge_id TEXT PRIMARY KEY,
  parent_agent_id TEXT NOT NULL,
  child_agent_id TEXT NOT NULL,
  proposal_id TEXT NOT NULL,
  run_id TEXT NOT NULL,
  relationship_type TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS archive_decisions (
  decision_id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  candidate_agent_id TEXT NOT NULL,
  decision TEXT NOT NULL,
  reason TEXT NOT NULL,
  policy_version TEXT NOT NULL,
  decided_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS archive_entries (
  archive_entry_id TEXT PRIMARY KEY,
  agent_id TEXT NOT NULL,
  evaluation_id TEXT NOT NULL,
  quality_score REAL NOT NULL,
  novelty_score REAL NOT NULL,
  selection_weight REAL NOT NULL,
  benchmark_summary_json TEXT NOT NULL,
  lineage_path_json TEXT NOT NULL,
  admitted_at TEXT NOT NULL
);
`
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) SeedAgent(ctx context.Context, fixture SeedFixture) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
INSERT INTO agent_specs (
  agent_id, parent_agent_id, generation, prompt_bundle_ref, tool_bundle_ref,
  workspace_manifest_ref, policy_config_ref, created_from_proposal_id, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(agent_id) DO NOTHING
`,
		fixture.Agent.AgentID,
		fixture.Agent.ParentAgentID,
		fixture.Agent.Generation,
		fixture.Agent.PromptBundleRef,
		fixture.Agent.ToolBundleRef,
		fixture.Agent.WorkspaceManifestRef,
		fixture.Agent.PolicyConfigRef,
		fixture.Agent.CreatedFromProposalID,
		fixture.Agent.CreatedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO candidate_runs (
  run_id, proposal_id, parent_agent_id, candidate_agent_id,
  sandbox_spec_ref, benchmark_suite_ref, status, started_at, completed_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(run_id) DO NOTHING
`,
		fixture.RunID,
		"",
		fixture.Agent.ParentAgentID,
		fixture.Agent.AgentID,
		"seed",
		"seed",
		"admitted",
		fixture.Agent.CreatedAt,
		fixture.Decision.DecidedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO archive_decisions (
  decision_id, run_id, candidate_agent_id, decision, reason, policy_version, decided_at
) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(decision_id) DO NOTHING
`,
		fixture.Decision.DecisionID,
		fixture.Decision.RunID,
		fixture.Decision.CandidateAgentID,
		fixture.Decision.Decision,
		fixture.Decision.Reason,
		fixture.Decision.PolicyVersion,
		fixture.Decision.DecidedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO archive_entries (
  archive_entry_id, agent_id, evaluation_id, quality_score, novelty_score,
  selection_weight, benchmark_summary_json, lineage_path_json, admitted_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(archive_entry_id) DO NOTHING
`,
		fixture.ArchiveEntry.ArchiveEntryID,
		fixture.ArchiveEntry.AgentID,
		fixture.ArchiveEntry.EvaluationID,
		fixture.ArchiveEntry.QualityScore,
		fixture.ArchiveEntry.NoveltyScore,
		fixture.ArchiveEntry.SelectionWeight,
		fixture.ArchiveEntry.BenchmarkSummary,
		fixture.ArchiveEntry.LineagePath,
		fixture.ArchiveEntry.AdmittedAt,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) ListArchiveEntries(ctx context.Context) ([]ArchiveEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT archive_entry_id, agent_id, evaluation_id, quality_score, novelty_score,
       selection_weight, benchmark_summary_json, lineage_path_json, admitted_at
FROM archive_entries
ORDER BY admitted_at ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []ArchiveEntry
	for rows.Next() {
		var entry ArchiveEntry
		if err := rows.Scan(
			&entry.ArchiveEntryID,
			&entry.AgentID,
			&entry.EvaluationID,
			&entry.QualityScore,
			&entry.NoveltyScore,
			&entry.SelectionWeight,
			&entry.BenchmarkSummary,
			&entry.LineagePath,
			&entry.AdmittedAt,
		); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (s *Store) GetArchiveEntryByAgentID(ctx context.Context, agentID string) (ArchiveEntry, error) {
	var entry ArchiveEntry
	err := s.db.QueryRowContext(ctx, `
SELECT archive_entry_id, agent_id, evaluation_id, quality_score, novelty_score,
       selection_weight, benchmark_summary_json, lineage_path_json, admitted_at
FROM archive_entries
WHERE agent_id = ?
ORDER BY admitted_at DESC
LIMIT 1
`, agentID).Scan(
		&entry.ArchiveEntryID,
		&entry.AgentID,
		&entry.EvaluationID,
		&entry.QualityScore,
		&entry.NoveltyScore,
		&entry.SelectionWeight,
		&entry.BenchmarkSummary,
		&entry.LineagePath,
		&entry.AdmittedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ArchiveEntry{}, fmt.Errorf("archive entry for agent %q not found", agentID)
		}
		return ArchiveEntry{}, err
	}
	return entry, nil
}

func (s *Store) GetAgentSnapshot(ctx context.Context, agentID string) (AgentSnapshot, error) {
	var snapshot AgentSnapshot
	err := s.db.QueryRowContext(ctx, `
SELECT agent_id, parent_agent_id, generation, prompt_bundle_ref, tool_bundle_ref,
       workspace_manifest_ref, policy_config_ref, created_from_proposal_id, created_at
FROM agent_specs
WHERE agent_id = ?
`, agentID).Scan(
		&snapshot.AgentID,
		&snapshot.ParentAgentID,
		&snapshot.Generation,
		&snapshot.PromptBundleRef,
		&snapshot.ToolBundleRef,
		&snapshot.WorkspaceManifestRef,
		&snapshot.PolicyConfigRef,
		&snapshot.CreatedFromProposalID,
		&snapshot.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AgentSnapshot{}, fmt.Errorf("agent %q not found", agentID)
		}
		return AgentSnapshot{}, err
	}
	return snapshot, nil
}

func (s *Store) GetCandidateRun(ctx context.Context, runID string) (CandidateRun, error) {
	var run CandidateRun
	err := s.db.QueryRowContext(ctx, `
SELECT run_id, proposal_id, parent_agent_id, candidate_agent_id,
       sandbox_spec_ref, benchmark_suite_ref, status, started_at, completed_at
FROM candidate_runs
WHERE run_id = ?
`, runID).Scan(
		&run.RunID,
		&run.ProposalID,
		&run.ParentAgentID,
		&run.CandidateAgentID,
		&run.SandboxSpecRef,
		&run.BenchmarkSuiteRef,
		&run.Status,
		&run.StartedAt,
		&run.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CandidateRun{}, fmt.Errorf("candidate run %q not found", runID)
		}
		return CandidateRun{}, err
	}
	return run, nil
}

func (s *Store) GetMutationProposal(ctx context.Context, proposalID string) (MutationProposal, error) {
	var proposal MutationProposal
	err := s.db.QueryRowContext(ctx, `
SELECT proposal_id, parent_agent_id, target_surfaces_json, problem_description,
       implementation_suggestion, expected_benefit, rationale, prompt_hash,
       provider_response_hash, proposal_text_ref, created_at
FROM mutation_proposals
WHERE proposal_id = ?
`, proposalID).Scan(
		&proposal.ProposalID,
		&proposal.ParentAgentID,
		&proposal.TargetSurfacesJSON,
		&proposal.ProblemDescription,
		&proposal.ImplementationSuggestion,
		&proposal.ExpectedBenefit,
		&proposal.Rationale,
		&proposal.PromptHash,
		&proposal.ProviderResponseHash,
		&proposal.ProposalTextRef,
		&proposal.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MutationProposal{}, fmt.Errorf("mutation proposal %q not found", proposalID)
		}
		return MutationProposal{}, err
	}
	return proposal, nil
}

func (s *Store) GetEvaluationResultByRunID(ctx context.Context, runID string) (EvaluationResult, error) {
	var evaluation EvaluationResult
	var safetyPassed int
	err := s.db.QueryRowContext(ctx, `
SELECT evaluation_id, run_id, candidate_agent_id, benchmark_score, benchmark_breakdown_json,
       safety_passed, novelty_score, artifact_manifest_id, completed_at
FROM evaluation_results
WHERE run_id = ?
`, runID).Scan(
		&evaluation.EvaluationID,
		&evaluation.RunID,
		&evaluation.CandidateAgentID,
		&evaluation.BenchmarkScore,
		&evaluation.BenchmarkBreakdown,
		&safetyPassed,
		&evaluation.NoveltyScore,
		&evaluation.ArtifactManifestID,
		&evaluation.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EvaluationResult{}, fmt.Errorf("evaluation result for run %q not found", runID)
		}
		return EvaluationResult{}, err
	}
	evaluation.SafetyPassed = safetyPassed == 1
	return evaluation, nil
}

func (s *Store) RecordMutationCandidate(
	ctx context.Context,
	proposal MutationProposal,
	candidate AgentSnapshot,
	run CandidateRun,
	edge LineageEdge,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
INSERT INTO mutation_proposals (
  proposal_id, parent_agent_id, target_surfaces_json, problem_description,
  implementation_suggestion, expected_benefit, rationale, prompt_hash,
  provider_response_hash, proposal_text_ref, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		proposal.ProposalID,
		proposal.ParentAgentID,
		proposal.TargetSurfacesJSON,
		proposal.ProblemDescription,
		proposal.ImplementationSuggestion,
		proposal.ExpectedBenefit,
		proposal.Rationale,
		proposal.PromptHash,
		proposal.ProviderResponseHash,
		proposal.ProposalTextRef,
		proposal.CreatedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO agent_specs (
  agent_id, parent_agent_id, generation, prompt_bundle_ref, tool_bundle_ref,
  workspace_manifest_ref, policy_config_ref, created_from_proposal_id, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		candidate.AgentID,
		candidate.ParentAgentID,
		candidate.Generation,
		candidate.PromptBundleRef,
		candidate.ToolBundleRef,
		candidate.WorkspaceManifestRef,
		candidate.PolicyConfigRef,
		candidate.CreatedFromProposalID,
		candidate.CreatedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO candidate_runs (
  run_id, proposal_id, parent_agent_id, candidate_agent_id,
  sandbox_spec_ref, benchmark_suite_ref, status, started_at, completed_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		run.RunID,
		run.ProposalID,
		run.ParentAgentID,
		run.CandidateAgentID,
		run.SandboxSpecRef,
		run.BenchmarkSuiteRef,
		run.Status,
		run.StartedAt,
		run.CompletedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO lineage_edges (
  edge_id, parent_agent_id, child_agent_id, proposal_id, run_id, relationship_type, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?)
`,
		edge.EdgeID,
		edge.ParentAgentID,
		edge.ChildAgentID,
		edge.ProposalID,
		edge.RunID,
		edge.RelationshipType,
		edge.CreatedAt,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RecordSelection(ctx context.Context, record SelectionRecord) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO selection_records (
  selection_id, selected_agent_id, archive_entry_id, selection_policy,
  selection_score_json, run_group_id, selected_at
) VALUES (?, ?, ?, ?, ?, ?, ?)
`,
		record.SelectionID,
		record.SelectedAgentID,
		record.ArchiveEntryID,
		record.SelectionPolicy,
		record.SelectionScoreJSON,
		record.RunGroupID,
		record.SelectedAt,
	)
	return err
}

func (s *Store) RecordEvaluation(
	ctx context.Context,
	runID string,
	manifest ArtifactManifest,
	evaluation EvaluationResult,
	status string,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
INSERT INTO artifact_manifests (
  artifact_manifest_id, run_id, root_path, prompt_input_path, prompt_output_path,
  workspace_snapshot_path, patch_bundle_path, stdout_path, stderr_path,
  benchmark_report_path, metadata_path, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		manifest.ArtifactManifestID,
		manifest.RunID,
		manifest.RootPath,
		manifest.PromptInputPath,
		manifest.PromptOutputPath,
		manifest.WorkspaceSnapshotPath,
		manifest.PatchBundlePath,
		manifest.StdoutPath,
		manifest.StderrPath,
		manifest.BenchmarkReportPath,
		manifest.MetadataPath,
		manifest.CreatedAt,
	); err != nil {
		return err
	}

	safetyPassed := 0
	if evaluation.SafetyPassed {
		safetyPassed = 1
	}
	if _, err = tx.ExecContext(ctx, `
INSERT INTO evaluation_results (
  evaluation_id, run_id, candidate_agent_id, benchmark_score, benchmark_breakdown_json,
  safety_passed, novelty_score, artifact_manifest_id, completed_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
		evaluation.EvaluationID,
		evaluation.RunID,
		evaluation.CandidateAgentID,
		evaluation.BenchmarkScore,
		evaluation.BenchmarkBreakdown,
		safetyPassed,
		evaluation.NoveltyScore,
		evaluation.ArtifactManifestID,
		evaluation.CompletedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
UPDATE candidate_runs
SET status = ?, completed_at = ?
WHERE run_id = ?
`,
		status,
		evaluation.CompletedAt,
		runID,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RecordArchiveOutcome(
	ctx context.Context,
	runID string,
	decision ArchiveDecision,
	entry *ArchiveEntry,
	runStatus string,
	noveltyScore float64,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
INSERT INTO archive_decisions (
  decision_id, run_id, candidate_agent_id, decision, reason, policy_version, decided_at
) VALUES (?, ?, ?, ?, ?, ?, ?)
`,
		decision.DecisionID,
		decision.RunID,
		decision.CandidateAgentID,
		decision.Decision,
		decision.Reason,
		decision.PolicyVersion,
		decision.DecidedAt,
	); err != nil {
		return err
	}

	if _, err = tx.ExecContext(ctx, `
UPDATE evaluation_results
SET novelty_score = ?
WHERE run_id = ?
`,
		noveltyScore,
		runID,
	); err != nil {
		return err
	}

	if entry != nil {
		if _, err = tx.ExecContext(ctx, `
INSERT INTO archive_entries (
  archive_entry_id, agent_id, evaluation_id, quality_score, novelty_score,
  selection_weight, benchmark_summary_json, lineage_path_json, admitted_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
			entry.ArchiveEntryID,
			entry.AgentID,
			entry.EvaluationID,
			entry.QualityScore,
			entry.NoveltyScore,
			entry.SelectionWeight,
			entry.BenchmarkSummary,
			entry.LineagePath,
			entry.AdmittedAt,
		); err != nil {
			return err
		}
	}

	if _, err = tx.ExecContext(ctx, `
UPDATE candidate_runs
SET status = ?, completed_at = ?
WHERE run_id = ?
`,
		runStatus,
		decision.DecidedAt,
		runID,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) CountTable(ctx context.Context, table string) (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", table)
	var count int
	if err := s.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
