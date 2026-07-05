package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agentbridge/agentbridge/internal/config"
	"github.com/agentbridge/agentbridge/internal/providers"
	"github.com/agentbridge/agentbridge/internal/session"
)

func TestDryRunPrintsSanitizedCommandAndDoesNotCreateSession(t *testing.T) {
	dir, binDir := setupTempWorkspace(t)
	writeFakeProvider(t, binDir, "claude", "ok")

	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{
		"dry-run",
		"--provider", "claude",
		"--mode", "research",
		"--prompt", `hello; rm -rf .`,
	})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v\n%s", err, out.String())
	}

	output := out.String()
	for _, want := range []string{
		"Provider CLI will be called: no",
		"Executable found: yes",
		"Arg 0: -p",
		"Arg 1: <prompt>",
		"API key required: no",
		"Artifacts would be saved under:",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, output)
		}
	}

	sessionEntries, err := os.ReadDir(filepath.Join(dir, ".agentbridge", "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sessionEntries) != 0 {
		t.Fatalf("dry-run created session entries: %d", len(sessionEntries))
	}
}

func TestSmokeTestPrintsPreviewBeforeConfirmation(t *testing.T) {
	_, binDir := setupTempWorkspace(t)
	writeFakeProvider(t, binDir, "claude", "ok")

	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader("no\n"))
	cmd.SetArgs([]string{
		"smoke-test",
		"--provider", "claude",
		"--prompt", "Say only: AgentBridge OK",
		"--timeout", "30s",
	})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v\n%s", err, out.String())
	}

	output := out.String()
	for _, want := range []string{
		"Smoke test will call the real provider CLI",
		"Provider: claude",
		"Executable: claude",
		"Arg 0: -p",
		"Arg 1: <prompt>",
		"Timeout: 30s",
		"Working directory:",
		"Smoke test cancelled.",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("smoke-test output missing %q:\n%s", want, output)
		}
	}
}

func TestInteractiveAskCreatesSessionWithDefaultModel(t *testing.T) {
	dir, binDir := setupTempWorkspace(t)
	writeFakeProvider(t, binDir, "claude", "interactive ok")

	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader("claude\n\nresearch\nhello interactive\n\n"))
	cmd.SetArgs([]string{"ask"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v\n%s", err, out.String())
	}

	sessions, err := session.NewStore(filepath.Join(dir, ".agentbridge", "sessions")).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 {
		t.Fatalf("sessions = %d, want 1", len(sessions))
	}
	resultPath := filepath.Join(sessions[0].Steps[0].Path, "provider-result.json")
	data, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatal(err)
	}
	var result providers.ProviderResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Model != "sonnet" {
		t.Fatalf("result.Model = %q, want sonnet", result.Model)
	}
}

func TestProfileResolutionAndExplicitOverride(t *testing.T) {
	cfg := config.Default()
	opts := askOptions{profile: "claude-sonnet", model: "opus", prompt: "hello"}

	resolved, err := applyAskProfile(cfg, opts)
	if err != nil {
		t.Fatalf("applyAskProfile returned error: %v", err)
	}
	if resolved.provider != "claude" {
		t.Fatalf("provider = %q, want claude", resolved.provider)
	}
	if resolved.model != "opus" {
		t.Fatalf("model = %q, want explicit override opus", resolved.model)
	}
	if resolved.mode != "research" {
		t.Fatalf("mode = %q, want research", resolved.mode)
	}
}

func TestMissingProfileReturnsFriendlyError(t *testing.T) {
	_, err := applyAskProfile(config.Default(), askOptions{profile: "missing"})
	if err == nil {
		t.Fatal("expected missing profile error")
	}
	if !strings.Contains(err.Error(), "profile \"missing\" is not configured") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSelectedProviderMissingConfigReturnsClearError(t *testing.T) {
	cfg := config.Default()
	delete(cfg.Providers, "claude")
	_, err := adapterFor(cfg, "claude", nil)
	if err == nil {
		t.Fatal("expected missing provider error")
	}
	if !strings.Contains(err.Error(), "provider \"claude\" is not configured") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSessionsAndShowExposeStepMetadata(t *testing.T) {
	dir, _ := setupTempWorkspace(t)
	paths, err := config.InitWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	store := session.NewStore(paths.Sessions)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	sess, err := store.Create("release readiness", now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.SaveStep(sess.ID, session.StepRecord{
		ID:       "review",
		Sequence: 1,
		Result: providers.ProviderResult{
			Provider:   "gemini",
			Model:      "gemini-pro",
			Mode:       "review",
			Success:    true,
			ExitCode:   0,
			Stdout:     "summary preview text",
			StartedAt:  now,
			FinishedAt: now.Add(time.Second),
		},
	}, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	var sessionsOut bytes.Buffer
	sessionsCmd := NewRootCommand()
	sessionsCmd.SetOut(&sessionsOut)
	sessionsCmd.SetErr(&sessionsOut)
	sessionsCmd.SetArgs([]string{"sessions"})
	if err := sessionsCmd.Execute(); err != nil {
		t.Fatalf("sessions returned error: %v\n%s", err, sessionsOut.String())
	}
	for _, want := range []string{"SESSION", "CREATED", "UPDATED", "STEPS", "LAST PROVIDER", "LAST MODE", "STATUS", "gemini", "review", "succeeded"} {
		if !strings.Contains(sessionsOut.String(), want) {
			t.Fatalf("sessions output missing %q:\n%s", want, sessionsOut.String())
		}
	}

	var showOut bytes.Buffer
	showCmd := NewRootCommand()
	showCmd.SetOut(&showOut)
	showCmd.SetErr(&showOut)
	showCmd.SetArgs([]string{"show", sess.ID})
	if err := showCmd.Execute(); err != nil {
		t.Fatalf("show returned error: %v\n%s", err, showOut.String())
	}
	for _, want := range []string{"Session:", "Steps", "Latest handoff context:", "Latest summary preview:", "summary preview text", "provider-result.json"} {
		if !strings.Contains(showOut.String(), want) {
			t.Fatalf("show output missing %q:\n%s", want, showOut.String())
		}
	}
}

func setupTempWorkspace(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}

	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("restore cwd: %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	return dir, binDir
}

func writeFakeProvider(t *testing.T, binDir string, name string, output string) {
	t.Helper()
	path := filepath.Join(binDir, name)
	content := "#!/bin/sh\nprintf '%s\\n' " + shellQuote(output) + "\n"
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
