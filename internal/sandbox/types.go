package sandbox

import "time"

type Spec struct {
	ImageName      string `json:"image_name"`
	NetworkEnabled bool   `json:"network_enabled"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	CPUCount       int    `json:"cpu_count"`
	MemoryMB       int    `json:"memory_mb"`
}

type Mount struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"read_only"`
}

type Request struct {
	RunID   string            `json:"run_id"`
	Spec    Spec              `json:"spec"`
	WorkDir string            `json:"work_dir"`
	Command string            `json:"command"`
	Mounts  []Mount           `json:"mounts,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

type Result struct {
	Command     string        `json:"command"`
	ExitCode    int           `json:"exit_code"`
	TimedOut    bool          `json:"timed_out"`
	Duration    time.Duration `json:"duration"`
	Stdout      string        `json:"stdout"`
	Stderr      string        `json:"stderr"`
	StartedAt   time.Time     `json:"started_at"`
	CompletedAt time.Time     `json:"completed_at"`
}
