package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/archive"
	"github.com/LynnColeArt/darwin-go-del/internal/config"
	"github.com/LynnColeArt/darwin-go-del/internal/workspace"
)

type MaterializeRequest struct {
	RunID       string
	Agent       archive.AgentSnapshot
	ArtifactDir string
}

type SnapshotManifest struct {
	RunID                 string                `json:"run_id"`
	AgentID               string                `json:"agent_id"`
	Generation            int                   `json:"generation"`
	Agent                 archive.AgentSnapshot `json:"agent"`
	RunRoot               string                `json:"run_root"`
	SnapshotRoot          string                `json:"snapshot_root"`
	AgentSpecPath         string                `json:"agent_spec_path"`
	PromptBundlePath      string                `json:"prompt_bundle_path"`
	ToolBundlePath        string                `json:"tool_bundle_path"`
	WorkspaceManifestPath string                `json:"workspace_manifest_path"`
	PolicyConfigPath      string                `json:"policy_config_path"`
	CandidateWorkspace    string                `json:"candidate_workspace_path"`
	CreatedAt             string                `json:"created_at"`
}

func LoadSnapshotManifest(path string) (SnapshotManifest, error) {
	var manifest SnapshotManifest
	data, err := os.ReadFile(path)
	if err != nil {
		return SnapshotManifest{}, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return SnapshotManifest{}, err
	}
	return manifest, nil
}

func MaterializeParent(req MaterializeRequest) (SnapshotManifest, error) {
	if req.RunID == "" {
		return SnapshotManifest{}, fmt.Errorf("materialize parent: run id is required")
	}
	if req.ArtifactDir == "" {
		return SnapshotManifest{}, fmt.Errorf("materialize parent: artifact dir is required")
	}

	if _, err := LoadPromptBundle(req.Agent.PromptBundleRef); err != nil {
		return SnapshotManifest{}, fmt.Errorf("load prompt bundle: %w", err)
	}
	if _, err := LoadToolBundle(req.Agent.ToolBundleRef); err != nil {
		return SnapshotManifest{}, fmt.Errorf("load tool bundle: %w", err)
	}
	manifest, err := workspace.LoadManifest(req.Agent.WorkspaceManifestRef)
	if err != nil {
		return SnapshotManifest{}, fmt.Errorf("load workspace manifest: %w", err)
	}
	if _, err := config.LoadPolicyFixture(req.Agent.PolicyConfigRef); err != nil {
		return SnapshotManifest{}, fmt.Errorf("load policy config: %w", err)
	}

	runRoot := filepath.Join(req.ArtifactDir, "runs", req.RunID)
	snapshotRoot := filepath.Join(runRoot, "snapshot")
	promptPath := filepath.Join(snapshotRoot, "prompts", filepath.Base(req.Agent.PromptBundleRef))
	toolPath := filepath.Join(snapshotRoot, "tools", filepath.Base(req.Agent.ToolBundleRef))
	workspaceManifestPath := filepath.Join(snapshotRoot, "workspace_manifest.json")
	policyPath := filepath.Join(snapshotRoot, "policy", filepath.Base(req.Agent.PolicyConfigRef))
	agentSpecPath := filepath.Join(snapshotRoot, "agent_spec.json")
	candidateWorkspacePath := filepath.Join(runRoot, "workspace")

	for _, path := range []string{
		filepath.Dir(promptPath),
		filepath.Dir(toolPath),
		filepath.Dir(workspaceManifestPath),
		filepath.Dir(policyPath),
		candidateWorkspacePath,
	} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return SnapshotManifest{}, fmt.Errorf("create materialization directory %s: %w", path, err)
		}
	}

	if err := copyFile(req.Agent.PromptBundleRef, promptPath); err != nil {
		return SnapshotManifest{}, fmt.Errorf("copy prompt bundle: %w", err)
	}
	if err := copyFile(req.Agent.ToolBundleRef, toolPath); err != nil {
		return SnapshotManifest{}, fmt.Errorf("copy tool bundle: %w", err)
	}
	if err := copyFile(req.Agent.WorkspaceManifestRef, workspaceManifestPath); err != nil {
		return SnapshotManifest{}, fmt.Errorf("copy workspace manifest: %w", err)
	}
	if err := copyFile(req.Agent.PolicyConfigRef, policyPath); err != nil {
		return SnapshotManifest{}, fmt.Errorf("copy policy config: %w", err)
	}

	materializedAgent := req.Agent
	materializedAgent.PromptBundleRef = promptPath
	materializedAgent.ToolBundleRef = toolPath
	materializedAgent.WorkspaceManifestRef = workspaceManifestPath
	materializedAgent.PolicyConfigRef = policyPath

	if err := writeJSON(agentSpecPath, materializedAgent); err != nil {
		return SnapshotManifest{}, fmt.Errorf("write agent spec: %w", err)
	}
	if err := materializeBootstrapWorkspace(manifest, candidateWorkspacePath); err != nil {
		return SnapshotManifest{}, err
	}

	snapshot := SnapshotManifest{
		RunID:                 req.RunID,
		AgentID:               req.Agent.AgentID,
		Generation:            req.Agent.Generation,
		Agent:                 materializedAgent,
		RunRoot:               runRoot,
		SnapshotRoot:          snapshotRoot,
		AgentSpecPath:         agentSpecPath,
		PromptBundlePath:      promptPath,
		ToolBundlePath:        toolPath,
		WorkspaceManifestPath: workspaceManifestPath,
		PolicyConfigPath:      policyPath,
		CandidateWorkspace:    candidateWorkspacePath,
		CreatedAt:             time.Now().UTC().Format(time.RFC3339),
	}
	if err := writeJSON(filepath.Join(snapshotRoot, "snapshot_manifest.json"), snapshot); err != nil {
		return SnapshotManifest{}, fmt.Errorf("write snapshot manifest: %w", err)
	}
	return snapshot, nil
}

func materializeBootstrapWorkspace(manifest workspace.Manifest, destination string) error {
	if manifest.BootstrapSourceDir == "" || len(manifest.BootstrapFiles) == 0 {
		return nil
	}

	for _, relativePath := range manifest.BootstrapFiles {
		sourcePath := filepath.Join(manifest.BootstrapSourceDir, relativePath)
		targetPath := filepath.Join(destination, relativePath)
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return fmt.Errorf("create bootstrap directory %s: %w", filepath.Dir(targetPath), err)
		}
		if err := copyFile(sourcePath, targetPath); err != nil {
			return fmt.Errorf("copy bootstrap file %s: %w", relativePath, err)
		}
	}
	return nil
}

func copyFile(sourcePath, destinationPath string) error {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destinationFile, err := os.Create(destinationPath)
	if err != nil {
		return err
	}
	defer destinationFile.Close()

	if _, err := io.Copy(destinationFile, sourceFile); err != nil {
		return err
	}
	return destinationFile.Close()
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
