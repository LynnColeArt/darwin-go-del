package archive

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func LoadSeedFixture(path string) (SeedFixture, error) {
	var fixture SeedFixture
	data, err := os.ReadFile(path)
	if err != nil {
		return fixture, err
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		return fixture, err
	}
	baseDir := filepath.Dir(path)
	fixture.Agent.PromptBundleRef = resolveFixturePath(baseDir, fixture.Agent.PromptBundleRef)
	fixture.Agent.ToolBundleRef = resolveFixturePath(baseDir, fixture.Agent.ToolBundleRef)
	fixture.Agent.WorkspaceManifestRef = resolveFixturePath(baseDir, fixture.Agent.WorkspaceManifestRef)
	fixture.Agent.PolicyConfigRef = resolveFixturePath(baseDir, fixture.Agent.PolicyConfigRef)
	return fixture, nil
}

func resolveFixturePath(baseDir, value string) string {
	if value == "" || filepath.IsAbs(value) {
		return value
	}
	return filepath.Clean(filepath.Join(baseDir, value))
}
