package providers

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const AuthModeCLILogin = "CLI subscription login"

type ProviderAdapter interface {
	Name() string
	CheckAvailability(ctx context.Context) ProviderAvailability
	Preview(ctx context.Context, request ProviderRequest) CommandPreview
	Execute(ctx context.Context, request ProviderRequest) ProviderResult
}

type ProviderAvailability struct {
	Name       string   `json:"name"`
	Available  bool     `json:"available"`
	Executable string   `json:"executable"`
	Path       string   `json:"path,omitempty"`
	Version    string   `json:"version,omitempty"`
	AuthMode   string   `json:"auth_mode"`
	Notes      []string `json:"notes,omitempty"`
}

type ProviderRequest struct {
	Provider         string
	Model            string
	Mode             string
	Prompt           string
	Context          string
	WorkingDirectory string
	SessionID        string
	StepID           string
}

type ProviderResult struct {
	Provider     string    `json:"provider"`
	Model        string    `json:"model,omitempty"`
	Mode         string    `json:"mode,omitempty"`
	Success      bool      `json:"success"`
	ExitCode     int       `json:"exit_code"`
	Stdout       string    `json:"stdout,omitempty"`
	Stderr       string    `json:"stderr,omitempty"`
	StartedAt    time.Time `json:"started_at"`
	FinishedAt   time.Time `json:"finished_at"`
	ErrorMessage string    `json:"error_message,omitempty"`
	CommandUsed  string    `json:"command_used,omitempty"`
}

type Definition struct {
	Name            string     `json:"name"`
	Executable      string     `json:"executable"`
	DefaultModel    string     `json:"default_model,omitempty"`
	SuggestedModels []string   `json:"suggested_models,omitempty"`
	VersionCommands [][]string `json:"version_commands,omitempty"`
	Args            []string   `json:"args,omitempty"`
	CommandTemplate []string   `json:"command_template,omitempty"`
}

func (d Definition) TemplateArgs() []string {
	if len(d.Args) > 0 {
		return d.Args
	}
	return d.CommandTemplate
}

type CommandRequest struct {
	Executable string
	Args       []string
	Dir        string
	Stdin      string
}

type CommandResult struct {
	ExitCode   int
	Stdout     string
	Stderr     string
	StartedAt  time.Time
	FinishedAt time.Time
}

type CommandPreview struct {
	Provider         string   `json:"provider"`
	Executable       string   `json:"executable"`
	ExecutablePath   string   `json:"executable_path,omitempty"`
	Args             []string `json:"args"`
	SanitizedArgs    []string `json:"sanitized_args"`
	SanitizedCommand string   `json:"sanitized_command"`
	WorkingDirectory string   `json:"working_directory"`
	Available        bool     `json:"available"`
	AuthMode         string   `json:"auth_mode"`
	ErrorMessage     string   `json:"error_message,omitempty"`
	Notes            []string `json:"notes,omitempty"`
}

type Runner interface {
	Run(ctx context.Context, request CommandRequest) (CommandResult, error)
}

type RunnerFunc func(context.Context, CommandRequest) (CommandResult, error)

func (f RunnerFunc) Run(ctx context.Context, request CommandRequest) (CommandResult, error) {
	return f(ctx, request)
}

type LookPathFunc func(string) (string, error)

type CLIAdapter struct {
	def      Definition
	runner   Runner
	lookPath LookPathFunc
}

func NewCLIAdapter(def Definition, runner Runner, lookPath LookPathFunc) *CLIAdapter {
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	return &CLIAdapter{def: def, runner: runner, lookPath: lookPath}
}

func (a *CLIAdapter) Name() string {
	return a.def.Name
}

func (a *CLIAdapter) CheckAvailability(ctx context.Context) ProviderAvailability {
	availability := ProviderAvailability{
		Name:       a.def.Name,
		Executable: a.def.Executable,
		AuthMode:   AuthModeCLILogin,
	}

	path, err := a.lookPath(a.def.Executable)
	if err != nil {
		availability.Notes = append(availability.Notes, "executable not found on PATH")
		return availability
	}

	availability.Available = true
	availability.Path = path

	if a.runner == nil {
		availability.Notes = append(availability.Notes, "version check unavailable: no runner configured")
		return availability
	}

	version, note := a.detectVersion(ctx, path)
	availability.Version = version
	if note != "" {
		availability.Notes = append(availability.Notes, note)
	}
	return availability
}

func (a *CLIAdapter) Preview(_ context.Context, request ProviderRequest) CommandPreview {
	providerName := a.def.Name
	if request.Provider != "" {
		providerName = request.Provider
	}
	preview := CommandPreview{
		Provider:         providerName,
		Executable:       a.def.Executable,
		WorkingDirectory: request.WorkingDirectory,
		AuthMode:         AuthModeCLILogin,
	}

	args, err := renderTemplate(a.def.TemplateArgs(), request)
	if err != nil {
		preview.ErrorMessage = err.Error()
	} else {
		preview.Args = args
		preview.SanitizedArgs = sanitizeArgs(args, request)
		preview.SanitizedCommand = sanitizeCommand(a.def.Executable, args, request)
	}

	path, lookErr := a.lookPath(a.def.Executable)
	if lookErr != nil {
		preview.Notes = append(preview.Notes, "executable not found on PATH")
		return preview
	}
	preview.Available = true
	preview.ExecutablePath = path
	return preview
}

func (a *CLIAdapter) Execute(ctx context.Context, request ProviderRequest) ProviderResult {
	started := time.Now().UTC()
	result := ProviderResult{
		Provider:   a.def.Name,
		Model:      request.Model,
		Mode:       request.Mode,
		StartedAt:  started,
		FinishedAt: started,
		ExitCode:   -1,
	}

	if request.Provider != "" {
		result.Provider = request.Provider
	}

	if a.runner == nil {
		result.ErrorMessage = "provider runner is not configured"
		return result
	}

	preview := a.Preview(ctx, request)
	if preview.ErrorMessage != "" {
		result.ErrorMessage = preview.ErrorMessage
		return result
	}
	if !preview.Available {
		result.ErrorMessage = fmt.Sprintf("%s executable not found on PATH", a.def.Executable)
		return result
	}

	commandRequest := CommandRequest{
		Executable: preview.ExecutablePath,
		Args:       preview.Args,
		Dir:        request.WorkingDirectory,
	}
	result.CommandUsed = preview.SanitizedCommand

	commandResult, runErr := a.runner.Run(ctx, commandRequest)
	result.ExitCode = commandResult.ExitCode
	result.Stdout = commandResult.Stdout
	result.Stderr = commandResult.Stderr
	result.StartedAt = commandResult.StartedAt
	result.FinishedAt = commandResult.FinishedAt
	if result.StartedAt.IsZero() {
		result.StartedAt = started
	}
	if result.FinishedAt.IsZero() {
		result.FinishedAt = time.Now().UTC()
	}
	result.Success = runErr == nil && commandResult.ExitCode == 0
	if runErr != nil {
		result.ErrorMessage = runErr.Error()
	} else if commandResult.ExitCode != 0 {
		result.ErrorMessage = fmt.Sprintf("provider exited with code %d", commandResult.ExitCode)
	}
	return result
}

func (a *CLIAdapter) detectVersion(ctx context.Context, executablePath string) (string, string) {
	commands := a.def.VersionCommands
	if len(commands) == 0 {
		commands = [][]string{{"--version"}, {"version"}}
	}

	var failures []string
	for _, args := range commands {
		versionCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		result, err := a.runner.Run(versionCtx, CommandRequest{
			Executable: executablePath,
			Args:       args,
		})
		cancel()
		if err == nil && result.ExitCode == 0 {
			version := strings.TrimSpace(result.Stdout)
			if version == "" {
				version = strings.TrimSpace(result.Stderr)
			}
			if version != "" {
				return firstLine(version), ""
			}
		}
		if err != nil {
			failures = append(failures, err.Error())
		}
	}

	if len(failures) > 0 {
		return "", "version check failed"
	}
	return "", "version not reported"
}

func renderTemplate(template []string, request ProviderRequest) ([]string, error) {
	if len(template) == 0 {
		return nil, errors.New("provider command template is empty; configure .agentbridge/config.json")
	}

	replacements := map[string]string{
		"{{provider}}":   request.Provider,
		"{{model}}":      request.Model,
		"{{mode}}":       request.Mode,
		"{{prompt}}":     request.Prompt,
		"{{context}}":    request.Context,
		"{{session_id}}": request.SessionID,
		"{{step_id}}":    request.StepID,
	}

	args := make([]string, 0, len(template))
	for _, arg := range template {
		rendered := arg
		for key, value := range replacements {
			if strings.Contains(rendered, key) && value == "" {
				return nil, fmt.Errorf("placeholder %s has no value", key)
			}
			rendered = strings.ReplaceAll(rendered, key, value)
		}
		if unresolved := unresolvedPlaceholders(rendered); len(unresolved) > 0 {
			return nil, fmt.Errorf("unknown placeholder %s", unresolved[0])
		}
		if rendered != "" {
			args = append(args, rendered)
		}
	}
	return args, nil
}

func sanitizeCommand(executable string, args []string, request ProviderRequest) string {
	return strings.TrimSpace(executable + " " + strings.Join(sanitizeArgs(args, request), " "))
}

func sanitizeArgs(args []string, request ProviderRequest) []string {
	safeArgs := make([]string, len(args))
	for i, arg := range args {
		switch arg {
		case request.Prompt:
			safeArgs[i] = "<prompt>"
		case request.Context:
			safeArgs[i] = "<context>"
		default:
			safeArgs[i] = redactSecrets(arg)
		}
	}
	return safeArgs
}

func redactSecrets(value string) string {
	lower := strings.ToLower(value)
	if strings.Contains(lower, "token") || strings.Contains(lower, "apikey") || strings.Contains(lower, "api_key") || strings.Contains(lower, "secret") {
		return "<redacted>"
	}
	return value
}

func firstLine(value string) string {
	lines := strings.Split(strings.TrimSpace(value), "\n")
	if len(lines) == 0 {
		return ""
	}
	return strings.TrimSpace(lines[0])
}

func unresolvedPlaceholders(value string) []string {
	re := regexp.MustCompile(`\{\{[A-Za-z0-9_]+\}\}`)
	return re.FindAllString(value, -1)
}
