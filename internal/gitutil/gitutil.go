package gitutil

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

type Snapshot struct {
	InsideRepo bool
	Status     string
	Diff       string
	Error      string
}

func Capture(ctx context.Context, dir string) Snapshot {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := runGit(ctx, dir, "rev-parse", "--is-inside-work-tree"); err != nil {
		return Snapshot{InsideRepo: false, Error: err.Error()}
	}

	status, statusErr := outputGit(ctx, dir, "status", "--short")
	diff, diffErr := outputGit(ctx, dir, "diff", "--no-ext-diff")
	snapshot := Snapshot{InsideRepo: true, Status: status, Diff: diff}
	if statusErr != nil {
		snapshot.Error = statusErr.Error()
	}
	if diffErr != nil && snapshot.Error == "" {
		snapshot.Error = diffErr.Error()
	}
	return snapshot
}

func FormatChangedFiles(before Snapshot, after Snapshot) string {
	var b strings.Builder
	if !after.InsideRepo {
		b.WriteString("Not inside a git repository.\n")
		return b.String()
	}
	b.WriteString("# Git Status Before\n\n")
	if strings.TrimSpace(before.Status) == "" {
		b.WriteString("No changes detected.\n")
	} else {
		b.WriteString(before.Status)
		if !strings.HasSuffix(before.Status, "\n") {
			b.WriteString("\n")
		}
	}
	b.WriteString("\n# Git Status After\n\n")
	if strings.TrimSpace(after.Status) == "" {
		b.WriteString("No changes detected.\n")
	} else {
		b.WriteString(after.Status)
		if !strings.HasSuffix(after.Status, "\n") {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func runGit(ctx context.Context, dir string, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	return cmd.Run()
}

func outputGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil && stderr.Len() > 0 {
		return stdout.String(), err
	}
	return stdout.String(), err
}
