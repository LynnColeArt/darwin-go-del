package benchmark

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/sandbox"
)

type Runner interface {
	Evaluate(ctx context.Context, req Request) (Report, error)
}

type Request struct {
	RunID         string
	SuiteName     string
	WorkspacePath string
	ArtifactDir   string
	SnapshotRoot  string
	SandboxSpec   sandbox.Spec
	Tasks         []TaskSpec
}

type CommandRunner struct {
	Sandbox sandbox.Runner
}

func (r *CommandRunner) Evaluate(ctx context.Context, req Request) (Report, error) {
	if len(req.Tasks) == 0 {
		return Report{}, fmt.Errorf("benchmark tasks are required")
	}
	if req.WorkspacePath == "" {
		return Report{}, fmt.Errorf("workspace path is required")
	}
	if req.ArtifactDir == "" {
		return Report{}, fmt.Errorf("artifact dir is required")
	}
	if r.Sandbox == nil {
		return Report{}, fmt.Errorf("sandbox runner is required")
	}

	evaluationDir := filepath.Join(req.ArtifactDir, "runs", req.RunID, "evaluation")
	if err := os.MkdirAll(evaluationDir, 0o755); err != nil {
		return Report{}, err
	}

	report := Report{
		RunID:       req.RunID,
		SuiteName:   req.SuiteName,
		StartedAt:   time.Now().UTC(),
		TaskResults: make([]TaskResult, 0, len(req.Tasks)),
	}

	var stdoutSections []string
	var stderrSections []string
	resolvedCount := 0
	for index, task := range req.Tasks {
		taskCtx := ctx
		var cancel context.CancelFunc
		if req.SandboxSpec.TimeoutSeconds > 0 {
			taskCtx, cancel = context.WithTimeout(ctx, time.Duration(req.SandboxSpec.TimeoutSeconds)*time.Second)
		}
		result, err := r.Sandbox.Run(taskCtx, sandbox.Request{
			RunID: req.RunID + "-" + task.TaskID,
			Spec:  req.SandboxSpec,
			Mounts: []sandbox.Mount{
				{Source: req.WorkspacePath, Target: "/workspace", ReadOnly: false},
			},
			WorkDir: "/workspace",
			Command: task.Command,
		})
		if cancel != nil {
			cancel()
		}
		if err != nil && !result.TimedOut {
			return Report{}, err
		}

		stdoutPath := filepath.Join(evaluationDir, fmt.Sprintf("task_%02d_%s.stdout.log", index, sanitizeTaskID(task.TaskID)))
		stderrPath := filepath.Join(evaluationDir, fmt.Sprintf("task_%02d_%s.stderr.log", index, sanitizeTaskID(task.TaskID)))
		if err := os.WriteFile(stdoutPath, []byte(result.Stdout), 0o644); err != nil {
			return Report{}, err
		}
		if err := os.WriteFile(stderrPath, []byte(result.Stderr), 0o644); err != nil {
			return Report{}, err
		}

		taskResult := TaskResult{
			TaskID:     task.TaskID,
			Command:    task.Command,
			Resolved:   err == nil && result.ExitCode == 0 && !result.TimedOut,
			ExitCode:   result.ExitCode,
			TimedOut:   result.TimedOut,
			Duration:   result.Duration,
			StdoutPath: stdoutPath,
			StderrPath: stderrPath,
		}
		if taskResult.Resolved {
			resolvedCount++
		} else if result.TimedOut {
			taskResult.FailureReason = "timed_out"
		} else if result.ExitCode != 0 {
			taskResult.FailureReason = fmt.Sprintf("exit_code_%d", result.ExitCode)
		}
		report.TaskResults = append(report.TaskResults, taskResult)
		stdoutSections = append(stdoutSections, fmt.Sprintf("## %s\n%s", task.TaskID, result.Stdout))
		stderrSections = append(stderrSections, fmt.Sprintf("## %s\n%s", task.TaskID, result.Stderr))
	}

	report.CompletedAt = time.Now().UTC()
	report.StdoutPath = filepath.Join(evaluationDir, "stdout.log")
	report.StderrPath = filepath.Join(evaluationDir, "stderr.log")
	report.ReportPath = filepath.Join(evaluationDir, "report.json")
	report.MetadataPath = filepath.Join(evaluationDir, "metadata.json")

	if err := os.WriteFile(report.StdoutPath, []byte(strings.Join(stdoutSections, "\n\n")), 0o644); err != nil {
		return Report{}, err
	}
	if err := os.WriteFile(report.StderrPath, []byte(strings.Join(stderrSections, "\n\n")), 0o644); err != nil {
		return Report{}, err
	}

	report.Summary = buildSummary(req.SuiteName, report.TaskResults, "")
	if err := writeJSON(report.ReportPath, report); err != nil {
		return Report{}, err
	}
	if err := writeJSON(report.MetadataPath, map[string]any{
		"run_id":         req.RunID,
		"suite_name":     req.SuiteName,
		"workspace_path": req.WorkspacePath,
		"snapshot_root":  req.SnapshotRoot,
		"task_count":     len(req.Tasks),
		"resolved_count": resolvedCount,
		"completed_at":   report.CompletedAt,
		"artifact_dir":   evaluationDir,
		"sandbox_spec":   req.SandboxSpec,
	}); err != nil {
		return Report{}, err
	}
	return report, nil
}

func buildSummary(suiteName string, taskResults []TaskResult, artifactRef string) Summary {
	summary := Summary{
		SuiteName:   suiteName,
		TaskCount:   len(taskResults),
		ArtifactRef: artifactRef,
	}
	for _, task := range taskResults {
		if task.Resolved {
			summary.ResolvedCount++
			summary.ResolvedIDs = append(summary.ResolvedIDs, task.TaskID)
			continue
		}
		summary.UnresolvedIDs = append(summary.UnresolvedIDs, task.TaskID)
	}
	if summary.TaskCount > 0 {
		summary.AccuracyScore = float64(summary.ResolvedCount) / float64(summary.TaskCount)
	}
	return summary
}

func sanitizeTaskID(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, " ", "_")
	value = strings.ReplaceAll(value, "/", "_")
	if value == "" {
		return "task"
	}
	return value
}

func writeJSON(path string, value any) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
