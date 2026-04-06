package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/archive"
	"github.com/LynnColeArt/darwin-go-del/internal/benchmark"
	"github.com/LynnColeArt/darwin-go-del/internal/codingagent"
	"github.com/LynnColeArt/darwin-go-del/internal/config"
	"github.com/LynnColeArt/darwin-go-del/internal/evolve"
	"github.com/LynnColeArt/darwin-go-del/internal/mutate"
	"github.com/LynnColeArt/darwin-go-del/internal/provider"
	"github.com/LynnColeArt/darwin-go-del/internal/runlog"
	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
	toolruntime "github.com/LynnColeArt/darwin-go-del/internal/tools"
	"github.com/LynnColeArt/darwin-go-del/internal/workspace"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "dgm: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := runlog.NewLogger(os.Stderr)
	command := args[0]
	if err := logger.Info("command_started", map[string]any{"command": command}); err != nil {
		return err
	}

	var runErr error
	switch args[0] {
	case "seed":
		runErr = runSeed(cfg, logger, args[1:])
	case "replay":
		runErr = runReplay(cfg, logger, args[1:])
	case "archive":
		runErr = runArchive(cfg, logger, args[1:])
	case "provider-dry-run":
		runErr = runProviderDryRun(cfg, logger, args[1:])
	case "materialize":
		runErr = runMaterialize(cfg, logger, args[1:])
	case "propose-candidate":
		runErr = runProposeCandidate(cfg, logger, args[1:])
	case "evaluate-candidate":
		runErr = runEvaluateCandidate(cfg, logger, args[1:])
	case "coding-agent":
		runErr = runCodingAgent(cfg, logger, args[1:])
	case "evolve-once":
		runErr = runEvolve(cfg, logger, args[1:], true)
	case "evolve":
		runErr = runEvolve(cfg, logger, args[1:], false)
	case "help", "-h", "--help":
		printUsage()
		runErr = nil
	default:
		runErr = fmt.Errorf("unknown command %q", args[0])
	}

	if runErr != nil {
		_ = logger.Error("command_failed", map[string]any{
			"command": command,
			"error":   runErr.Error(),
		})
		return runErr
	}
	if err := logger.Info("command_completed", map[string]any{"command": command}); err != nil {
		return err
	}
	return nil
}

func runSeed(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	fixturePath := fs.String("fixture", cfg.Storage.SeedFixturePath, "path to seed fixture JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}

	store, err := archive.Open(cfg.Storage.ArchiveDBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	seedFixture, err := archive.LoadSeedFixture(*fixturePath)
	if err != nil {
		return err
	}

	if err := validateSeedFixture(seedFixture); err != nil {
		return err
	}

	if err := store.SeedAgent(context.Background(), seedFixture); err != nil {
		return err
	}

	writer, err := runlog.NewWriter(cfg.Storage.RunLogPath)
	if err != nil {
		return err
	}
	record := runlog.Record{
		RunID: seedFixture.RunID,
		Kind:  "seed_initialized",
		Payload: map[string]any{
			"agent_id":          seedFixture.Agent.AgentID,
			"archive_entry_id":  seedFixture.ArchiveEntry.ArchiveEntryID,
			"decision_id":       seedFixture.Decision.DecisionID,
			"seed_fixture_path": *fixturePath,
		},
	}
	if err := writer.Append(record); err != nil {
		return err
	}
	if err := logger.Info("seed_initialized", map[string]any{
		"run_id":           seedFixture.RunID,
		"agent_id":         seedFixture.Agent.AgentID,
		"archive_entry_id": seedFixture.ArchiveEntry.ArchiveEntryID,
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(seedFixture, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func runReplay(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("replay", flag.ContinueOnError)
	runID := fs.String("run-id", "", "run identifier to replay from the JSONL run log")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *runID == "" {
		return errors.New("replay requires --run-id")
	}

	records, err := runlog.FindByRunID(cfg.Storage.RunLogPath, *runID)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return fmt.Errorf("no runlog records found for run %q", *runID)
	}
	if err := logger.Info("run_replayed", map[string]any{
		"run_id":       *runID,
		"record_count": len(records),
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func runArchive(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("archive", flag.ContinueOnError)
	agentID := fs.String("agent-id", "", "optional agent identifier to inspect a single archive branch")
	if err := fs.Parse(args); err != nil {
		return err
	}

	store, err := archive.Open(cfg.Storage.ArchiveDBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	if *agentID != "" {
		entry, err := store.GetArchiveEntryByAgentID(context.Background(), *agentID)
		if err != nil {
			return err
		}
		if err := logger.Info("archive_branch_inspected", map[string]any{
			"agent_id": *agentID,
		}); err != nil {
			return err
		}

		output, err := json.MarshalIndent(entry, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(output))
		return nil
	}

	entries, err := store.ListArchiveEntries(context.Background())
	if err != nil {
		return err
	}
	if err := logger.Info("archive_listed", map[string]any{
		"entry_count": len(entries),
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func printUsage() {
	fmt.Println(`dgm commands:
  dgm seed [--fixture fixtures/seed/agent.json]
  dgm replay --run-id <run_id>
  dgm archive [--agent-id <agent_id>]
  dgm materialize --agent-id <agent_id> [--run-id run_...]
  dgm propose-candidate --parent-agent-id <agent_id> [--goal "..."] [--coding-model model-name]
  dgm evaluate-candidate --run-id <run_id>
  dgm coding-agent --run-id <run_id> --problem-statement "..."
  dgm evolve-once [--goal "..."]
  dgm evolve [--iterations N] [--goal "..."]
  dgm provider-dry-run [--prompt "ping"] [--model model-name]`)
}

func validateSeedFixture(fixture archive.SeedFixture) error {
	if _, err := agent.LoadPromptBundle(fixture.Agent.PromptBundleRef); err != nil {
		return fmt.Errorf("load prompt bundle: %w", err)
	}
	if _, err := agent.LoadToolBundle(fixture.Agent.ToolBundleRef); err != nil {
		return fmt.Errorf("load tool bundle: %w", err)
	}
	if _, err := workspace.LoadManifest(fixture.Agent.WorkspaceManifestRef); err != nil {
		return fmt.Errorf("load workspace manifest: %w", err)
	}
	if _, err := config.LoadPolicyFixture(fixture.Agent.PolicyConfigRef); err != nil {
		return fmt.Errorf("load policy config: %w", err)
	}
	return nil
}

func runProviderDryRun(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("provider-dry-run", flag.ContinueOnError)
	prompt := fs.String("prompt", "Reply with a short readiness confirmation.", "user prompt to send to the provider")
	model := fs.String("model", cfg.Provider.DefaultModel, "model name override")
	timeoutSeconds := fs.Int("timeout-seconds", cfg.Provider.TimeoutSeconds, "request timeout in seconds")
	if err := fs.Parse(args); err != nil {
		return err
	}

	client := newProviderClient(cfg)

	response, err := client.GenerateText(context.Background(), provider.TextRequest{
		SystemPrompt: "You are a local Darwin Go-Del provider connectivity check. Respond briefly.",
		Messages: []provider.Message{
			{Role: "user", Content: *prompt},
		},
		Model:   *model,
		Timeout: time.Duration(*timeoutSeconds) * time.Second,
	})
	if err != nil {
		return err
	}

	if err := logger.Info("provider_dry_run_completed", map[string]any{
		"model":             response.Model,
		"finish_reason":     response.FinishReason,
		"raw_request_hash":  response.RawRequestHash,
		"raw_response_hash": response.RawResponseHash,
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func runMaterialize(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("materialize", flag.ContinueOnError)
	agentID := fs.String("agent-id", "initial", "agent identifier to materialize")
	runID := fs.String("run-id", "", "run identifier for the materialized candidate workspace")
	if err := fs.Parse(args); err != nil {
		return err
	}

	resolvedRunID := *runID
	if resolvedRunID == "" {
		resolvedRunID = buildRunID("run_materialize")
	}

	store, err := archive.Open(cfg.Storage.ArchiveDBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	snapshot, err := store.GetAgentSnapshot(context.Background(), *agentID)
	if err != nil {
		return err
	}

	materialized, err := agent.MaterializeParent(agent.MaterializeRequest{
		RunID:       resolvedRunID,
		Agent:       snapshot,
		ArtifactDir: cfg.Storage.ArtifactDir,
	})
	if err != nil {
		return err
	}

	writer, err := runlog.NewWriter(cfg.Storage.RunLogPath)
	if err != nil {
		return err
	}
	if err := writer.Append(runlog.Record{
		RunID: resolvedRunID,
		Kind:  "candidate_materialized",
		Payload: map[string]any{
			"agent_id":                snapshot.AgentID,
			"snapshot_manifest_path":  filepath.Join(materialized.SnapshotRoot, "snapshot_manifest.json"),
			"candidate_workspace_dir": materialized.CandidateWorkspace,
		},
	}); err != nil {
		return err
	}
	if err := logger.Info("candidate_materialized", map[string]any{
		"run_id":              resolvedRunID,
		"agent_id":            snapshot.AgentID,
		"candidate_workspace": materialized.CandidateWorkspace,
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(materialized, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func runProposeCandidate(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("propose-candidate", flag.ContinueOnError)
	parentAgentID := fs.String("parent-agent-id", "initial", "archive-admitted parent agent identifier")
	runID := fs.String("run-id", "", "run identifier for the proposed candidate")
	goal := fs.String("goal", "Improve general coding performance while preserving archive law and sandbox policy.", "mutation objective")
	recentFailures := fs.String("recent-failures", "", "comma-separated summaries of recent failures")
	constraints := fs.String("constraints", "Do not widen sandbox permissions.,Keep archive law unchanged.", "comma-separated hard constraints")
	model := fs.String("model", cfg.Provider.MutationModel, "mutation model override")
	codingModel := fs.String("coding-model", cfg.Provider.CodingModel, "coding model override for the tool-using mutation executor")
	codingMaxSteps := fs.Int("coding-max-steps", 8, "maximum tool-using coding steps for mutation execution")
	codingTestDescription := fs.String("coding-test-description", "", "optional execution guidance for the mutation coding agent")
	timeoutSeconds := fs.Int("timeout-seconds", cfg.Provider.TimeoutSeconds, "request timeout in seconds")
	if err := fs.Parse(args); err != nil {
		return err
	}

	resolvedRunID := *runID
	if resolvedRunID == "" {
		resolvedRunID = buildRunID("run_mutation")
	}

	store, err := archive.Open(cfg.Storage.ArchiveDBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	client := newProviderClient(cfg)

	result, err := mutate.ProposeAndMaterialize(context.Background(), store, client, cfg.Storage.ArtifactDir, mutate.Request{
		RunID:                 resolvedRunID,
		ParentAgentID:         *parentAgentID,
		Goal:                  *goal,
		RecentFailures:        splitCSV(*recentFailures),
		ConstraintSummaries:   splitCSV(*constraints),
		Model:                 *model,
		CodingModel:           *codingModel,
		CodingMaxSteps:        *codingMaxSteps,
		CodingTestDescription: *codingTestDescription,
		Timeout:               time.Duration(*timeoutSeconds) * time.Second,
		BenchmarkSuiteRef:     cfg.Benchmark.DefaultSuite,
		SandboxSpecRef:        "default",
		SandboxSpec: sandbox.Spec{
			ImageName:      cfg.Sandbox.ImageName,
			NetworkEnabled: cfg.Sandbox.NetworkEnabled,
			TimeoutSeconds: cfg.Sandbox.DefaultTimeoutSeconds,
			CPUCount:       cfg.Sandbox.CPUCount,
			MemoryMB:       cfg.Sandbox.MemoryMB,
		},
	})
	if err != nil {
		return err
	}

	writer, err := runlog.NewWriter(cfg.Storage.RunLogPath)
	if err != nil {
		return err
	}
	if err := writer.Append(runlog.Record{
		RunID: resolvedRunID,
		Kind:  "mutation_candidate_proposed",
		Payload: map[string]any{
			"proposal_id":            result.Proposal.ProposalID,
			"parent_agent_id":        result.Proposal.ParentAgentID,
			"candidate_agent_id":     result.CandidateAgent.AgentID,
			"proposal_record_path":   result.ProposalRecordPath,
			"candidate_workspace":    result.Snapshot.CandidateWorkspace,
			"target_surfaces_json":   result.Proposal.TargetSurfacesJSON,
			"implementation_summary": result.Proposal.ImplementationSuggestion,
			"patch_applied":          result.PatchApplication.Applied,
			"patch_operation_count":  result.PatchApplication.OperationCount,
			"patched_paths":          result.PatchApplication.ChangedPaths,
			"coding_step_count":      len(result.CodingSession.Steps),
			"coding_session_path":    result.CodingSession.SessionPath,
			"diff_artifact_path":     result.DiffArtifact.DiffPath,
			"diff_change_count":      result.DiffArtifact.ChangeCount,
			"diff_changed_paths":     result.DiffArtifact.ChangedPaths,
		},
	}); err != nil {
		return err
	}
	if err := logger.Info("mutation_candidate_proposed", map[string]any{
		"run_id":             resolvedRunID,
		"proposal_id":        result.Proposal.ProposalID,
		"candidate_agent_id": result.CandidateAgent.AgentID,
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	return items
}

func runEvaluateCandidate(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("evaluate-candidate", flag.ContinueOnError)
	runID := fs.String("run-id", "", "candidate run identifier to evaluate")
	timeoutSeconds := fs.Int("timeout-seconds", cfg.Sandbox.DefaultTimeoutSeconds, "sandbox timeout in seconds")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *runID == "" {
		return errors.New("evaluate-candidate requires --run-id")
	}

	store, err := archive.Open(cfg.Storage.ArchiveDBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	candidateRun, err := store.GetCandidateRun(context.Background(), *runID)
	if err != nil {
		return err
	}
	snapshot, err := agent.LoadSnapshotManifest(filepath.Join(cfg.Storage.ArtifactDir, "runs", *runID, "snapshot", "snapshot_manifest.json"))
	if err != nil {
		return err
	}

	evaluationArtifacts, err := evolve.EvaluateCandidate(context.Background(), store, newBenchmarkRunner(), evolve.EvaluationRequest{
		RunID:             *runID,
		CandidateAgentID:  candidateRun.CandidateAgentID,
		Snapshot:          snapshot,
		ArtifactDir:       cfg.Storage.ArtifactDir,
		BenchmarkSuite:    cfg.Benchmark.DefaultSuite,
		BenchmarkCommands: cfg.Benchmark.Commands,
		SandboxSpec: sandbox.Spec{
			ImageName:      cfg.Sandbox.ImageName,
			NetworkEnabled: cfg.Sandbox.NetworkEnabled,
			TimeoutSeconds: *timeoutSeconds,
			CPUCount:       cfg.Sandbox.CPUCount,
			MemoryMB:       cfg.Sandbox.MemoryMB,
		},
	})
	if err != nil {
		return err
	}

	writer, err := runlog.NewWriter(cfg.Storage.RunLogPath)
	if err != nil {
		return err
	}
	if err := writer.Append(runlog.Record{
		RunID: *runID,
		Kind:  "candidate_evaluated",
		Payload: map[string]any{
			"evaluation_id":        evaluationArtifacts.Evaluation.EvaluationID,
			"candidate_agent_id":   evaluationArtifacts.Evaluation.CandidateAgentID,
			"artifact_manifest_id": evaluationArtifacts.Manifest.ArtifactManifestID,
			"accuracy_score":       evaluationArtifacts.Report.Summary.AccuracyScore,
			"resolved_count":       evaluationArtifacts.Report.Summary.ResolvedCount,
			"task_count":           evaluationArtifacts.Report.Summary.TaskCount,
		},
	}); err != nil {
		return err
	}
	if err := logger.Info("candidate_evaluated", map[string]any{
		"run_id":               *runID,
		"evaluation_id":        evaluationArtifacts.Evaluation.EvaluationID,
		"candidate_agent_id":   evaluationArtifacts.Evaluation.CandidateAgentID,
		"benchmark_score":      evaluationArtifacts.Evaluation.BenchmarkScore,
		"artifact_manifest_id": evaluationArtifacts.Manifest.ArtifactManifestID,
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(evaluationArtifacts.Report, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func runCodingAgent(cfg config.Config, logger *runlog.Logger, args []string) error {
	fs := flag.NewFlagSet("coding-agent", flag.ContinueOnError)
	runID := fs.String("run-id", "", "candidate run identifier with a materialized workspace snapshot")
	problemStatement := fs.String("problem-statement", "", "problem statement for the coding agent")
	testDescription := fs.String("test-description", "Use available tools to inspect the workspace, make necessary changes, and validate them before finishing.", "test or validation guidance for the coding agent")
	model := fs.String("model", cfg.Provider.CodingModel, "coding model override")
	maxSteps := fs.Int("max-steps", 8, "maximum number of tool-using agent steps")
	timeoutSeconds := fs.Int("timeout-seconds", cfg.Provider.TimeoutSeconds, "per-step provider timeout in seconds")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *runID == "" {
		return errors.New("coding-agent requires --run-id")
	}
	if strings.TrimSpace(*problemStatement) == "" {
		return errors.New("coding-agent requires --problem-statement")
	}

	snapshot, err := agent.LoadSnapshotManifest(filepath.Join(cfg.Storage.ArtifactDir, "runs", *runID, "snapshot", "snapshot_manifest.json"))
	if err != nil {
		return err
	}
	promptBundle, err := agent.LoadPromptBundle(snapshot.Agent.PromptBundleRef)
	if err != nil {
		return err
	}
	toolBundle, err := agent.LoadToolBundle(snapshot.Agent.ToolBundleRef)
	if err != nil {
		return err
	}

	registry := toolruntime.NewRegistry(
		&toolruntime.EditorTool{WorkspaceRoot: snapshot.CandidateWorkspace},
		&toolruntime.BashTool{
			WorkspaceRoot: snapshot.CandidateWorkspace,
			Runner:        sandbox.NewDockerRunner(),
			SpecConfig: sandbox.Spec{
				ImageName:      cfg.Sandbox.ImageName,
				NetworkEnabled: cfg.Sandbox.NetworkEnabled,
				TimeoutSeconds: cfg.Sandbox.DefaultTimeoutSeconds,
				CPUCount:       cfg.Sandbox.CPUCount,
				MemoryMB:       cfg.Sandbox.MemoryMB,
			},
		},
	)

	result, err := codingagent.Run(context.Background(), newProviderClient(cfg), codingagent.Request{
		RunID:            *runID,
		WorkspaceRoot:    snapshot.CandidateWorkspace,
		PromptBundle:     promptBundle,
		ToolBundle:       toolBundle,
		ProblemStatement: *problemStatement,
		TestDescription:  *testDescription,
		Model:            *model,
		MaxSteps:         *maxSteps,
		Timeout:          time.Duration(*timeoutSeconds) * time.Second,
		Registry:         registry,
		ArtifactDir:      cfg.Storage.ArtifactDir,
	})
	if err != nil {
		return err
	}

	writer, err := runlog.NewWriter(cfg.Storage.RunLogPath)
	if err != nil {
		return err
	}
	if err := writer.Append(runlog.Record{
		RunID: *runID,
		Kind:  "coding_agent_completed",
		Payload: map[string]any{
			"step_count":    len(result.Steps),
			"completed":     result.Completed,
			"final_summary": result.FinalSummary,
			"session_path":  result.SessionPath,
		},
	}); err != nil {
		return err
	}
	if err := logger.Info("coding_agent_completed", map[string]any{
		"run_id":       *runID,
		"step_count":   len(result.Steps),
		"completed":    result.Completed,
		"session_path": result.SessionPath,
	}); err != nil {
		return err
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func runEvolve(cfg config.Config, logger *runlog.Logger, args []string, single bool) error {
	commandName := "evolve"
	if single {
		commandName = "evolve-once"
	}

	fs := flag.NewFlagSet(commandName, flag.ContinueOnError)
	runGroupID := fs.String("run-group-id", buildRunID("group_evolve"), "identifier used to group related evolution iterations")
	iterations := fs.Int("iterations", 1, "number of outer-loop iterations to run")
	goal := fs.String("goal", "Improve general coding performance while preserving archive law and sandbox policy.", "mutation objective")
	recentFailures := fs.String("recent-failures", "", "comma-separated summaries of recent failures")
	constraints := fs.String("constraints", "Do not widen sandbox permissions.,Keep archive law unchanged.", "comma-separated hard constraints")
	model := fs.String("model", cfg.Provider.MutationModel, "mutation model override")
	codingModel := fs.String("coding-model", cfg.Provider.CodingModel, "coding model override for mutation execution")
	codingMaxSteps := fs.Int("coding-max-steps", 8, "maximum tool-using mutation steps per iteration")
	timeoutSeconds := fs.Int("timeout-seconds", cfg.Provider.TimeoutSeconds, "provider timeout in seconds")
	sandboxTimeoutSeconds := fs.Int("sandbox-timeout-seconds", cfg.Sandbox.DefaultTimeoutSeconds, "sandbox timeout in seconds")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if single {
		*iterations = 1
	}
	if *iterations < 1 {
		return errors.New("evolve requires --iterations >= 1")
	}

	store, err := archive.Open(cfg.Storage.ArchiveDBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	services := evolve.Services{
		Store:     store,
		Provider:  newProviderClient(cfg),
		Benchmark: newBenchmarkRunner(),
	}
	writer, err := runlog.NewWriter(cfg.Storage.RunLogPath)
	if err != nil {
		return err
	}

	results := make([]evolve.IterationResult, 0, *iterations)
	for index := 0; index < *iterations; index++ {
		runID := fmt.Sprintf("run_evolve_%s_%02d", time.Now().UTC().Format("20060102_150405"), index+1)
		result, err := evolve.RunOnce(context.Background(), services, evolve.IterationRequest{
			RunID:               runID,
			RunGroupID:          *runGroupID,
			ArtifactDir:         cfg.Storage.ArtifactDir,
			Goal:                *goal,
			RecentFailures:      splitCSV(*recentFailures),
			ConstraintSummaries: splitCSV(*constraints),
			Model:               *model,
			CodingModel:         *codingModel,
			CodingMaxSteps:      *codingMaxSteps,
			ProviderTimeout:     time.Duration(*timeoutSeconds) * time.Second,
			SandboxSpec: sandbox.Spec{
				ImageName:      cfg.Sandbox.ImageName,
				NetworkEnabled: cfg.Sandbox.NetworkEnabled,
				TimeoutSeconds: *sandboxTimeoutSeconds,
				CPUCount:       cfg.Sandbox.CPUCount,
				MemoryMB:       cfg.Sandbox.MemoryMB,
			},
			BenchmarkSuite:    cfg.Benchmark.DefaultSuite,
			BenchmarkCommands: cfg.Benchmark.Commands,
		})
		if err != nil {
			return err
		}
		results = append(results, result)

		if err := writer.Append(runlog.Record{
			RunID: runID,
			Kind:  "outer_loop_iteration_completed",
			Payload: map[string]any{
				"run_group_id":         *runGroupID,
				"selected_agent_id":    result.Selection.Entry.AgentID,
				"candidate_agent_id":   result.Mutation.CandidateAgent.AgentID,
				"evaluation_id":        result.Evaluation.Evaluation.EvaluationID,
				"archive_decision":     result.Admission.Decision.Decision,
				"archive_decision_id":  result.Admission.Decision.DecisionID,
				"quality_score":        result.Admission.QualityScore,
				"novelty_score":        result.Admission.NoveltyScore,
				"selection_weight":     result.Admission.SelectionWeight,
				"artifact_manifest_id": result.Evaluation.Manifest.ArtifactManifestID,
			},
		}); err != nil {
			return err
		}
		if err := logger.Info("outer_loop_iteration_completed", map[string]any{
			"run_id":             runID,
			"run_group_id":       *runGroupID,
			"selected_agent_id":  result.Selection.Entry.AgentID,
			"candidate_agent_id": result.Mutation.CandidateAgent.AgentID,
			"decision":           result.Admission.Decision.Decision,
		}); err != nil {
			return err
		}
	}

	output, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(output))
	return nil
}

func newProviderClient(cfg config.Config) provider.Client {
	return provider.NewOpenAICompatClient(provider.Settings{
		BaseURL:      cfg.Provider.BaseURL,
		APIKey:       os.Getenv(cfg.Provider.APIKeyEnv),
		DefaultModel: cfg.Provider.DefaultModel,
		Timeout:      time.Duration(cfg.Provider.TimeoutSeconds) * time.Second,
		MaxRetries:   cfg.Provider.MaxRetries,
	})
}

func newBenchmarkRunner() benchmark.Runner {
	return &benchmark.CommandRunner{
		Sandbox: sandbox.NewDockerRunner(),
	}
}

func buildRunID(prefix string) string {
	return prefix + "_" + time.Now().UTC().Format("20060102_150405")
}
