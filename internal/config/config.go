package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/agentbridge/agentbridge/internal/providers"
)

const (
	AppDirName    = ".agentbridge"
	ConfigName    = "config.json"
	UsageFileName = "usage.json"
)

type Config struct {
	Version   int                             `json:"version"`
	AuthMode  string                          `json:"auth_mode"`
	Providers map[string]providers.Definition `json:"providers"`
	Profiles  map[string]Profile              `json:"profiles,omitempty"`
}

type Profile struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`
	Mode     string `json:"mode,omitempty"`
}

type ValidationResult struct {
	Path          string   `json:"path"`
	Valid         bool     `json:"valid"`
	ProviderCount int      `json:"provider_count"`
	Warnings      []string `json:"warnings,omitempty"`
	Errors        []string `json:"errors,omitempty"`
}

type Paths struct {
	Root     string
	Config   string
	Sessions string
	Logs     string
	Usage    string
}

func WorkspacePaths(workingDir string) Paths {
	root := filepath.Join(workingDir, AppDirName)
	return Paths{
		Root:     root,
		Config:   filepath.Join(root, ConfigName),
		Sessions: filepath.Join(root, "sessions"),
		Logs:     filepath.Join(root, "logs"),
		Usage:    filepath.Join(root, UsageFileName),
	}
}

func Default() Config {
	return Config{
		Version:  1,
		AuthMode: providers.AuthModeCLILogin,
		Providers: map[string]providers.Definition{
			"codex":  providers.CodexDefinition(),
			"claude": providers.ClaudeDefinition(),
			"gemini": providers.GeminiDefinition(),
		},
		Profiles: map[string]Profile{
			"claude-sonnet": {
				Provider: "claude",
				Model:    "sonnet",
				Mode:     "research",
			},
			"codex-gpt55": {
				Provider: "codex",
				Model:    "gpt-5.5",
				Mode:     "write",
			},
			"gemini-reviewer": {
				Provider: "gemini",
				Model:    "gemini-pro",
				Mode:     "review",
			},
		},
	}
}

func InitWorkspace(workingDir string) (Paths, error) {
	paths := WorkspacePaths(workingDir)
	if err := ensureDirs(paths); err != nil {
		return paths, err
	}
	if _, err := os.Stat(paths.Config); errors.Is(err, os.ErrNotExist) {
		if err := Save(paths.Config, Default()); err != nil {
			return paths, err
		}
	} else if err != nil {
		return paths, err
	}
	if _, err := os.Stat(paths.Usage); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(paths.Usage, []byte("{\n  \"providers\": {},\n  \"note\": \"Local estimates only. Exact subscription quota may not be available unless a provider CLI exposes it.\"\n}\n"), 0o600); err != nil {
			return paths, err
		}
	} else if err != nil {
		return paths, err
	}
	return paths, nil
}

func EnsureWorkspace(workingDir string) (Paths, error) {
	paths := WorkspacePaths(workingDir)
	if err := ensureDirs(paths); err != nil {
		return paths, err
	}
	if _, err := os.Stat(paths.Config); errors.Is(err, os.ErrNotExist) {
		if err := Save(paths.Config, Default()); err != nil {
			return paths, err
		}
	} else if err != nil {
		return paths, err
	}
	return paths, nil
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if cfg.Providers == nil {
		cfg.Providers = map[string]providers.Definition{}
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}
	return cfg, nil
}

func ValidateFile(path string) (ValidationResult, error) {
	result := ValidationResult{Path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("read config: %v", err))
		return finishValidation(result), fmt.Errorf("%s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("invalid JSON: %v", err))
		return finishValidation(result), fmt.Errorf("%s: invalid JSON: %w", path, err)
	}

	result.ProviderCount = len(cfg.Providers)
	validateProviders(cfg, &result)
	validateProfiles(cfg, &result)
	return finishValidation(result), nil
}

func validateProviders(cfg Config, result *ValidationResult) {
	known := map[string]bool{"claude": true, "codex": true, "gemini": true}
	if len(cfg.Providers) == 0 {
		result.Errors = append(result.Errors, "at least one provider must be configured")
		return
	}
	names := make([]string, 0, len(cfg.Providers))
	for name := range cfg.Providers {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		def := cfg.Providers[name]
		if strings.TrimSpace(name) == "" {
			result.Errors = append(result.Errors, "provider key must not be empty")
		}
		if !known[name] {
			result.Warnings = append(result.Warnings, fmt.Sprintf("provider %q is not one of built-in providers claude, codex, gemini", name))
		}
		if strings.TrimSpace(def.Executable) == "" {
			result.Errors = append(result.Errors, fmt.Sprintf("provider %q executable is required", name))
		}
		if def.Args == nil && def.CommandTemplate == nil {
			result.Errors = append(result.Errors, fmt.Sprintf("provider %q args array is required", name))
		}
	}
}

func validateProfiles(cfg Config, result *ValidationResult) {
	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		profile := cfg.Profiles[name]
		if strings.TrimSpace(profile.Provider) == "" {
			result.Errors = append(result.Errors, fmt.Sprintf("profile %q provider is required", name))
			continue
		}
		if _, ok := cfg.Providers[profile.Provider]; !ok {
			result.Warnings = append(result.Warnings, fmt.Sprintf("profile %q references provider %q which is not configured", name, profile.Provider))
		}
		if profile.Mode != "" && !validMode(profile.Mode) {
			result.Errors = append(result.Errors, fmt.Sprintf("profile %q mode %q is invalid", name, profile.Mode))
		}
	}
}

func finishValidation(result ValidationResult) ValidationResult {
	result.Valid = len(result.Errors) == 0
	return result
}

func validMode(mode string) bool {
	switch mode {
	case "research", "write", "review", "fix":
		return true
	default:
		return false
	}
}

func Save(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}

func ensureDirs(paths Paths) error {
	for _, dir := range []string{paths.Root, paths.Sessions, paths.Logs} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}
