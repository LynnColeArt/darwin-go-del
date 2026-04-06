package benchmark

import "time"

type TaskSpec struct {
	TaskID  string `json:"task_id"`
	Command string `json:"command"`
}

type TaskResult struct {
	TaskID        string        `json:"task_id"`
	Command       string        `json:"command"`
	Resolved      bool          `json:"resolved"`
	ExitCode      int           `json:"exit_code"`
	TimedOut      bool          `json:"timed_out"`
	Duration      time.Duration `json:"duration"`
	StdoutPath    string        `json:"stdout_path,omitempty"`
	StderrPath    string        `json:"stderr_path,omitempty"`
	FailureReason string        `json:"failure_reason,omitempty"`
}

type Summary struct {
	SuiteName     string   `json:"suite_name"`
	TaskCount     int      `json:"task_count"`
	ResolvedCount int      `json:"resolved_count"`
	UnresolvedIDs []string `json:"unresolved_ids,omitempty"`
	ResolvedIDs   []string `json:"resolved_ids,omitempty"`
	EmptyPatchIDs []string `json:"empty_patch_ids,omitempty"`
	AccuracyScore float64  `json:"accuracy_score"`
	ArtifactRef   string   `json:"artifact_manifest_ref,omitempty"`
}

type Report struct {
	RunID        string       `json:"run_id"`
	SuiteName    string       `json:"suite_name"`
	StartedAt    time.Time    `json:"started_at"`
	CompletedAt  time.Time    `json:"completed_at"`
	TaskResults  []TaskResult `json:"task_results"`
	Summary      Summary      `json:"summary"`
	StdoutPath   string       `json:"stdout_path"`
	StderrPath   string       `json:"stderr_path"`
	ReportPath   string       `json:"report_path"`
	MetadataPath string       `json:"metadata_path"`
}
