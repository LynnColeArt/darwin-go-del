package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/LynnColeArt/darwin-go-del/internal/archive"
)

func TestMaterializeParentCreatesSnapshotAndWorkspace(t *testing.T) {
	t.Parallel()

	fixture, err := archive.LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}

	snapshot, err := MaterializeParent(MaterializeRequest{
		RunID:       "run_materialize_test",
		Agent:       fixture.Agent,
		ArtifactDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("materialize parent: %v", err)
	}

	for _, path := range []string{
		snapshot.AgentSpecPath,
		snapshot.PromptBundlePath,
		snapshot.ToolBundlePath,
		snapshot.WorkspaceManifestPath,
		snapshot.PolicyConfigPath,
		filepath.Join(snapshot.SnapshotRoot, "snapshot_manifest.json"),
		filepath.Join(snapshot.CandidateWorkspace, "README.md"),
		filepath.Join(snapshot.CandidateWorkspace, "go.mod"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected materialized file %s: %v", path, err)
		}
	}
}

func TestMaterializeParentFailsForMissingPromptBundle(t *testing.T) {
	t.Parallel()

	fixture, err := archive.LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	fixture.Agent.PromptBundleRef = filepath.Join(t.TempDir(), "missing_prompt_bundle.json")

	_, err = MaterializeParent(MaterializeRequest{
		RunID:       "run_materialize_invalid",
		Agent:       fixture.Agent,
		ArtifactDir: t.TempDir(),
	})
	if err == nil {
		t.Fatalf("expected materialization failure for missing prompt bundle")
	}
}
