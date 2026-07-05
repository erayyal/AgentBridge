package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultProviderModelSuggestions(t *testing.T) {
	cfg := Default()

	tests := []struct {
		provider     string
		defaultModel string
		suggestions  []string
	}{
		{provider: "claude", defaultModel: "sonnet", suggestions: []string{"sonnet", "opus", "haiku"}},
		{provider: "codex", defaultModel: "gpt-5.5", suggestions: []string{"gpt-5.5", "gpt-5-codex"}},
		{provider: "gemini", defaultModel: "gemini-pro", suggestions: []string{"gemini-pro", "gemini-2.5-pro"}},
	}

	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			def := cfg.Providers[tt.provider]
			if def.DefaultModel != tt.defaultModel {
				t.Fatalf("DefaultModel = %q, want %q", def.DefaultModel, tt.defaultModel)
			}
			if len(def.SuggestedModels) != len(tt.suggestions) {
				t.Fatalf("SuggestedModels = %#v", def.SuggestedModels)
			}
			for i, want := range tt.suggestions {
				if def.SuggestedModels[i] != want {
					t.Fatalf("SuggestedModels[%d] = %q, want %q", i, def.SuggestedModels[i], want)
				}
			}
		})
	}
}

func TestValidateSuccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}

	result, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile returned error: %v", err)
	}
	if !result.Valid {
		t.Fatalf("Valid = false, errors = %#v", result.Errors)
	}
	if result.ProviderCount != 3 {
		t.Fatalf("ProviderCount = %d, want 3", result.ProviderCount)
	}
}

func TestValidateInvalidJSONIncludesPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{ invalid json"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := ValidateFile(path)
	if err == nil {
		t.Fatal("ValidateFile returned nil error for invalid JSON")
	}
	if result.Valid {
		t.Fatal("Valid = true for invalid JSON")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("error %q does not include path %q", err.Error(), path)
	}
}

func TestValidateWarnsForUnknownProviderName(t *testing.T) {
	cfg := Default()
	def := cfg.Providers["claude"]
	def.Name = "local-claude"
	cfg.Providers["local-claude"] = def
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}

	result, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile returned error: %v", err)
	}
	if !result.Valid {
		t.Fatalf("Valid = false, errors = %#v", result.Errors)
	}
	if len(result.Warnings) == 0 {
		t.Fatal("expected warning for unknown provider")
	}
}
