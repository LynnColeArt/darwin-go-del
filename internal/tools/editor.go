package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type EditorTool struct {
	WorkspaceRoot string
	AllowedPaths  []string
}

func (t *EditorTool) Spec() Spec {
	return Spec{
		Name:        "editor",
		Description: "View files or directories, create files, and overwrite files inside the candidate workspace.",
		ReadOnly:    false,
		InputSchema: InputSchema{
			Type: "object",
			Properties: map[string]Property{
				"command": {
					Type:        "string",
					Description: "The editor command to run.",
					Enum:        []string{"view", "create", "edit"},
				},
				"path": {
					Type:        "string",
					Description: "Absolute workspace path like /workspace/README.md or /workspace.",
				},
				"file_text": {
					Type:        "string",
					Description: "Full file content for create or edit commands.",
				},
			},
			Required: []string{"command", "path"},
		},
	}
}

func (t *EditorTool) Invoke(_ context.Context, input map[string]any) (Result, error) {
	command, err := requiredString(input, "command")
	if err != nil {
		return Result{}, err
	}
	pathValue, err := requiredString(input, "path")
	if err != nil {
		return Result{}, err
	}
	hostPath, err := t.resolveWorkspacePath(pathValue)
	if err != nil {
		return Result{}, err
	}

	switch command {
	case "view":
		content, err := viewPath(hostPath, pathValue)
		if err != nil {
			return Result{}, err
		}
		return Result{Output: content}, nil
	case "create":
		fileText, err := requiredString(input, "file_text")
		if err != nil {
			return Result{}, err
		}
		if _, statErr := os.Stat(hostPath); statErr == nil {
			return Result{}, fmt.Errorf("cannot create %s because it already exists", pathValue)
		} else if !os.IsNotExist(statErr) {
			return Result{}, statErr
		}
		if err := os.MkdirAll(filepath.Dir(hostPath), 0o755); err != nil {
			return Result{}, err
		}
		if err := os.WriteFile(hostPath, []byte(fileText), 0o644); err != nil {
			return Result{}, err
		}
		return Result{Output: fmt.Sprintf("file created successfully at: %s", pathValue)}, nil
	case "edit":
		fileText, err := requiredString(input, "file_text")
		if err != nil {
			return Result{}, err
		}
		info, err := os.Stat(hostPath)
		if err != nil {
			return Result{}, err
		}
		if info.IsDir() {
			return Result{}, fmt.Errorf("%s is a directory and cannot be edited as a file", pathValue)
		}
		if err := os.WriteFile(hostPath, []byte(fileText), 0o644); err != nil {
			return Result{}, err
		}
		return Result{Output: fmt.Sprintf("file at %s has been overwritten with new content", pathValue)}, nil
	default:
		return Result{}, fmt.Errorf("unsupported editor command %q", command)
	}
}

func (t *EditorTool) resolveWorkspacePath(pathValue string) (string, error) {
	if t.WorkspaceRoot == "" {
		return "", fmt.Errorf("workspace root is required")
	}
	if !filepath.IsAbs(pathValue) {
		return "", fmt.Errorf("path must be absolute, got %q", pathValue)
	}

	clean := filepath.Clean(filepath.ToSlash(pathValue))
	if clean != "/workspace" && !strings.HasPrefix(clean, "/workspace/") {
		return "", fmt.Errorf("path %q is outside /workspace", pathValue)
	}
	if err := t.validateAllowedPath(clean); err != nil {
		return "", err
	}
	relative := strings.TrimPrefix(clean, "/workspace")
	relative = strings.TrimPrefix(relative, "/")
	hostPath := filepath.Join(t.WorkspaceRoot, filepath.FromSlash(relative))

	workspaceRootClean := filepath.Clean(t.WorkspaceRoot)
	hostPathClean := filepath.Clean(hostPath)
	if hostPathClean != workspaceRootClean && !strings.HasPrefix(hostPathClean, workspaceRootClean+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes the workspace root", pathValue)
	}
	return hostPathClean, nil
}

func (t *EditorTool) validateAllowedPath(pathValue string) error {
	if len(t.AllowedPaths) == 0 {
		return nil
	}
	if pathValue == "/workspace" {
		return nil
	}

	relative := strings.TrimPrefix(strings.TrimPrefix(pathValue, "/workspace"), "/")
	normalized := filepath.ToSlash(filepath.Clean(relative))
	for _, allowed := range t.AllowedPaths {
		allowed = filepath.ToSlash(filepath.Clean(strings.TrimPrefix(allowed, "/")))
		if allowed == "." || allowed == "" {
			continue
		}
		if normalized == allowed || strings.HasPrefix(normalized, allowed+"/") {
			return nil
		}
	}
	return fmt.Errorf("path %q is outside the allowed mutation surfaces", pathValue)
}

func viewPath(path string, displayPath string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return viewDirectory(path, displayPath)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return formatWithLineNumbers(string(data), displayPath), nil
}

func viewDirectory(path string, displayPath string) (string, error) {
	var entries []string
	rootDepth := len(strings.Split(filepath.Clean(path), string(filepath.Separator)))
	err := filepath.WalkDir(path, func(current string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if current == path {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		depth := len(strings.Split(filepath.Clean(current), string(filepath.Separator))) - rootDepth
		if depth > 2 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(path, current)
		if err != nil {
			return err
		}
		workspacePath := strings.TrimSuffix(displayPath, "/")
		if workspacePath == "" {
			workspacePath = "/workspace"
		}
		entries = append(entries, filepath.ToSlash(filepath.Join(workspacePath, relative)))
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(entries)
	return fmt.Sprintf("workspace listing for %s:\n%s", displayPath, strings.Join(entries, "\n")), nil
}

func formatWithLineNumbers(content string, path string) string {
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return fmt.Sprintf("file %s is empty", path)
	}
	numbered := make([]string, 0, len(lines))
	for index, line := range lines {
		numbered = append(numbered, fmt.Sprintf("%6d\t%s", index+1, line))
	}
	return fmt.Sprintf("here's the result of viewing %s:\n%s", path, strings.Join(numbered, "\n"))
}

func requiredString(input map[string]any, key string) (string, error) {
	value, ok := input[key]
	if !ok {
		return "", fmt.Errorf("missing required field %q", key)
	}
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("field %q must be a non-empty string", key)
	}
	return text, nil
}
