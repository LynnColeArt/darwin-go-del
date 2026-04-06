package mutate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/archive"
	"github.com/LynnColeArt/darwin-go-del/internal/codingagent"
	"github.com/LynnColeArt/darwin-go-del/internal/prompt"
	"github.com/LynnColeArt/darwin-go-del/internal/provider"
	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
	toolruntime "github.com/LynnColeArt/darwin-go-del/internal/tools"
)

type Request struct {
	RunID                 string
	ParentAgentID         string
	Goal                  string
	RecentFailures        []string
	ConstraintSummaries   []string
	Model                 string
	Temperature           float64
	MaxOutputTokens       int
	Timeout               time.Duration
	BenchmarkSuiteRef     string
	SandboxSpecRef        string
	CodingModel           string
	CodingMaxSteps        int
	CodingTestDescription string
	SandboxSpec           sandbox.Spec
}

type Result struct {
	Proposal           archive.MutationProposal `json:"proposal"`
	CandidateAgent     archive.AgentSnapshot    `json:"candidate_agent"`
	CandidateRun       archive.CandidateRun     `json:"candidate_run"`
	LineageEdge        archive.LineageEdge      `json:"lineage_edge"`
	Snapshot           agent.SnapshotManifest   `json:"snapshot"`
	PatchSet           PatchSet                 `json:"patch_set,omitempty"`
	PatchApplication   PatchApplication         `json:"patch_application,omitempty"`
	CodingSession      codingagent.Result       `json:"coding_session,omitempty"`
	DiffArtifact       DiffArtifact             `json:"diff_artifact,omitempty"`
	Prompt             prompt.RenderedPrompt    `json:"prompt"`
	PromptInputPath    string                   `json:"prompt_input_path"`
	ResponsePath       string                   `json:"response_path"`
	ProposalRecordPath string                   `json:"proposal_record_path"`
}

func ProposeAndMaterialize(
	ctx context.Context,
	store *archive.Store,
	client provider.Client,
	artifactDir string,
	req Request,
) (Result, error) {
	if req.RunID == "" {
		return Result{}, fmt.Errorf("run id is required")
	}
	if req.ParentAgentID == "" {
		return Result{}, fmt.Errorf("parent agent id is required")
	}
	if req.Goal == "" {
		req.Goal = "Improve general coding performance while preserving archive law and sandbox policy."
	}
	if len(req.ConstraintSummaries) == 0 {
		req.ConstraintSummaries = []string{
			"Do not widen sandbox permissions.",
			"Keep archive law unchanged.",
		}
	}
	if req.BenchmarkSuiteRef == "" {
		req.BenchmarkSuiteRef = "default"
	}
	if req.SandboxSpecRef == "" {
		req.SandboxSpecRef = "default"
	}
	if req.CodingModel == "" {
		req.CodingModel = req.Model
	}
	if req.CodingMaxSteps <= 0 {
		req.CodingMaxSteps = 8
	}

	parentAgent, err := store.GetAgentSnapshot(ctx, req.ParentAgentID)
	if err != nil {
		return Result{}, err
	}
	parentEntry, err := store.GetArchiveEntryByAgentID(ctx, req.ParentAgentID)
	if err != nil {
		return Result{}, err
	}
	promptBundle, err := agent.LoadPromptBundle(parentAgent.PromptBundleRef)
	if err != nil {
		return Result{}, fmt.Errorf("load parent prompt bundle: %w", err)
	}

	renderedPrompt, err := prompt.RenderMutation(promptBundle, prompt.MutationInput{
		AgentID:             parentAgent.AgentID,
		ParentAgentID:       parentAgent.ParentAgentID,
		Generation:          parentAgent.Generation,
		PromptBundleRef:     parentAgent.PromptBundleRef,
		ToolBundleRef:       parentAgent.ToolBundleRef,
		WorkspaceManifest:   parentAgent.WorkspaceManifestRef,
		PolicyConfigRef:     parentAgent.PolicyConfigRef,
		BenchmarkSummary:    parentEntry.BenchmarkSummary,
		ImprovementGoal:     req.Goal,
		RecentFailures:      req.RecentFailures,
		ConstraintSummaries: req.ConstraintSummaries,
	})
	if err != nil {
		return Result{}, fmt.Errorf("render mutation prompt: %w", err)
	}

	structuredResponse, err := client.GenerateStructured(ctx, provider.StructuredRequest{
		SystemPrompt: renderedPrompt.SystemPrompt,
		Messages: []provider.Message{
			{Role: "user", Content: renderedPrompt.UserPrompt},
		},
		Model:           req.Model,
		Temperature:     req.Temperature,
		MaxOutputTokens: req.MaxOutputTokens,
		Timeout:         req.Timeout,
		SchemaName:      "mutation_proposal",
		RequiredFields: []string{
			"problem_description",
			"implementation_suggestion",
			"target_surfaces",
			"expected_benefit",
		},
		StrictJSON: true,
	})
	if err != nil {
		return Result{}, fmt.Errorf("generate structured mutation proposal: %w", err)
	}

	targetSurfaces, err := normalizeStringSlice(structuredResponse.ParsedJSON["target_surfaces"])
	if err != nil {
		return Result{}, fmt.Errorf("normalize target surfaces: %w", err)
	}
	targetSurfacesJSONBytes, err := json.Marshal(targetSurfaces)
	if err != nil {
		return Result{}, fmt.Errorf("marshal target surfaces: %w", err)
	}
	patchSet, err := PatchSetFromValue(structuredResponse.ParsedJSON["patch_set"])
	if err != nil {
		return Result{}, fmt.Errorf("decode patch_set: %w", err)
	}

	proposalDir := filepath.Join(artifactDir, "runs", req.RunID, "proposal")
	if err := os.MkdirAll(proposalDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create proposal dir: %w", err)
	}

	promptInputPath := filepath.Join(proposalDir, "prompt_input.json")
	responsePath := filepath.Join(proposalDir, "provider_response.json")
	proposalRecordPath := filepath.Join(proposalDir, "mutation_proposal.json")

	if err := writeJSON(promptInputPath, map[string]any{
		"system_prompt": renderedPrompt.SystemPrompt,
		"user_prompt":   renderedPrompt.UserPrompt,
		"parent_agent":  parentAgent.AgentID,
		"goal":          req.Goal,
	}); err != nil {
		return Result{}, fmt.Errorf("write prompt input artifact: %w", err)
	}
	if err := writeJSON(responsePath, structuredResponse); err != nil {
		return Result{}, fmt.Errorf("write provider response artifact: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	proposal := archive.MutationProposal{
		ProposalID:               "proposal_" + req.RunID,
		ParentAgentID:            parentAgent.AgentID,
		TargetSurfacesJSON:       string(targetSurfacesJSONBytes),
		ProblemDescription:       stringValue(structuredResponse.ParsedJSON["problem_description"]),
		ImplementationSuggestion: stringValue(structuredResponse.ParsedJSON["implementation_suggestion"]),
		ExpectedBenefit:          stringValue(structuredResponse.ParsedJSON["expected_benefit"]),
		Rationale:                strings.TrimSpace(structuredResponse.RawText),
		PromptHash:               structuredResponse.RawRequestHash,
		ProviderResponseHash:     structuredResponse.RawResponseHash,
		ProposalTextRef:          proposalRecordPath,
		CreatedAt:                now,
	}

	childAgent := archive.AgentSnapshot{
		AgentID:               "agent_" + req.RunID,
		ParentAgentID:         parentAgent.AgentID,
		Generation:            parentAgent.Generation + 1,
		PromptBundleRef:       parentAgent.PromptBundleRef,
		ToolBundleRef:         parentAgent.ToolBundleRef,
		WorkspaceManifestRef:  parentAgent.WorkspaceManifestRef,
		PolicyConfigRef:       parentAgent.PolicyConfigRef,
		CreatedFromProposalID: proposal.ProposalID,
		CreatedAt:             now,
	}

	snapshot, err := agent.MaterializeParent(agent.MaterializeRequest{
		RunID:       req.RunID,
		Agent:       childAgent,
		ArtifactDir: artifactDir,
	})
	if err != nil {
		return Result{}, fmt.Errorf("materialize candidate agent: %w", err)
	}
	childAgent = snapshot.Agent
	baselineRoot, err := captureMutationBaseline(snapshot, targetSurfaces, artifactDir)
	if err != nil {
		return Result{}, fmt.Errorf("capture mutation baseline: %w", err)
	}

	patchApplication, err := ApplyPatchSet(snapshot, proposal, patchSet)
	if err != nil {
		return Result{}, fmt.Errorf("apply patch set: %w", err)
	}
	mutatedPromptBundle, err := agent.LoadPromptBundle(snapshot.Agent.PromptBundleRef)
	if err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("load mutated prompt bundle: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("load mutated prompt bundle: %w", err)
	}
	mutatedToolBundle, err := agent.LoadToolBundle(snapshot.Agent.ToolBundleRef)
	if err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("load mutated tool bundle: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("load mutated tool bundle: %w", err)
	}
	mutationRegistry, err := buildMutationRegistry(snapshot, targetSurfaces, req.SandboxSpec)
	if err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("build mutation registry: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("build mutation registry: %w", err)
	}
	codingSession, err := codingagent.Run(ctx, client, codingagent.Request{
		RunID:            req.RunID,
		WorkspaceRoot:    "/workspace",
		PromptBundle:     mutatedPromptBundle,
		ToolBundle:       mutatedToolBundle,
		ProblemStatement: buildMutationProblemStatement(proposal, targetSurfaces),
		TestDescription:  buildMutationTestDescription(req.CodingTestDescription, targetSurfaces),
		Model:            req.CodingModel,
		MaxSteps:         req.CodingMaxSteps,
		Timeout:          req.Timeout,
		Registry:         mutationRegistry,
		ArtifactDir:      artifactDir,
	})
	if err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("run coding-agent mutation: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("run coding-agent mutation: %w", err)
	}
	if !codingSession.Completed {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("coding-agent mutation did not complete within %d steps (restore failed: %v)", req.CodingMaxSteps, restoreErr)
		}
		return Result{}, fmt.Errorf("coding-agent mutation did not complete within %d steps", req.CodingMaxSteps)
	}
	diffArtifact, err := computeMutationDiff(snapshot, targetSurfaces, baselineRoot, filepath.Join(proposalDir, "mutation.diff"))
	if err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("compute mutation diff: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("compute mutation diff: %w", err)
	}
	if err := validateMutationOutcome(snapshot, targetSurfaces, diffArtifact.ChangedPaths); err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("validate mutation outcome: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("validate mutation outcome: %w", err)
	}
	childAgent, err = loadMutatedAgentSnapshot(snapshot.AgentSpecPath)
	if err != nil {
		if restoreErr := restoreMutationBaseline(snapshot, targetSurfaces, baselineRoot); restoreErr != nil {
			return Result{}, fmt.Errorf("load mutated agent spec: %w (restore failed: %v)", err, restoreErr)
		}
		return Result{}, fmt.Errorf("load mutated agent spec: %w", err)
	}
	snapshot.Agent = childAgent
	if err := writeSnapshotManifest(snapshot); err != nil {
		return Result{}, fmt.Errorf("persist updated snapshot manifest: %w", err)
	}

	if err := writeJSON(proposalRecordPath, map[string]any{
		"proposal":          proposal,
		"target_surfaces":   targetSurfaces,
		"patch_set":         patchSet,
		"patch_application": patchApplication,
		"coding_session":    codingSession,
		"diff_artifact":     diffArtifact,
		"baseline_root":     baselineRoot,
		"snapshot":          snapshot,
	}); err != nil {
		return Result{}, fmt.Errorf("write mutation proposal artifact: %w", err)
	}

	candidateRun := archive.CandidateRun{
		RunID:             req.RunID,
		ProposalID:        proposal.ProposalID,
		ParentAgentID:     parentAgent.AgentID,
		CandidateAgentID:  childAgent.AgentID,
		SandboxSpecRef:    req.SandboxSpecRef,
		BenchmarkSuiteRef: req.BenchmarkSuiteRef,
		Status:            "materialized",
		StartedAt:         now,
		CompletedAt:       now,
	}
	lineageEdge := archive.LineageEdge{
		EdgeID:           "edge_" + req.RunID,
		ParentAgentID:    parentAgent.AgentID,
		ChildAgentID:     childAgent.AgentID,
		ProposalID:       proposal.ProposalID,
		RunID:            req.RunID,
		RelationshipType: "mutation",
		CreatedAt:        now,
	}

	if err := store.RecordMutationCandidate(ctx, proposal, childAgent, candidateRun, lineageEdge); err != nil {
		return Result{}, fmt.Errorf("record mutation candidate: %w", err)
	}

	return Result{
		Proposal:           proposal,
		CandidateAgent:     childAgent,
		CandidateRun:       candidateRun,
		LineageEdge:        lineageEdge,
		Snapshot:           snapshot,
		PatchSet:           patchSet,
		PatchApplication:   patchApplication,
		CodingSession:      codingSession,
		DiffArtifact:       diffArtifact,
		Prompt:             renderedPrompt,
		PromptInputPath:    promptInputPath,
		ResponsePath:       responsePath,
		ProposalRecordPath: proposalRecordPath,
	}, nil
}

func normalizeStringSlice(value any) ([]string, error) {
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return nil, fmt.Errorf("empty string is not a valid target_surfaces value")
		}
		return []string{typed}, nil
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			stringItem, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("expected string item in target_surfaces, got %T", item)
			}
			values = append(values, stringItem)
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("target_surfaces must not be empty")
		}
		return values, nil
	default:
		return nil, fmt.Errorf("expected string or array for target_surfaces, got %T", value)
	}
}

func stringValue(value any) string {
	if typed, ok := value.(string); ok {
		return typed
	}
	return ""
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

func buildMutationProblemStatement(proposal archive.MutationProposal, targetSurfaces []string) string {
	lines := []string{
		"Implement one bounded self-improvement for this candidate agent.",
		"",
		"Problem description:",
		proposal.ProblemDescription,
		"",
		"Implementation suggestion:",
		proposal.ImplementationSuggestion,
		"",
		"Expected benefit:",
		proposal.ExpectedBenefit,
		"",
		"Editable surfaces inside /workspace:",
		"- /workspace/workspace contains the benchmarked candidate workspace",
	}
	for _, surface := range targetSurfaces {
		switch surface {
		case "prompt_bundle":
			lines = append(lines, "- /workspace/snapshot/prompts/... contains the materialized prompt bundle")
		case "tool_bundle":
			lines = append(lines, "- /workspace/snapshot/tools/... contains the materialized tool bundle")
		case "workspace_manifest":
			lines = append(lines, "- /workspace/snapshot/workspace_manifest.json contains the workspace manifest")
		case "agent_spec":
			lines = append(lines, "- /workspace/snapshot/agent_spec.json contains the child agent spec")
		}
	}
	lines = append(lines,
		"",
		"Do not modify /workspace/snapshot/policy or any non-mounted paths.",
		"Leave the child in a benchmarkable state and summarize the mutation before finishing.",
	)
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func buildMutationTestDescription(override string, targetSurfaces []string) string {
	if strings.TrimSpace(override) != "" {
		return override
	}
	lines := []string{
		"Use the available tools to inspect the mounted mutation surfaces, make the smallest change that satisfies the proposal, and stop once the candidate is coherent.",
		"Keep JSON fixtures valid if you touch prompt, tool, manifest, or agent-spec files.",
		"Prefer validating workspace changes with the bash tool when it is enabled.",
	}
	if len(targetSurfaces) > 0 {
		lines = append(lines, "Target surfaces for this mutation: "+strings.Join(targetSurfaces, ", "))
	}
	return strings.Join(lines, " ")
}

func buildMutationRegistry(snapshot agent.SnapshotManifest, targetSurfaces []string, spec sandbox.Spec) (*toolruntime.Registry, error) {
	allowedPaths, err := allowedMutationPaths(snapshot, targetSurfaces)
	if err != nil {
		return nil, err
	}
	return toolruntime.NewRegistry(
		&toolruntime.EditorTool{
			WorkspaceRoot: snapshot.RunRoot,
			AllowedPaths:  allowedPaths,
		},
		&toolruntime.BashTool{
			WorkspaceRoot: snapshot.RunRoot,
			Runner:        sandbox.NewDockerRunner(),
			SpecConfig:    spec,
			Mounts:        buildMutationMounts(snapshot, allowedPaths),
			WorkDir:       "/workspace",
		},
	), nil
}

func buildMutationMounts(snapshot agent.SnapshotManifest, allowedPaths []string) []sandbox.Mount {
	mounts := make([]sandbox.Mount, 0, len(allowedPaths))
	for _, relPath := range allowedPaths {
		sourcePath := filepath.Join(snapshot.RunRoot, filepath.FromSlash(relPath))
		if relPath == "workspace" {
			sourcePath = snapshot.CandidateWorkspace
		}
		mounts = append(mounts, sandbox.Mount{
			Source:   sourcePath,
			Target:   filepath.ToSlash(filepath.Join("/workspace", filepath.FromSlash(relPath))),
			ReadOnly: false,
		})
	}
	sort.SliceStable(mounts, func(i, j int) bool {
		return mounts[i].Target < mounts[j].Target
	})
	return mounts
}
