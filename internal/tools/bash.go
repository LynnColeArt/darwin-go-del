package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
)

type BashTool struct {
	WorkspaceRoot string
	Runner        sandbox.Runner
	SpecConfig    sandbox.Spec
	Mounts        []sandbox.Mount
	WorkDir       string
}

func (t *BashTool) Spec() Spec {
	return Spec{
		Name:        "bash",
		Description: "Run a bash command inside the sandboxed candidate workspace mounted at /workspace.",
		ReadOnly:    false,
		InputSchema: InputSchema{
			Type: "object",
			Properties: map[string]Property{
				"command": {
					Type:        "string",
					Description: "The bash command to run inside the workspace sandbox.",
				},
			},
			Required: []string{"command"},
		},
	}
}

func (t *BashTool) Invoke(ctx context.Context, input map[string]any) (Result, error) {
	command, err := requiredString(input, "command")
	if err != nil {
		return Result{}, err
	}
	if t.WorkspaceRoot == "" {
		return Result{}, fmt.Errorf("workspace root is required")
	}
	if t.Runner == nil {
		return Result{}, fmt.Errorf("sandbox runner is required")
	}

	runResult, runErr := t.Runner.Run(ctx, sandbox.Request{
		RunID:   "tool-bash",
		Spec:    t.SpecConfig,
		WorkDir: t.resolveWorkDir(),
		Command: command,
		Mounts:  t.resolveMounts(),
	})

	output := strings.TrimSpace(runResult.Stdout)
	stderr := strings.TrimSpace(runResult.Stderr)
	if stderr != "" {
		if output != "" {
			output += "\n"
		}
		output += "Error:\n" + stderr
	}
	if runResult.TimedOut {
		if output != "" {
			output += "\n"
		}
		output += "Error:\ncommand timed out"
	}
	if runErr != nil && !runResult.TimedOut {
		return Result{}, runErr
	}

	return Result{
		Output: output,
		Metadata: map[string]any{
			"exit_code":   runResult.ExitCode,
			"timed_out":   runResult.TimedOut,
			"duration_ms": runResult.Duration.Milliseconds(),
		},
	}, nil
}

func (t *BashTool) resolveMounts() []sandbox.Mount {
	if len(t.Mounts) > 0 {
		return append([]sandbox.Mount(nil), t.Mounts...)
	}
	return []sandbox.Mount{
		{Source: t.WorkspaceRoot, Target: "/workspace", ReadOnly: false},
	}
}

func (t *BashTool) resolveWorkDir() string {
	if strings.TrimSpace(t.WorkDir) != "" {
		return t.WorkDir
	}
	return "/workspace"
}
