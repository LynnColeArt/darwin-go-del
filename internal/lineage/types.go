package lineage

type Edge struct {
	EdgeID        string `json:"edge_id"`
	ParentAgentID string `json:"parent_agent_id"`
	ChildAgentID  string `json:"child_agent_id"`
	ProposalID    string `json:"proposal_id"`
	RunID         string `json:"run_id"`
	Relationship  string `json:"relationship_type"`
	CreatedAt     string `json:"created_at"`
}
