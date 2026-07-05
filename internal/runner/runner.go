package runner

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"

	"github.com/agentbridge/agentbridge/internal/providers"
)

type ExecRunner struct{}

func New() ExecRunner {
	return ExecRunner{}
}

func (ExecRunner) Run(ctx context.Context, request providers.CommandRequest) (providers.CommandResult, error) {
	started := time.Now().UTC()
	cmd := exec.CommandContext(ctx, request.Executable, request.Args...)
	cmd.Dir = request.Dir
	if request.Stdin != "" {
		cmd.Stdin = bytes.NewBufferString(request.Stdin)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	finished := time.Now().UTC()
	result := providers.CommandResult{
		ExitCode:   0,
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		StartedAt:  started,
		FinishedAt: finished,
	}

	if err == nil {
		return result, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return result, err
	}
	if ctx.Err() != nil {
		result.ExitCode = -1
		return result, ctx.Err()
	}
	result.ExitCode = -1
	return result, err
}
