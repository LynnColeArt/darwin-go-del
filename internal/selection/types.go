package selection

import "github.com/LynnColeArt/darwin-go-del/internal/archive"

type Candidate struct {
	AgentID         string  `json:"agent_id"`
	ArchiveEntryID  string  `json:"archive_entry_id"`
	SelectionWeight float64 `json:"selection_weight"`
	QualityScore    float64 `json:"quality_score"`
	NoveltyScore    float64 `json:"novelty_score"`
	AdmittedAt      string  `json:"admitted_at"`
}

type ScoreBreakdown struct {
	SelectionWeight float64 `json:"selection_weight"`
	QualityScore    float64 `json:"quality_score"`
	NoveltyScore    float64 `json:"novelty_score"`
	LineageDepth    int     `json:"lineage_depth"`
	AdmittedAt      string  `json:"admitted_at"`
}

type ParentSelection struct {
	Candidate Candidate               `json:"candidate"`
	Entry     archive.ArchiveEntry    `json:"entry"`
	Score     ScoreBreakdown          `json:"score"`
	Record    archive.SelectionRecord `json:"record"`
}

type NoveltyBreakdown struct {
	TargetSurfaceCount  int      `json:"target_surface_count"`
	TargetSurfaces      []string `json:"target_surfaces,omitempty"`
	PatchOperationCount int      `json:"patch_operation_count"`
	NoveltyScore        float64  `json:"novelty_score"`
}

type AdmissionResult struct {
	Decision             archive.ArchiveDecision `json:"decision"`
	ArchiveEntry         *archive.ArchiveEntry   `json:"archive_entry,omitempty"`
	QualityScore         float64                 `json:"quality_score"`
	NoveltyScore         float64                 `json:"novelty_score"`
	SelectionWeight      float64                 `json:"selection_weight"`
	LineagePathJSON      string                  `json:"lineage_path_json"`
	BenchmarkSummaryJSON string                  `json:"benchmark_summary_json"`
	RunStatus            string                  `json:"run_status"`
	Reason               string                  `json:"reason"`
}
