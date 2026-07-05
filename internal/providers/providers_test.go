package providers

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestDefaultDefinitionsUseNonInteractiveBaselines(t *testing.T) {
	tests := []struct {
		name       string
		definition Definition
		wantArgs   []string
	}{
		{
			name:       "codex",
			definition: CodexDefinition(),
			wantArgs:   []string{"exec", "--sandbox", "workspace-write", "{{prompt}}"},
		},
		{
			name:       "claude",
			definition: ClaudeDefinition(),
			wantArgs:   []string{"-p", "{{prompt}}"},
		},
		{
			name:       "gemini",
			definition: GeminiDefinition(),
			wantArgs:   []string{"-p", "{{prompt}}"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.definition.TemplateArgs(), tt.wantArgs) {
				t.Fatalf("TemplateArgs() = %#v, want %#v", tt.definition.TemplateArgs(), tt.wantArgs)
			}
		})
	}
}

func TestRenderTemplateReplacesPromptPlaceholder(t *testing.T) {
	args, err := renderTemplate([]string{"exec", "{{prompt}}"}, ProviderRequest{
		Prompt: "Say only: AgentBridge OK",
	})
	if err != nil {
		t.Fatalf("renderTemplate returned error: %v", err)
	}
	if !reflect.DeepEqual(args, []string{"exec", "Say only: AgentBridge OK"}) {
		t.Fatalf("args = %#v", args)
	}
}

func TestRenderTemplateReplacesModelPlaceholderWhenConfigured(t *testing.T) {
	args, err := renderTemplate([]string{"--model", "{{model}}", "{{prompt}}"}, ProviderRequest{
		Model:  "sonnet",
		Prompt: "hello",
	})
	if err != nil {
		t.Fatalf("renderTemplate returned error: %v", err)
	}
	if !reflect.DeepEqual(args, []string{"--model", "sonnet", "hello"}) {
		t.Fatalf("args = %#v", args)
	}
}

func TestRenderTemplateRejectsMissingPlaceholderValue(t *testing.T) {
	_, err := renderTemplate([]string{"--model", "{{model}}", "{{prompt}}"}, ProviderRequest{
		Prompt: "hello",
	})
	if err == nil {
		t.Fatal("renderTemplate returned nil error for missing model value")
	}
}

func TestRenderTemplateRejectsUnknownPlaceholder(t *testing.T) {
	_, err := renderTemplate([]string{"{{unknown}}", "{{prompt}}"}, ProviderRequest{
		Prompt: "hello",
	})
	if err == nil {
		t.Fatal("renderTemplate returned nil error for unknown placeholder")
	}
}

func TestExecuteUsesWorkingDirectoryAndArgArrayWithoutShellInterpolation(t *testing.T) {
	var captured CommandRequest
	adapter := NewCLIAdapter(Definition{
		Name:       "codex",
		Executable: "codex",
		Args:       []string{"exec", "{{prompt}}"},
	}, RunnerFunc(func(_ context.Context, req CommandRequest) (CommandResult, error) {
		captured = req
		return CommandResult{ExitCode: 0, Stdout: "ok"}, nil
	}), func(string) (string, error) {
		return "/usr/local/bin/codex", nil
	})

	prompt := `hello; rm -rf . && echo "still one arg"`
	result := adapter.Execute(context.Background(), ProviderRequest{
		Provider:         "codex",
		Prompt:           prompt,
		WorkingDirectory: "/tmp/agentbridge-work",
	})

	if !result.Success {
		t.Fatalf("Success = false, error = %q", result.ErrorMessage)
	}
	if captured.Dir != "/tmp/agentbridge-work" {
		t.Fatalf("Dir = %q", captured.Dir)
	}
	if !reflect.DeepEqual(captured.Args, []string{"exec", prompt}) {
		t.Fatalf("Args = %#v, want prompt as a single argv element", captured.Args)
	}
}

func TestExecuteReportsUnavailableProviderWithoutRunningCommand(t *testing.T) {
	called := false
	adapter := NewCLIAdapter(Definition{
		Name:       "gemini",
		Executable: "gemini",
		Args:       []string{"-p", "{{prompt}}"},
	}, RunnerFunc(func(context.Context, CommandRequest) (CommandResult, error) {
		called = true
		return CommandResult{}, nil
	}), func(string) (string, error) {
		return "", errors.New("not found")
	})

	result := adapter.Execute(context.Background(), ProviderRequest{
		Provider: "gemini",
		Prompt:   "hello",
	})

	if result.Success {
		t.Fatal("Success = true, want false")
	}
	if called {
		t.Fatal("runner was called for unavailable executable")
	}
}

func TestCheckAvailabilityReportsMissingExecutable(t *testing.T) {
	adapter := NewCLIAdapter(Definition{
		Name:       "codex",
		Executable: "codex",
	}, RunnerFunc(func(context.Context, CommandRequest) (CommandResult, error) {
		return CommandResult{}, errors.New("should not run")
	}), func(string) (string, error) {
		return "", errors.New("not found")
	})

	availability := adapter.CheckAvailability(context.Background())
	if availability.Available {
		t.Fatal("Available = true, want false")
	}
	if availability.AuthMode != "CLI subscription login" {
		t.Fatalf("AuthMode = %q", availability.AuthMode)
	}
}

func TestCheckAvailabilityCapturesVersion(t *testing.T) {
	adapter := NewCLIAdapter(Definition{
		Name:            "claude",
		Executable:      "claude",
		VersionCommands: [][]string{{"--version"}},
	}, RunnerFunc(func(_ context.Context, req CommandRequest) (CommandResult, error) {
		if req.Executable != "/usr/local/bin/claude" {
			t.Fatalf("Executable = %q", req.Executable)
		}
		return CommandResult{ExitCode: 0, Stdout: "claude 1.2.3\n"}, nil
	}), func(string) (string, error) {
		return "/usr/local/bin/claude", nil
	})

	availability := adapter.CheckAvailability(context.Background())
	if !availability.Available {
		t.Fatal("Available = false, want true")
	}
	if availability.Version != "claude 1.2.3" {
		t.Fatalf("Version = %q", availability.Version)
	}
}
