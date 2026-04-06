package mutate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/archive"
	"github.com/LynnColeArt/darwin-go-del/internal/config"
	"github.com/LynnColeArt/darwin-go-del/internal/workspace"
)

type PatchSet struct {
	Operations []PatchOperation `json:"operations"`
}

type PatchOperation struct {
	Op      string `json:"op"`
	Path    string `json:"path"`
	Content string `json:"content,omitempty"`
	Old     string `json:"old,omitempty"`
	New     string `json:"new,omitempty"`
}

type PatchApplication struct {
	Applied        bool     `json:"applied"`
	OperationCount int      `json:"operation_count"`
	ChangedPaths   []string `json:"changed_paths,omitempty"`
}

type fileBackup struct {
	Exists bool
	Data   []byte
}

func PatchSetFromValue(value any) (PatchSet, error) {
	switch typed := value.(type) {
	case nil:
		return PatchSet{}, nil
	case []any:
		operations, err := decodeOperations(typed)
		if err != nil {
			return PatchSet{}, err
		}
		return PatchSet{Operations: operations}, nil
	case map[string]any:
		operationsValue, ok := typed["operations"]
		if !ok {
			return PatchSet{}, fmt.Errorf("patch_set object must contain operations")
		}
		operations, err := decodeOperationsValue(operationsValue)
		if err != nil {
			return PatchSet{}, err
		}
		return PatchSet{Operations: operations}, nil
	default:
		return PatchSet{}, fmt.Errorf("patch_set must be an array or object, got %T", value)
	}
}

func ApplyPatchSet(
	snapshot agent.SnapshotManifest,
	proposal archive.MutationProposal,
	patchSet PatchSet,
) (PatchApplication, error) {
	if len(patchSet.Operations) == 0 {
		return PatchApplication{}, nil
	}

	targetSurfaces, err := decodeTargetSurfaces(proposal.TargetSurfacesJSON)
	if err != nil {
		return PatchApplication{}, fmt.Errorf("decode target surfaces: %w", err)
	}

	backups := make(map[string]fileBackup)
	changedPaths := make([]string, 0, len(patchSet.Operations))
	for _, operation := range patchSet.Operations {
		resolvedPath, err := validatePatchOperation(snapshot, targetSurfaces, operation)
		if err != nil {
			return PatchApplication{}, err
		}
		if _, ok := backups[resolvedPath]; !ok {
			data, readErr := os.ReadFile(resolvedPath)
			if readErr == nil {
				backups[resolvedPath] = fileBackup{Exists: true, Data: data}
			} else if os.IsNotExist(readErr) {
				backups[resolvedPath] = fileBackup{Exists: false}
			} else {
				return PatchApplication{}, fmt.Errorf("backup %s: %w", resolvedPath, readErr)
			}
		}
		if err := applyOperation(resolvedPath, operation); err != nil {
			rollbackFiles(backups)
			return PatchApplication{}, err
		}
		changedPaths = append(changedPaths, resolvedPath)
	}

	if err := validatePatchedSnapshot(snapshot, changedPaths); err != nil {
		rollbackFiles(backups)
		return PatchApplication{}, err
	}

	return PatchApplication{
		Applied:        true,
		OperationCount: len(patchSet.Operations),
		ChangedPaths:   changedPaths,
	}, nil
}

func validatePatchOperation(snapshot agent.SnapshotManifest, targetSurfaces []string, operation PatchOperation) (string, error) {
	if operation.Path == "" {
		return "", fmt.Errorf("patch operation path is required")
	}
	if filepath.IsAbs(operation.Path) {
		return "", fmt.Errorf("patch path must be relative, got %q", operation.Path)
	}

	clean := filepath.Clean(operation.Path)
	if clean == "." || clean == "" || strings.HasPrefix(clean, "..") || strings.Contains(clean, string(filepath.Separator)+"..") {
		return "", fmt.Errorf("patch path escapes candidate root: %q", operation.Path)
	}

	switch operation.Op {
	case "write_file":
		if operation.Content == "" {
			return "", fmt.Errorf("write_file requires content for %q", operation.Path)
		}
	case "append_file":
		if operation.Content == "" {
			return "", fmt.Errorf("append_file requires content for %q", operation.Path)
		}
	case "replace_text":
		if operation.Old == "" {
			return "", fmt.Errorf("replace_text requires old text for %q", operation.Path)
		}
	case "delete_file":
	default:
		return "", fmt.Errorf("unsupported patch operation %q", operation.Op)
	}

	resolvedPath := filepath.Join(snapshot.RunRoot, clean)
	allowedPath, err := isAllowedMutationPath(snapshot, targetSurfaces, clean)
	if err != nil {
		return "", err
	}
	if !allowedPath {
		return "", fmt.Errorf("patch path %q is outside allowed mutation surfaces", clean)
	}
	return resolvedPath, nil
}

func applyOperation(path string, operation PatchOperation) error {
	switch operation.Op {
	case "write_file":
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, []byte(operation.Content), 0o644)
	case "append_file":
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = file.WriteString(operation.Content)
		return err
	case "replace_text":
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(data)
		if !strings.Contains(content, operation.Old) {
			return fmt.Errorf("replace_text old content not found in %q", operation.Path)
		}
		if strings.Count(content, operation.Old) != 1 {
			return fmt.Errorf("replace_text expected exactly one match in %q", operation.Path)
		}
		updated := strings.Replace(content, operation.Old, operation.New, 1)
		return os.WriteFile(path, []byte(updated), 0o644)
	case "delete_file":
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	default:
		return fmt.Errorf("unsupported patch operation %q", operation.Op)
	}
}

func validatePatchedSnapshot(snapshot agent.SnapshotManifest, changedPaths []string) error {
	seen := make(map[string]struct{})
	for _, path := range changedPaths {
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}

		switch path {
		case snapshot.PromptBundlePath:
			if _, err := agent.LoadPromptBundle(path); err != nil {
				return fmt.Errorf("validate prompt bundle: %w", err)
			}
		case snapshot.ToolBundlePath:
			if _, err := agent.LoadToolBundle(path); err != nil {
				return fmt.Errorf("validate tool bundle: %w", err)
			}
		case snapshot.WorkspaceManifestPath:
			if _, err := workspace.LoadManifest(path); err != nil {
				return fmt.Errorf("validate workspace manifest: %w", err)
			}
		case snapshot.PolicyConfigPath:
			return fmt.Errorf("policy config is frozen and cannot be mutated")
		case snapshot.AgentSpecPath:
			var spec archive.AgentSnapshot
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(data, &spec); err != nil {
				return fmt.Errorf("validate agent spec: %w", err)
			}
			if strings.TrimSpace(spec.AgentID) == "" || strings.TrimSpace(spec.ParentAgentID) == "" {
				return fmt.Errorf("validate agent spec: agent identity fields are required")
			}
			if _, err := agent.LoadPromptBundle(spec.PromptBundleRef); err != nil {
				return fmt.Errorf("validate agent spec prompt bundle ref: %w", err)
			}
			if _, err := agent.LoadToolBundle(spec.ToolBundleRef); err != nil {
				return fmt.Errorf("validate agent spec tool bundle ref: %w", err)
			}
			if _, err := workspace.LoadManifest(spec.WorkspaceManifestRef); err != nil {
				return fmt.Errorf("validate agent spec workspace manifest ref: %w", err)
			}
			if _, err := config.LoadPolicyFixture(spec.PolicyConfigRef); err != nil {
				return fmt.Errorf("validate agent spec policy config ref: %w", err)
			}
		}
	}
	return nil
}

func rollbackFiles(backups map[string]fileBackup) {
	for path, backup := range backups {
		if backup.Exists {
			_ = os.MkdirAll(filepath.Dir(path), 0o755)
			_ = os.WriteFile(path, backup.Data, 0o644)
			continue
		}
		_ = os.Remove(path)
	}
}

func isAllowedMutationPath(snapshot agent.SnapshotManifest, targetSurfaces []string, relPath string) (bool, error) {
	allowedPrefixes, err := allowedMutationPaths(snapshot, targetSurfaces)
	if err != nil {
		return false, err
	}

	normalized := filepath.ToSlash(relPath)
	if strings.HasPrefix(normalized, "snapshot/policy/") {
		return false, nil
	}
	for _, prefix := range allowedPrefixes {
		if normalized == prefix || strings.HasPrefix(normalized, strings.TrimSuffix(prefix, "/")+"/") {
			return true, nil
		}
	}
	return false, nil
}

func allowedMutationPaths(snapshot agent.SnapshotManifest, targetSurfaces []string) ([]string, error) {
	allowedPrefixes := []string{"workspace"}
	aliases := make(map[string]struct{}, len(targetSurfaces))
	for _, surface := range targetSurfaces {
		aliases[surface] = struct{}{}
	}

	appendRelativePath := func(path string) error {
		rel, err := filepath.Rel(snapshot.RunRoot, path)
		if err != nil {
			return err
		}
		allowedPrefixes = append(allowedPrefixes, filepath.ToSlash(rel))
		return nil
	}

	if _, ok := aliases["prompt_bundle"]; ok {
		if err := appendRelativePath(snapshot.PromptBundlePath); err != nil {
			return nil, err
		}
	}
	if _, ok := aliases["tool_bundle"]; ok {
		if err := appendRelativePath(snapshot.ToolBundlePath); err != nil {
			return nil, err
		}
	}
	if _, ok := aliases["workspace_manifest"]; ok {
		if err := appendRelativePath(snapshot.WorkspaceManifestPath); err != nil {
			return nil, err
		}
	}
	if _, ok := aliases["agent_spec"]; ok {
		if err := appendRelativePath(snapshot.AgentSpecPath); err != nil {
			return nil, err
		}
	}
	if _, ok := aliases["workflow"]; ok {
		allowedPrefixes = append(allowedPrefixes, "workspace")
	}

	seen := make(map[string]struct{}, len(allowedPrefixes))
	deduped := make([]string, 0, len(allowedPrefixes))
	for _, prefix := range allowedPrefixes {
		prefix = strings.Trim(filepath.ToSlash(filepath.Clean(prefix)), "/")
		if prefix == "." || prefix == "" {
			continue
		}
		if _, ok := seen[prefix]; ok {
			continue
		}
		seen[prefix] = struct{}{}
		deduped = append(deduped, prefix)
	}
	sort.Strings(deduped)
	return deduped, nil
}

func decodeTargetSurfaces(value string) ([]string, error) {
	var decoded []string
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return nil, err
	}
	return decoded, nil
}

func decodeOperationsValue(value any) ([]PatchOperation, error) {
	switch typed := value.(type) {
	case []any:
		return decodeOperations(typed)
	default:
		return nil, fmt.Errorf("patch operations must be an array, got %T", value)
	}
}

func decodeOperations(values []any) ([]PatchOperation, error) {
	operations := make([]PatchOperation, 0, len(values))
	for _, value := range values {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("patch operation must be an object, got %T", value)
		}
		operation := PatchOperation{
			Op:      stringMapValue(object, "op"),
			Path:    stringMapValue(object, "path"),
			Content: stringMapValue(object, "content"),
			Old:     stringMapValue(object, "old"),
			New:     stringMapValue(object, "new"),
		}
		operations = append(operations, operation)
	}
	return operations, nil
}

func stringMapValue(value map[string]any, key string) string {
	raw, ok := value[key]
	if !ok {
		return ""
	}
	stringValue, _ := raw.(string)
	return stringValue
}
