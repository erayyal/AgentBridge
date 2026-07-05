package workflow

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadParsesSequentialWorkflow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "workflow.yml")
	content := []byte(`version: 1
name: handoff
steps:
  - id: research
    provider: claude
    model: sonnet
    mode: research
    prompt: inspect the repo
  - id: implement
    provider: codex
    model: gpt-5.5
    mode: write
    prompt: implement the plan
    input_from:
      - research
    continue_on_error: true
`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	wf, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if wf.Name != "handoff" {
		t.Fatalf("Name = %q, want handoff", wf.Name)
	}
	if len(wf.Steps) != 2 {
		t.Fatalf("len(Steps) = %d, want 2", len(wf.Steps))
	}
	step := wf.Steps[1]
	if step.ID != "implement" || step.Provider != "codex" || !step.ContinueOnError {
		t.Fatalf("unexpected parsed step: %+v", step)
	}
	if len(step.InputFrom) != 1 || step.InputFrom[0] != "research" {
		t.Fatalf("InputFrom = %#v, want [research]", step.InputFrom)
	}
}

func TestLoadRejectsStepWithoutProvider(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "workflow.yml")
	content := []byte(`version: 1
steps:
  - id: research
    mode: research
    prompt: inspect
`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load returned nil error for invalid workflow")
	}
}

func TestLoadDemoHandoffWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "demo-handoff.yml")
	wf, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if wf.Name != "demo-handoff" {
		t.Fatalf("Name = %q, want demo-handoff", wf.Name)
	}
	if len(wf.Steps) != 4 {
		t.Fatalf("len(Steps) = %d, want 4", len(wf.Steps))
	}
	if wf.Steps[0].Provider != "claude" || wf.Steps[1].Provider != "codex" || wf.Steps[2].Provider != "gemini" || wf.Steps[3].Provider != "claude" {
		t.Fatalf("unexpected providers: %#v", wf.Steps)
	}
}
