package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/agentbridge/agentbridge/internal/providers"
)

func TestStoreWritesNormalizedStepArtifacts(t *testing.T) {
	root := t.TempDir()
	store := NewStore(root)
	now := time.Date(2026, 7, 5, 10, 30, 0, 0, time.UTC)

	sess, err := store.Create("review auth flow", now)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	result := providers.ProviderResult{
		Provider:    "codex",
		Model:       "gpt-5.5",
		Mode:        "review",
		Success:     true,
		ExitCode:    0,
		Stdout:      "looks good",
		StartedAt:   now,
		FinishedAt:  now.Add(time.Second),
		CommandUsed: "codex --model gpt-5.5",
	}
	step, err := store.SaveStep(sess.ID, StepRecord{
		ID:             "review",
		Sequence:       1,
		RequestPrompt:  "review auth flow",
		HandoffContext: "previous context",
		Result:         result,
		ChangedFiles:   "README.md\n",
		GitDiff:        "diff --git a/README.md b/README.md\n",
	}, now)
	if err != nil {
		t.Fatalf("SaveStep returned error: %v", err)
	}

	for _, name := range []string{
		"summary.md",
		"handoff-context.md",
		"provider-result.json",
		"raw-output.txt",
		"changed-files.txt",
		"git-diff.patch",
	} {
		if _, err := os.Stat(filepath.Join(step.Path, name)); err != nil {
			t.Fatalf("expected artifact %s: %v", name, err)
		}
	}
}
