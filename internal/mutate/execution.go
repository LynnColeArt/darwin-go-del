package mutate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/archive"
)

type DiffArtifact struct {
	DiffPath     string   `json:"diff_path,omitempty"`
	Format       string   `json:"format,omitempty"`
	ChangedPaths []string `json:"changed_paths,omitempty"`
	ChangeCount  int      `json:"change_count"`
}

func captureMutationBaseline(snapshot agent.SnapshotManifest, targetSurfaces []string, artifactDir string) (string, error) {
	baselineRoot := filepath.Join(artifactDir, "baselines", snapshot.RunID)
	if err := os.RemoveAll(baselineRoot); err != nil {
		return "", err
	}
	if err := os.MkdirAll(baselineRoot, 0o755); err != nil {
		return "", err
	}
	if err := copyMutationSurfaces(snapshot, targetSurfaces, baselineRoot); err != nil {
		return "", err
	}
	return baselineRoot, nil
}

func copyMutationSurfaces(snapshot agent.SnapshotManifest, targetSurfaces []string, destinationRoot string) error {
	relativePaths, err := allowedMutationPaths(snapshot, targetSurfaces)
	if err != nil {
		return err
	}
	for _, relPath := range relativePaths {
		sourcePath := filepath.Join(snapshot.RunRoot, filepath.FromSlash(relPath))
		targetPath := filepath.Join(destinationRoot, filepath.FromSlash(relPath))
		if err := copyPath(sourcePath, targetPath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
	}
	return nil
}

func restoreMutationBaseline(snapshot agent.SnapshotManifest, targetSurfaces []string, baselineRoot string) error {
	relativePaths, err := allowedMutationPaths(snapshot, targetSurfaces)
	if err != nil {
		return err
	}
	sort.SliceStable(relativePaths, func(i, j int) bool {
		return strings.Count(relativePaths[i], "/") < strings.Count(relativePaths[j], "/")
	})
	for _, relPath := range relativePaths {
		targetPath := filepath.Join(snapshot.RunRoot, filepath.FromSlash(relPath))
		if err := os.RemoveAll(targetPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		sourcePath := filepath.Join(baselineRoot, filepath.FromSlash(relPath))
		if err := copyPath(sourcePath, targetPath); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func computeMutationDiff(snapshot agent.SnapshotManifest, targetSurfaces []string, baselineRoot, artifactPath string) (DiffArtifact, error) {
	currentRoot, err := os.MkdirTemp("", "dgm-mutation-current-*")
	if err != nil {
		return DiffArtifact{}, err
	}
	defer os.RemoveAll(currentRoot)

	if err := copyMutationSurfaces(snapshot, targetSurfaces, currentRoot); err != nil {
		return DiffArtifact{}, err
	}

	changedPaths, err := compareTrees(baselineRoot, currentRoot)
	if err != nil {
		return DiffArtifact{}, err
	}
	diffText, format, err := renderDiffArtifact(baselineRoot, currentRoot, changedPaths)
	if err != nil {
		return DiffArtifact{}, err
	}
	if err := os.MkdirAll(filepath.Dir(artifactPath), 0o755); err != nil {
		return DiffArtifact{}, err
	}
	if err := os.WriteFile(artifactPath, []byte(diffText), 0o644); err != nil {
		return DiffArtifact{}, err
	}

	return DiffArtifact{
		DiffPath:     artifactPath,
		Format:       format,
		ChangedPaths: changedPaths,
		ChangeCount:  len(changedPaths),
	}, nil
}

func validateMutationOutcome(snapshot agent.SnapshotManifest, targetSurfaces, changedPaths []string) error {
	absolutePaths := make([]string, 0, len(changedPaths))
	for _, relPath := range changedPaths {
		allowed, err := isAllowedMutationPath(snapshot, targetSurfaces, relPath)
		if err != nil {
			return err
		}
		if !allowed {
			return fmt.Errorf("mutation changed %q outside the allowed mutation surfaces", relPath)
		}
		absolutePaths = append(absolutePaths, filepath.Join(snapshot.RunRoot, filepath.FromSlash(relPath)))
	}
	return validatePatchedSnapshot(snapshot, absolutePaths)
}

func loadMutatedAgentSnapshot(path string) (archive.AgentSnapshot, error) {
	var spec archive.AgentSnapshot
	data, err := os.ReadFile(path)
	if err != nil {
		return archive.AgentSnapshot{}, err
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		return archive.AgentSnapshot{}, err
	}
	return spec, nil
}

func writeSnapshotManifest(snapshot agent.SnapshotManifest) error {
	path := filepath.Join(snapshot.SnapshotRoot, "snapshot_manifest.json")
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(snapshot)
}

func compareTrees(leftRoot, rightRoot string) ([]string, error) {
	leftFiles, err := collectTree(leftRoot)
	if err != nil {
		return nil, err
	}
	rightFiles, err := collectTree(rightRoot)
	if err != nil {
		return nil, err
	}

	changedSet := make(map[string]struct{})
	for relPath, leftBytes := range leftFiles {
		rightBytes, ok := rightFiles[relPath]
		if !ok || !bytes.Equal(leftBytes, rightBytes) {
			changedSet[relPath] = struct{}{}
		}
	}
	for relPath := range rightFiles {
		if _, ok := leftFiles[relPath]; !ok {
			changedSet[relPath] = struct{}{}
		}
	}

	changedPaths := make([]string, 0, len(changedSet))
	for relPath := range changedSet {
		changedPaths = append(changedPaths, filepath.ToSlash(relPath))
	}
	sort.Strings(changedPaths)
	return changedPaths, nil
}

func collectTree(root string) (map[string][]byte, error) {
	files := make(map[string][]byte)
	info, err := os.Stat(root)
	if os.IsNotExist(err) {
		return files, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		data, err := os.ReadFile(root)
		if err != nil {
			return nil, err
		}
		files[filepath.Base(root)] = data
		return files, nil
	}

	if err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[relPath] = data
		return nil
	}); err != nil {
		return nil, err
	}

	return files, nil
}

func renderDiffArtifact(leftRoot, rightRoot string, changedPaths []string) (string, string, error) {
	if len(changedPaths) == 0 {
		return "# no mutable-surface changes detected\n", "summary", nil
	}

	cmd := exec.Command("git", "diff", "--no-index", "--binary", "--", leftRoot, rightRoot)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return string(output), "git-diff", nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return string(output), "git-diff", nil
	}

	lines := make([]string, 0, len(changedPaths)+1)
	lines = append(lines, "# mutable-surface change summary")
	for _, relPath := range changedPaths {
		lines = append(lines, relPath)
	}
	return strings.Join(lines, "\n") + "\n", "summary", nil
}

func copyPath(sourcePath, targetPath string) error {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return copyDir(sourcePath, targetPath)
	}
	return copyFile(sourcePath, targetPath)
}

func copyDir(sourceDir, targetDir string) error {
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}
	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}
		targetPath := filepath.Join(targetDir, relPath)
		if info.IsDir() {
			return os.MkdirAll(targetPath, 0o755)
		}
		return copyFile(path, targetPath)
	})
}

func copyFile(sourcePath, targetPath string) error {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer targetFile.Close()

	if _, err := io.Copy(targetFile, sourceFile); err != nil {
		return err
	}
	return targetFile.Close()
}
