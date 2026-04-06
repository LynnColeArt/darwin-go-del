package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Runner interface {
	Run(ctx context.Context, req Request) (Result, error)
}

type DockerRunner struct {
	Binary string
}

func NewDockerRunner() *DockerRunner {
	return &DockerRunner{Binary: "docker"}
}

func (r *DockerRunner) Run(ctx context.Context, req Request) (Result, error) {
	if req.Command == "" {
		return Result{}, fmt.Errorf("sandbox command is required")
	}
	if req.Spec.ImageName == "" {
		return Result{}, fmt.Errorf("sandbox image is required")
	}

	binary := r.Binary
	if binary == "" {
		binary = "docker"
	}

	args := buildDockerArgs(req)
	cmd := exec.CommandContext(ctx, binary, args...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	startedAt := time.Now().UTC()
	err := cmd.Run()
	completedAt := time.Now().UTC()

	result := Result{
		Command:     req.Command,
		Duration:    completedAt.Sub(startedAt),
		Stdout:      stdout.String(),
		Stderr:      stderr.String(),
		StartedAt:   startedAt,
		CompletedAt: completedAt,
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, ctx.Err()
	}

	if err == nil {
		return result, nil
	}

	var exitErr *exec.ExitError
	if ok := errors.As(err, &exitErr); ok {
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}
	return result, err
}

func buildDockerArgs(req Request) []string {
	args := []string{"run", "--rm"}
	if req.RunID != "" {
		args = append(args, "--name", sanitizeContainerName(req.RunID))
	}
	if !req.Spec.NetworkEnabled {
		args = append(args, "--network", "none")
	}
	if req.Spec.CPUCount > 0 {
		args = append(args, "--cpus", strconv.Itoa(req.Spec.CPUCount))
	}
	if req.Spec.MemoryMB > 0 {
		args = append(args, "--memory", fmt.Sprintf("%dm", req.Spec.MemoryMB))
	}
	for _, mount := range req.Mounts {
		mode := "rw"
		if mount.ReadOnly {
			mode = "ro"
		}
		args = append(args, "-v", fmt.Sprintf("%s:%s:%s", mount.Source, mount.Target, mode))
	}
	for key, value := range req.Env {
		args = append(args, "-e", fmt.Sprintf("%s=%s", key, value))
	}
	if req.WorkDir != "" {
		args = append(args, "-w", req.WorkDir)
	}
	args = append(args, req.Spec.ImageName, "/bin/sh", "-lc", req.Command)
	return args
}

func sanitizeContainerName(value string) string {
	value = strings.ToLower(value)
	var builder strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		default:
			builder.WriteRune('-')
		}
	}
	name := strings.Trim(builder.String(), "-")
	if name == "" {
		return "dgm-run"
	}
	return name
}
