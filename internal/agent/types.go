package agent

type Snapshot struct {
	AgentID       string `json:"agent_id"`
	ParentAgentID string `json:"parent_agent_id"`
	Generation    int    `json:"generation"`
}
