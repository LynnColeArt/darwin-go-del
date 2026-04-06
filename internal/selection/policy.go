package selection

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/archive"
)

const (
	ParentSelectionPolicy  = "weight_quality_recency_v1"
	ArchiveAdmissionPolicy = "benchmark_gate_v1"
	minNoveltyForSidegrade = 0.25
)

type proposalArtifact struct {
	TargetSurfaces []string `json:"target_surfaces"`
	PatchSet       struct {
		Operations []struct{} `json:"operations"`
	} `json:"patch_set"`
	PatchApplication struct {
		OperationCount int `json:"operation_count"`
	} `json:"patch_application"`
	DiffArtifact struct {
		ChangeCount int `json:"change_count"`
	} `json:"diff_artifact"`
}

func SelectParent(entries []archive.ArchiveEntry, selectionID, runGroupID string, selectedAt time.Time) (ParentSelection, error) {
	if len(entries) == 0 {
		return ParentSelection{}, fmt.Errorf("no archive entries available for parent selection")
	}

	sorted := append([]archive.ArchiveEntry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool {
		left := sorted[i]
		right := sorted[j]
		if left.SelectionWeight != right.SelectionWeight {
			return left.SelectionWeight > right.SelectionWeight
		}
		if left.QualityScore != right.QualityScore {
			return left.QualityScore > right.QualityScore
		}
		if left.AdmittedAt != right.AdmittedAt {
			return left.AdmittedAt > right.AdmittedAt
		}
		return left.AgentID < right.AgentID
	})

	chosen := sorted[0]
	lineageDepth := 0
	if path, err := decodeLineagePath(chosen.LineagePath); err == nil && len(path) > 0 {
		lineageDepth = len(path) - 1
	}
	score := ScoreBreakdown{
		SelectionWeight: chosen.SelectionWeight,
		QualityScore:    chosen.QualityScore,
		NoveltyScore:    chosen.NoveltyScore,
		LineageDepth:    lineageDepth,
		AdmittedAt:      chosen.AdmittedAt,
	}
	scoreJSON, err := json.Marshal(score)
	if err != nil {
		return ParentSelection{}, fmt.Errorf("marshal selection score: %w", err)
	}

	return ParentSelection{
		Candidate: Candidate{
			AgentID:         chosen.AgentID,
			ArchiveEntryID:  chosen.ArchiveEntryID,
			SelectionWeight: chosen.SelectionWeight,
			QualityScore:    chosen.QualityScore,
			NoveltyScore:    chosen.NoveltyScore,
			AdmittedAt:      chosen.AdmittedAt,
		},
		Entry: chosen,
		Score: score,
		Record: archive.SelectionRecord{
			SelectionID:        selectionID,
			SelectedAgentID:    chosen.AgentID,
			ArchiveEntryID:     chosen.ArchiveEntryID,
			SelectionPolicy:    ParentSelectionPolicy,
			SelectionScoreJSON: string(scoreJSON),
			RunGroupID:         runGroupID,
			SelectedAt:         selectedAt.UTC().Format(time.RFC3339),
		},
	}, nil
}

func QualityScore(evaluation archive.EvaluationResult) float64 {
	if evaluation.BenchmarkScore < 0 {
		return 0
	}
	if evaluation.BenchmarkScore > 1 {
		return 1
	}
	return evaluation.BenchmarkScore
}

func NoveltyScore(proposal archive.MutationProposal) (NoveltyBreakdown, error) {
	targetSurfaces, err := decodeTargetSurfaces(proposal.TargetSurfacesJSON)
	if err != nil {
		return NoveltyBreakdown{}, fmt.Errorf("decode target surfaces: %w", err)
	}

	artifact := proposalArtifact{}
	if proposal.ProposalTextRef != "" {
		data, readErr := os.ReadFile(proposal.ProposalTextRef)
		if readErr != nil {
			return NoveltyBreakdown{}, fmt.Errorf("read proposal artifact: %w", readErr)
		}
		if err := json.Unmarshal(data, &artifact); err != nil {
			return NoveltyBreakdown{}, fmt.Errorf("decode proposal artifact: %w", err)
		}
	}

	patchCount := artifact.PatchApplication.OperationCount
	if patchCount == 0 {
		patchCount = len(artifact.PatchSet.Operations)
	}
	if patchCount == 0 {
		patchCount = artifact.DiffArtifact.ChangeCount
	}

	uniqueSurfaces := dedupeStrings(targetSurfaces)
	surfaceScore := minFloat(0.45, 0.15*float64(len(uniqueSurfaces)))
	patchScore := minFloat(0.45, 0.10*float64(minInt(maxInt(patchCount, 0), 4)))

	diversityBonus := 0.0
	switch {
	case len(uniqueSurfaces) >= 2:
		diversityBonus = 0.10
	case len(uniqueSurfaces) == 1:
		diversityBonus = 0.05
	}

	return NoveltyBreakdown{
		TargetSurfaceCount:  len(uniqueSurfaces),
		TargetSurfaces:      uniqueSurfaces,
		PatchOperationCount: patchCount,
		NoveltyScore:        minFloat(1, surfaceScore+patchScore+diversityBonus),
	}, nil
}

func DecideAdmission(
	parent archive.ArchiveEntry,
	candidateRun archive.CandidateRun,
	evaluation archive.EvaluationResult,
	proposal archive.MutationProposal,
	decidedAt time.Time,
) (AdmissionResult, error) {
	quality := QualityScore(evaluation)
	novelty, err := NoveltyScore(proposal)
	if err != nil {
		return AdmissionResult{}, err
	}

	reject := func(reason string) AdmissionResult {
		return AdmissionResult{
			Decision: archive.ArchiveDecision{
				DecisionID:       "decision_" + candidateRun.RunID,
				RunID:            candidateRun.RunID,
				CandidateAgentID: candidateRun.CandidateAgentID,
				Decision:         "reject",
				Reason:           reason,
				PolicyVersion:    ArchiveAdmissionPolicy,
				DecidedAt:        decidedAt.UTC().Format(time.RFC3339),
			},
			QualityScore:    quality,
			NoveltyScore:    novelty.NoveltyScore,
			RunStatus:       "rejected",
			Reason:          reason,
			LineagePathJSON: parent.LineagePath,
		}
	}

	if evaluation.RunID == "" || evaluation.ArtifactManifestID == "" || strings.TrimSpace(evaluation.BenchmarkBreakdown) == "" {
		return reject("benchmark evidence or artifact capture is incomplete"), nil
	}
	if !evaluation.SafetyPassed {
		return reject("sandbox safety checks did not pass"), nil
	}
	if touchesFrozenSurface(novelty.TargetSurfaces) {
		return reject("proposal targeted frozen governance surfaces"), nil
	}
	if quality < parent.QualityScore {
		return reject(fmt.Sprintf("benchmark score regressed from %.3f to %.3f", parent.QualityScore, quality)), nil
	}

	lineagePathJSON, err := extendLineagePath(parent.LineagePath, candidateRun.CandidateAgentID)
	if err != nil {
		return AdmissionResult{}, err
	}

	admitReason := ""
	switch {
	case quality > parent.QualityScore:
		admitReason = fmt.Sprintf("benchmark score improved from %.3f to %.3f", parent.QualityScore, quality)
	case novelty.NoveltyScore >= minNoveltyForSidegrade:
		admitReason = fmt.Sprintf("benchmark score held at %.3f with novelty %.3f", quality, novelty.NoveltyScore)
	default:
		return reject(fmt.Sprintf("benchmark score held at %.3f but novelty %.3f was below %.2f", quality, novelty.NoveltyScore, minNoveltyForSidegrade)), nil
	}

	depth, err := lineageDepth(lineagePathJSON)
	if err != nil {
		return AdmissionResult{}, err
	}
	selectionWeight := SelectionWeight(quality, novelty.NoveltyScore, depth)
	entry := &archive.ArchiveEntry{
		ArchiveEntryID:   "archive_" + candidateRun.CandidateAgentID,
		AgentID:          candidateRun.CandidateAgentID,
		EvaluationID:     evaluation.EvaluationID,
		QualityScore:     quality,
		NoveltyScore:     novelty.NoveltyScore,
		SelectionWeight:  selectionWeight,
		BenchmarkSummary: evaluation.BenchmarkBreakdown,
		LineagePath:      lineagePathJSON,
		AdmittedAt:       decidedAt.UTC().Format(time.RFC3339),
	}

	return AdmissionResult{
		Decision: archive.ArchiveDecision{
			DecisionID:       "decision_" + candidateRun.RunID,
			RunID:            candidateRun.RunID,
			CandidateAgentID: candidateRun.CandidateAgentID,
			Decision:         "admit",
			Reason:           admitReason,
			PolicyVersion:    ArchiveAdmissionPolicy,
			DecidedAt:        decidedAt.UTC().Format(time.RFC3339),
		},
		ArchiveEntry:         entry,
		QualityScore:         quality,
		NoveltyScore:         novelty.NoveltyScore,
		SelectionWeight:      selectionWeight,
		LineagePathJSON:      lineagePathJSON,
		BenchmarkSummaryJSON: evaluation.BenchmarkBreakdown,
		RunStatus:            "admitted",
		Reason:               admitReason,
	}, nil
}

func SelectionWeight(quality, novelty float64, lineageDepth int) float64 {
	return 0.5 + (1.5 * quality) + (0.5 * novelty) + (0.05 * float64(minInt(lineageDepth, 4)))
}

func decodeTargetSurfaces(value string) ([]string, error) {
	var surfaces []string
	if err := json.Unmarshal([]byte(value), &surfaces); err != nil {
		return nil, err
	}
	return surfaces, nil
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func touchesFrozenSurface(values []string) bool {
	for _, value := range values {
		switch value {
		case "policy_config", "sandbox_policy", "governor", "archive_law":
			return true
		}
	}
	return false
}

func decodeLineagePath(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	var lineage []string
	if err := json.Unmarshal([]byte(value), &lineage); err != nil {
		return nil, fmt.Errorf("decode lineage path: %w", err)
	}
	return lineage, nil
}

func extendLineagePath(parentPathJSON, childAgentID string) (string, error) {
	lineage, err := decodeLineagePath(parentPathJSON)
	if err != nil {
		return "", err
	}
	lineage = append(lineage, childAgentID)
	data, err := json.Marshal(lineage)
	if err != nil {
		return "", fmt.Errorf("marshal lineage path: %w", err)
	}
	return string(data), nil
}

func lineageDepth(lineagePathJSON string) (int, error) {
	lineage, err := decodeLineagePath(lineagePathJSON)
	if err != nil {
		return 0, err
	}
	if len(lineage) == 0 {
		return 0, nil
	}
	return len(lineage) - 1, nil
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func minFloat(left, right float64) float64 {
	if left < right {
		return left
	}
	return right
}
