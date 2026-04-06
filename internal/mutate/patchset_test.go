package mutate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/archive"
)

func TestApplyPatchSetMutatesWorkspaceAndPromptBundle(t *testing.T) {
	t.Parallel()

	fixture, err := archive.LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	snapshot, err := agent.MaterializeParent(agent.MaterializeRequest{
		RunID:       "run_patchset_test",
		Agent:       fixture.Agent,
		ArtifactDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("materialize parent: %v", err)
	}

	application, err := ApplyPatchSet(snapshot, archive.MutationProposal{
		TargetSurfacesJSON: `["workspace","prompt_bundle"]`,
	}, PatchSet{
		Operations: []PatchOperation{
			{
				Op:   "replace_text",
				Path: "workspace/README.md",
				Old:  "seed candidate workspace fixture",
				New:  "mutated candidate workspace fixture",
			},
			{
				Op:   "replace_text",
				Path: "snapshot/prompts/reference.json",
				Old:  "explicit artifact capture.",
				New:  "explicit artifact capture and bounded reviewer passes.",
			},
		},
	})
	if err != nil {
		t.Fatalf("apply patch set: %v", err)
	}
	if !application.Applied || application.OperationCount != 2 {
		t.Fatalf("expected 2 applied operations, got %#v", application)
	}

	readmeBytes, err := os.ReadFile(filepath.Join(snapshot.CandidateWorkspace, "README.md"))
	if err != nil {
		t.Fatalf("read mutated README: %v", err)
	}
	if !strings.Contains(string(readmeBytes), "mutated candidate workspace fixture") {
		t.Fatalf("expected README mutation, got %q", string(readmeBytes))
	}
}

func TestApplyPatchSetRejectsFrozenPolicyPath(t *testing.T) {
	t.Parallel()

	fixture, err := archive.LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	snapshot, err := agent.MaterializeParent(agent.MaterializeRequest{
		RunID:       "run_patchset_invalid",
		Agent:       fixture.Agent,
		ArtifactDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("materialize parent: %v", err)
	}

	_, err = ApplyPatchSet(snapshot, archive.MutationProposal{
		TargetSurfacesJSON: `["policy"]`,
	}, PatchSet{
		Operations: []PatchOperation{
			{
				Op:      "write_file",
				Path:    "snapshot/policy/policy_config.json",
				Content: `{"policy_version":"mutated"}`,
			},
		},
	})
	if err == nil {
		t.Fatalf("expected frozen policy path validation failure")
	}
}

func TestApplyPatchSetRollsBackInvalidPromptBundle(t *testing.T) {
	t.Parallel()

	fixture, err := archive.LoadSeedFixture(filepath.Join("..", "..", "fixtures", "seed", "agent.json"))
	if err != nil {
		t.Fatalf("load seed fixture: %v", err)
	}
	snapshot, err := agent.MaterializeParent(agent.MaterializeRequest{
		RunID:       "run_patchset_invalid_prompt",
		Agent:       fixture.Agent,
		ArtifactDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("materialize parent: %v", err)
	}

	originalBytes, err := os.ReadFile(snapshot.PromptBundlePath)
	if err != nil {
		t.Fatalf("read original prompt bundle: %v", err)
	}

	_, err = ApplyPatchSet(snapshot, archive.MutationProposal{
		TargetSurfacesJSON: `["prompt_bundle"]`,
	}, PatchSet{
		Operations: []PatchOperation{
			{
				Op:      "write_file",
				Path:    "snapshot/prompts/reference.json",
				Content: "{not valid json",
			},
		},
	})
	if err == nil {
		t.Fatalf("expected invalid prompt bundle validation failure")
	}

	currentBytes, err := os.ReadFile(snapshot.PromptBundlePath)
	if err != nil {
		t.Fatalf("read prompt bundle after rollback: %v", err)
	}
	if string(currentBytes) != string(originalBytes) {
		t.Fatalf("expected prompt bundle rollback to restore original content")
	}
}
