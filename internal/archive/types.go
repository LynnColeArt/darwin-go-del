package archive

type AgentSnapshot struct {
	AgentID               string `json:"agent_id"`
	ParentAgentID         string `json:"parent_agent_id"`
	Generation            int    `json:"generation"`
	PromptBundleRef       string `json:"prompt_bundle_ref"`
	ToolBundleRef         string `json:"tool_bundle_ref"`
	WorkspaceManifestRef  string `json:"workspace_manifest_ref"`
	PolicyConfigRef       string `json:"policy_config_ref"`
	CreatedFromProposalID string `json:"created_from_proposal_id"`
	CreatedAt             string `json:"created_at"`
}

type ArchiveEntry struct {
	ArchiveEntryID   string  `json:"archive_entry_id"`
	AgentID          string  `json:"agent_id"`
	EvaluationID     string  `json:"evaluation_id"`
	QualityScore     float64 `json:"quality_score"`
	NoveltyScore     float64 `json:"novelty_score"`
	SelectionWeight  float64 `json:"selection_weight"`
	BenchmarkSummary string  `json:"benchmark_summary_json"`
	LineagePath      string  `json:"lineage_path_json"`
	AdmittedAt       string  `json:"admitted_at"`
}

type MutationProposal struct {
	ProposalID               string `json:"proposal_id"`
	ParentAgentID            string `json:"parent_agent_id"`
	TargetSurfacesJSON       string `json:"target_surfaces_json"`
	ProblemDescription       string `json:"problem_description"`
	ImplementationSuggestion string `json:"implementation_suggestion"`
	ExpectedBenefit          string `json:"expected_benefit"`
	Rationale                string `json:"rationale"`
	PromptHash               string `json:"prompt_hash"`
	ProviderResponseHash     string `json:"provider_response_hash"`
	ProposalTextRef          string `json:"proposal_text_ref"`
	CreatedAt                string `json:"created_at"`
}

type CandidateRun struct {
	RunID             string `json:"run_id"`
	ProposalID        string `json:"proposal_id"`
	ParentAgentID     string `json:"parent_agent_id"`
	CandidateAgentID  string `json:"candidate_agent_id"`
	SandboxSpecRef    string `json:"sandbox_spec_ref"`
	BenchmarkSuiteRef string `json:"benchmark_suite_ref"`
	Status            string `json:"status"`
	StartedAt         string `json:"started_at"`
	CompletedAt       string `json:"completed_at"`
}

type EvaluationResult struct {
	EvaluationID       string  `json:"evaluation_id"`
	RunID              string  `json:"run_id"`
	CandidateAgentID   string  `json:"candidate_agent_id"`
	BenchmarkScore     float64 `json:"benchmark_score"`
	BenchmarkBreakdown string  `json:"benchmark_breakdown_json"`
	SafetyPassed       bool    `json:"safety_passed"`
	NoveltyScore       float64 `json:"novelty_score"`
	ArtifactManifestID string  `json:"artifact_manifest_id"`
	CompletedAt        string  `json:"completed_at"`
}

type ArtifactManifest struct {
	ArtifactManifestID    string `json:"artifact_manifest_id"`
	RunID                 string `json:"run_id"`
	RootPath              string `json:"root_path"`
	PromptInputPath       string `json:"prompt_input_path"`
	PromptOutputPath      string `json:"prompt_output_path"`
	WorkspaceSnapshotPath string `json:"workspace_snapshot_path"`
	PatchBundlePath       string `json:"patch_bundle_path"`
	StdoutPath            string `json:"stdout_path"`
	StderrPath            string `json:"stderr_path"`
	BenchmarkReportPath   string `json:"benchmark_report_path"`
	MetadataPath          string `json:"metadata_path"`
	CreatedAt             string `json:"created_at"`
}

type SelectionRecord struct {
	SelectionID        string `json:"selection_id"`
	SelectedAgentID    string `json:"selected_agent_id"`
	ArchiveEntryID     string `json:"archive_entry_id"`
	SelectionPolicy    string `json:"selection_policy"`
	SelectionScoreJSON string `json:"selection_score_json"`
	RunGroupID         string `json:"run_group_id"`
	SelectedAt         string `json:"selected_at"`
}

type LineageEdge struct {
	EdgeID           string `json:"edge_id"`
	ParentAgentID    string `json:"parent_agent_id"`
	ChildAgentID     string `json:"child_agent_id"`
	ProposalID       string `json:"proposal_id"`
	RunID            string `json:"run_id"`
	RelationshipType string `json:"relationship_type"`
	CreatedAt        string `json:"created_at"`
}

type ArchiveDecision struct {
	DecisionID       string `json:"decision_id"`
	RunID            string `json:"run_id"`
	CandidateAgentID string `json:"candidate_agent_id"`
	Decision         string `json:"decision"`
	Reason           string `json:"reason"`
	PolicyVersion    string `json:"policy_version"`
	DecidedAt        string `json:"decided_at"`
}

type SeedFixture struct {
	RunID        string          `json:"run_id"`
	Agent        AgentSnapshot   `json:"agent"`
	ArchiveEntry ArchiveEntry    `json:"archive_entry"`
	Decision     ArchiveDecision `json:"decision"`
}
