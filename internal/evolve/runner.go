package evolve

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/archive"
	"github.com/LynnColeArt/darwin-go-del/internal/benchmark"
	"github.com/LynnColeArt/darwin-go-del/internal/mutate"
	"github.com/LynnColeArt/darwin-go-del/internal/provider"
	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
	"github.com/LynnColeArt/darwin-go-del/internal/selection"
)

type Services struct {
	Store     *archive.Store
	Provider  provider.Client
	Benchmark benchmark.Runner
}

type EvaluationRequest struct {
	RunID             string
	CandidateAgentID  string
	Snapshot          agent.SnapshotManifest
	ArtifactDir       string
	BenchmarkSuite    string
	BenchmarkCommands []string
	SandboxSpec       sandbox.Spec
}

type EvaluationArtifacts struct {
	Report     benchmark.Report         `json:"report"`
	Manifest   archive.ArtifactManifest `json:"manifest"`
	Evaluation archive.EvaluationResult `json:"evaluation"`
}

type IterationRequest struct {
	RunID               string
	RunGroupID          string
	ArtifactDir         string
	Goal                string
	RecentFailures      []string
	ConstraintSummaries []string
	Model               string
	CodingModel         string
	CodingMaxSteps      int
	ProviderTimeout     time.Duration
	SandboxSpec         sandbox.Spec
	BenchmarkSuite      string
	BenchmarkCommands   []string
}

type IterationResult struct {
	Selection  selection.ParentSelection `json:"selection"`
	Mutation   mutate.Result             `json:"mutation"`
	Evaluation EvaluationArtifacts       `json:"evaluation"`
	Admission  selection.AdmissionResult `json:"admission"`
}

func RunOnce(ctx context.Context, services Services, req IterationRequest) (IterationResult, error) {
	if services.Store == nil {
		return IterationResult{}, fmt.Errorf("archive store is required")
	}
	if services.Provider == nil {
		return IterationResult{}, fmt.Errorf("provider client is required")
	}
	if services.Benchmark == nil {
		return IterationResult{}, fmt.Errorf("benchmark runner is required")
	}
	if req.RunID == "" {
		return IterationResult{}, fmt.Errorf("run id is required")
	}
	if req.ArtifactDir == "" {
		return IterationResult{}, fmt.Errorf("artifact dir is required")
	}
	if req.BenchmarkSuite == "" {
		return IterationResult{}, fmt.Errorf("benchmark suite is required")
	}
	if len(req.BenchmarkCommands) == 0 {
		return IterationResult{}, fmt.Errorf("benchmark commands are required")
	}

	entries, err := services.Store.ListArchiveEntries(ctx)
	if err != nil {
		return IterationResult{}, fmt.Errorf("list archive entries: %w", err)
	}
	selectedAt := time.Now().UTC()
	selectedParent, err := selection.SelectParent(entries, "selection_"+req.RunID, req.RunGroupID, selectedAt)
	if err != nil {
		return IterationResult{}, fmt.Errorf("select parent: %w", err)
	}
	if err := services.Store.RecordSelection(ctx, selectedParent.Record); err != nil {
		return IterationResult{}, fmt.Errorf("record selection: %w", err)
	}

	mutation, err := mutate.ProposeAndMaterialize(ctx, services.Store, services.Provider, req.ArtifactDir, mutate.Request{
		RunID:               req.RunID,
		ParentAgentID:       selectedParent.Entry.AgentID,
		Goal:                req.Goal,
		RecentFailures:      req.RecentFailures,
		ConstraintSummaries: req.ConstraintSummaries,
		Model:               req.Model,
		CodingModel:         req.CodingModel,
		CodingMaxSteps:      req.CodingMaxSteps,
		Timeout:             req.ProviderTimeout,
		BenchmarkSuiteRef:   req.BenchmarkSuite,
		SandboxSpecRef:      "default",
		SandboxSpec:         req.SandboxSpec,
	})
	if err != nil {
		return IterationResult{}, fmt.Errorf("propose candidate: %w", err)
	}

	evaluation, err := EvaluateCandidate(ctx, services.Store, services.Benchmark, EvaluationRequest{
		RunID:             req.RunID,
		CandidateAgentID:  mutation.CandidateRun.CandidateAgentID,
		Snapshot:          mutation.Snapshot,
		ArtifactDir:       req.ArtifactDir,
		BenchmarkSuite:    req.BenchmarkSuite,
		BenchmarkCommands: req.BenchmarkCommands,
		SandboxSpec:       req.SandboxSpec,
	})
	if err != nil {
		return IterationResult{}, fmt.Errorf("evaluate candidate: %w", err)
	}

	admission, err := selection.DecideAdmission(
		selectedParent.Entry,
		mutation.CandidateRun,
		evaluation.Evaluation,
		mutation.Proposal,
		time.Now().UTC(),
	)
	if err != nil {
		return IterationResult{}, fmt.Errorf("decide archive admission: %w", err)
	}
	if err := services.Store.RecordArchiveOutcome(
		ctx,
		req.RunID,
		admission.Decision,
		admission.ArchiveEntry,
		admission.RunStatus,
		admission.NoveltyScore,
	); err != nil {
		return IterationResult{}, fmt.Errorf("record archive outcome: %w", err)
	}

	return IterationResult{
		Selection:  selectedParent,
		Mutation:   mutation,
		Evaluation: evaluation,
		Admission:  admission,
	}, nil
}

func EvaluateCandidate(
	ctx context.Context,
	store *archive.Store,
	runner benchmark.Runner,
	req EvaluationRequest,
) (EvaluationArtifacts, error) {
	if store == nil {
		return EvaluationArtifacts{}, fmt.Errorf("archive store is required")
	}
	if runner == nil {
		return EvaluationArtifacts{}, fmt.Errorf("benchmark runner is required")
	}
	if req.RunID == "" {
		return EvaluationArtifacts{}, fmt.Errorf("run id is required")
	}
	if req.CandidateAgentID == "" {
		return EvaluationArtifacts{}, fmt.Errorf("candidate agent id is required")
	}
	if req.ArtifactDir == "" {
		return EvaluationArtifacts{}, fmt.Errorf("artifact dir is required")
	}

	report, err := runner.Evaluate(ctx, benchmark.Request{
		RunID:         req.RunID,
		SuiteName:     req.BenchmarkSuite,
		WorkspacePath: req.Snapshot.CandidateWorkspace,
		ArtifactDir:   req.ArtifactDir,
		SnapshotRoot:  req.Snapshot.SnapshotRoot,
		SandboxSpec:   req.SandboxSpec,
		Tasks:         buildBenchmarkTasks(req.BenchmarkCommands),
	})
	if err != nil {
		return EvaluationArtifacts{}, err
	}

	completedAt := time.Now().UTC().Format(time.RFC3339)
	patchBundlePath := filepath.Join(req.ArtifactDir, "runs", req.RunID, "proposal", "mutation_proposal.json")
	diffArtifactPath := filepath.Join(req.ArtifactDir, "runs", req.RunID, "proposal", "mutation.diff")
	if _, err := os.Stat(diffArtifactPath); err == nil {
		patchBundlePath = diffArtifactPath
	}
	manifest := archive.ArtifactManifest{
		ArtifactManifestID:    "artifact_" + req.RunID,
		RunID:                 req.RunID,
		RootPath:              filepath.Dir(report.ReportPath),
		PromptInputPath:       filepath.Join(req.ArtifactDir, "runs", req.RunID, "proposal", "prompt_input.json"),
		PromptOutputPath:      filepath.Join(req.ArtifactDir, "runs", req.RunID, "proposal", "provider_response.json"),
		WorkspaceSnapshotPath: req.Snapshot.SnapshotRoot,
		PatchBundlePath:       patchBundlePath,
		StdoutPath:            report.StdoutPath,
		StderrPath:            report.StderrPath,
		BenchmarkReportPath:   report.ReportPath,
		MetadataPath:          report.MetadataPath,
		CreatedAt:             completedAt,
	}
	report.Summary.ArtifactRef = manifest.ArtifactManifestID
	if err := writeJSON(report.ReportPath, report); err != nil {
		return EvaluationArtifacts{}, err
	}

	breakdownBytes, err := json.Marshal(report.Summary)
	if err != nil {
		return EvaluationArtifacts{}, err
	}
	evaluation := archive.EvaluationResult{
		EvaluationID:       "evaluation_" + req.RunID,
		RunID:              req.RunID,
		CandidateAgentID:   req.CandidateAgentID,
		BenchmarkScore:     report.Summary.AccuracyScore,
		BenchmarkBreakdown: string(breakdownBytes),
		SafetyPassed:       !anyTaskTimedOut(report.TaskResults),
		NoveltyScore:       0,
		ArtifactManifestID: manifest.ArtifactManifestID,
		CompletedAt:        completedAt,
	}
	if err := store.RecordEvaluation(ctx, req.RunID, manifest, evaluation, "evaluated"); err != nil {
		return EvaluationArtifacts{}, err
	}

	return EvaluationArtifacts{
		Report:     report,
		Manifest:   manifest,
		Evaluation: evaluation,
	}, nil
}

func buildBenchmarkTasks(commands []string) []benchmark.TaskSpec {
	tasks := make([]benchmark.TaskSpec, 0, len(commands))
	for index, command := range commands {
		tasks = append(tasks, benchmark.TaskSpec{
			TaskID:  fmt.Sprintf("task-%02d", index+1),
			Command: command,
		})
	}
	return tasks
}

func anyTaskTimedOut(tasks []benchmark.TaskResult) bool {
	for _, task := range tasks {
		if task.TimedOut {
			return true
		}
	}
	return false
}

func writeJSON(path string, value any) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
