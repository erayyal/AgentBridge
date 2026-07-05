package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/agentbridge/agentbridge/internal/config"
	"github.com/agentbridge/agentbridge/internal/gitutil"
	"github.com/agentbridge/agentbridge/internal/providers"
	"github.com/agentbridge/agentbridge/internal/runner"
	"github.com/agentbridge/agentbridge/internal/session"
	"github.com/agentbridge/agentbridge/internal/usage"
	"github.com/agentbridge/agentbridge/internal/workflow"
	"github.com/spf13/cobra"
)

type askOptions struct {
	profile   string
	provider  string
	model     string
	mode      string
	prompt    string
	sessionID string
}

type dryRunOptions struct {
	profile  string
	provider string
	model    string
	mode     string
	modeSet  bool
	prompt   string
}

type smokeTestOptions struct {
	profile  string
	provider string
	model    string
	mode     string
	modeSet  bool
	prompt   string
	timeout  time.Duration
	yes      bool
}

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "agentbridge",
		Short:        "Local multi-provider AI coding workflow orchestrator for Claude Code, Codex, and Gemini CLI.",
		SilenceUsage: true,
	}

	cmd.AddCommand(newInitCommand())
	cmd.AddCommand(newConfigCommand())
	cmd.AddCommand(newProvidersCommand())
	cmd.AddCommand(newDryRunCommand())
	cmd.AddCommand(newSmokeTestCommand())
	cmd.AddCommand(newAskCommand())
	cmd.AddCommand(newRunCommand())
	cmd.AddCommand(newSessionsCommand())
	cmd.AddCommand(newShowCommand())
	cmd.AddCommand(newUsageCommand())

	return cmd
}

func newDryRunCommand() *cobra.Command {
	opts := dryRunOptions{}
	cmd := &cobra.Command{
		Use:   "dry-run",
		Short: "Preview provider command execution without calling the provider CLI",
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.modeSet = cmd.Flags().Changed("mode")
			return runDryRun(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.profile, "profile", "", "optional profile name from .agentbridge/config.json")
	cmd.Flags().StringVar(&opts.provider, "provider", "", "provider: claude, codex, or gemini")
	cmd.Flags().StringVar(&opts.model, "model", "", "optional provider model name or local alias")
	cmd.Flags().StringVar(&opts.mode, "mode", "research", "mode: research, write, review, or fix")
	cmd.Flags().StringVar(&opts.prompt, "prompt", "", "prompt to preview")
	return cmd
}

func newSmokeTestCommand() *cobra.Command {
	opts := smokeTestOptions{
		mode:    "research",
		prompt:  "Say only: AgentBridge OK",
		timeout: 60 * time.Second,
	}
	cmd := &cobra.Command{
		Use:   "smoke-test",
		Short: "Call one real provider CLI with a read-only prompt and save artifacts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.modeSet = cmd.Flags().Changed("mode")
			return runSmokeTest(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.profile, "profile", "", "optional profile name from .agentbridge/config.json")
	cmd.Flags().StringVar(&opts.provider, "provider", "", "provider: claude, codex, or gemini")
	cmd.Flags().StringVar(&opts.model, "model", "", "optional provider model name or local alias")
	cmd.Flags().StringVar(&opts.mode, "mode", opts.mode, "mode: research, write, review, or fix")
	cmd.Flags().StringVar(&opts.prompt, "prompt", opts.prompt, "read-only prompt to send to the provider")
	cmd.Flags().DurationVar(&opts.timeout, "timeout", opts.timeout, "provider execution timeout")
	cmd.Flags().BoolVar(&opts.yes, "yes", false, "run without interactive confirmation")
	return cmd
}

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect and validate AgentBridge configuration",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "validate",
		Short: "Validate .agentbridge/config.json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			path := config.WorkspacePaths(wd).Config
			result, err := config.ValidateFile(path)
			printConfigValidation(cmd, result)
			if err != nil {
				return err
			}
			if !result.Valid {
				return fmt.Errorf("config validation failed")
			}
			return nil
		},
	})
	return cmd
}

func newInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create local AgentBridge configuration and storage folders",
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			paths, err := config.InitWorkspace(wd)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Initialized AgentBridge at %s\n", paths.Root)
			return nil
		},
	}
}

func newProvidersCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "providers",
		Short: "Check local provider CLI availability",
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			cfg, err := loadConfigOrDefault(wd)
			if err != nil {
				return err
			}
			adapters := buildAdapters(cfg, runner.New())
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "PROVIDER\tFOUND\tVERSION\tAUTH MODE\tNOTES")
			for _, name := range []string{"codex", "claude", "gemini"} {
				adapter, ok := adapters[name]
				if !ok {
					fmt.Fprintf(w, "%s\tno\t\t%s\tno adapter configured\n", name, providers.AuthModeCLILogin)
					continue
				}
				availability := adapter.CheckAvailability(cmd.Context())
				found := "no"
				if availability.Available {
					found = "yes"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", availability.Name, found, availability.Version, availability.AuthMode, strings.Join(availability.Notes, "; "))
			}
			return w.Flush()
		},
	}
}

func newAskCommand() *cobra.Command {
	opts := askOptions{}
	cmd := &cobra.Command{
		Use:   "ask",
		Short: "Run one provider step and save normalized session artifacts",
		Long:  "Run one provider step and save normalized session artifacts.\n\nRun without flags to use a simple interactive prompt flow.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAsk(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.profile, "profile", "", "optional profile name from .agentbridge/config.json")
	cmd.Flags().StringVar(&opts.provider, "provider", "", "provider: claude, codex, or gemini")
	cmd.Flags().StringVar(&opts.model, "model", "", "provider model name or local alias")
	cmd.Flags().StringVar(&opts.mode, "mode", "", "mode: research, write, review, or fix")
	cmd.Flags().StringVar(&opts.prompt, "prompt", "", "prompt to send to the provider")
	cmd.Flags().StringVar(&opts.sessionID, "session", "", "optional existing session id")
	return cmd
}

func newRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "run <workflow.yml>",
		Short: "Run a workflow sequentially",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWorkflow(cmd, args[0])
		},
	}
}

func newSessionsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "sessions",
		Short: "List local AgentBridge sessions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			paths := config.WorkspacePaths(wd)
			sessions, err := session.NewStore(paths.Sessions).List()
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "SESSION\tCREATED\tUPDATED\tSTEPS\tLAST PROVIDER\tLAST MODE\tSTATUS\tOBJECTIVE")
			for _, sess := range sessions {
				last := lastStep(sess)
				fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\n",
					sess.ID,
					sess.CreatedAt.Format(time.RFC3339),
					sess.UpdatedAt.Format(time.RFC3339),
					len(sess.Steps),
					last.Provider,
					last.Mode,
					stepStatus(last),
					sess.Objective,
				)
			}
			return w.Flush()
		},
	}
}

func newShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show <session-id>",
		Short: "Show local session metadata and artifacts",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			paths := config.WorkspacePaths(wd)
			sess, err := session.NewStore(paths.Sessions).Load(args[0])
			if err != nil {
				return err
			}
			printSessionDetails(cmd, sess)
			return nil
		},
	}
}

func newUsageCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "usage",
		Short: "Show local estimated usage",
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			paths := config.WorkspacePaths(wd)
			report, err := usage.NewTracker(paths.Usage).Load()
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), report.Note)
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "PROVIDER\tLOCAL REQUESTS\tLAST USED\tLAST MODEL\tLAST MODE")
			for _, entry := range report.SortedProviders() {
				lastUsed := ""
				if entry.LastUsedAt != nil {
					lastUsed = entry.LastUsedAt.Format(time.RFC3339)
				}
				fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\n", entry.Provider, entry.LocalRequestCount, lastUsed, entry.LastModel, entry.LastMode)
			}
			return w.Flush()
		},
	}
}

func runAsk(cmd *cobra.Command, opts askOptions) error {
	wd, paths, cfg, err := prepareWorkspace()
	if err != nil {
		return err
	}
	store := session.NewStore(paths.Sessions)
	if isEmptyAskOptions(opts) {
		opts, err = promptAskOptions(cmd, cfg, store)
		if err != nil {
			return err
		}
	}
	opts, err = applyAskProfile(cfg, opts)
	if err != nil {
		return err
	}
	if err := validateAskOptions(opts); err != nil {
		return err
	}
	opts.model = resolveModel(cfg, opts.provider, opts.model)
	now := time.Now().UTC()
	sess, err := loadOrCreateSession(store, opts.sessionID, opts.prompt, now)
	if err != nil {
		return err
	}
	adapter, err := adapterFor(cfg, opts.provider, runner.New())
	if err != nil {
		return err
	}
	contextText, err := store.BuildContext(sess.ID, nil)
	if err != nil {
		return err
	}

	result, step, err := executeAndPersist(cmd.Context(), executionInput{
		WorkingDir: wd,
		Store:      store,
		UsagePath:  paths.Usage,
		Session:    sess,
		StepID:     opts.mode,
		Sequence:   len(sess.Steps) + 1,
		Adapter:    adapter,
		Request: providers.ProviderRequest{
			Provider:         opts.provider,
			Model:            opts.model,
			Mode:             opts.mode,
			Prompt:           opts.prompt,
			Context:          contextText,
			WorkingDirectory: wd,
			SessionID:        sess.ID,
			StepID:           opts.mode,
		},
	})
	if err != nil {
		return err
	}

	printStepResult(cmd, sess.ID, step.Path, result)
	if !result.Success {
		return errors.New(result.ErrorMessage)
	}
	return nil
}

func runDryRun(cmd *cobra.Command, opts dryRunOptions) error {
	wd, paths, cfg, err := prepareWorkspace()
	if err != nil {
		return err
	}
	opts, err = applyDryRunProfile(cfg, opts)
	if err != nil {
		return err
	}
	if err := validateProviderModePrompt(opts.provider, opts.mode, opts.prompt); err != nil {
		return err
	}
	opts.model = resolveModel(cfg, opts.provider, opts.model)
	adapter, err := adapterFor(cfg, opts.provider, runner.New())
	if err != nil {
		return err
	}
	preview := adapter.Preview(cmd.Context(), providers.ProviderRequest{
		Provider:         opts.provider,
		Model:            opts.model,
		Mode:             opts.mode,
		Prompt:           opts.prompt,
		WorkingDirectory: wd,
		SessionID:        "<new-session>",
		StepID:           "dry-run",
	})
	if preview.ErrorMessage != "" {
		return errors.New(preview.ErrorMessage)
	}

	found := "no"
	if preview.Available {
		found = "yes"
	}
	artifactPath := filepath.Join(paths.Sessions, time.Now().UTC().Format("20060102-150405")+"-dry-run", "steps", "001-dry-run")

	fmt.Fprintln(cmd.OutOrStdout(), "Provider CLI will be called: no")
	fmt.Fprintf(cmd.OutOrStdout(), "Provider: %s\n", preview.Provider)
	fmt.Fprintf(cmd.OutOrStdout(), "Executable: %s\n", preview.Executable)
	fmt.Fprintf(cmd.OutOrStdout(), "Executable found: %s\n", found)
	if preview.ExecutablePath != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Executable path: %s\n", preview.ExecutablePath)
	}
	for i, arg := range preview.SanitizedArgs {
		fmt.Fprintf(cmd.OutOrStdout(), "Arg %d: %s\n", i, arg)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Working directory: %s\n", preview.WorkingDirectory)
	fmt.Fprintf(cmd.OutOrStdout(), "Artifacts would be saved under: %s\n", artifactPath)
	fmt.Fprintln(cmd.OutOrStdout(), "Auth mode: CLI subscription login")
	fmt.Fprintln(cmd.OutOrStdout(), "API key required: no")
	if len(preview.Notes) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "Notes: %s\n", strings.Join(preview.Notes, "; "))
	}
	return nil
}

func runSmokeTest(cmd *cobra.Command, opts smokeTestOptions) error {
	wd, paths, cfg, err := prepareWorkspace()
	if err != nil {
		return err
	}
	opts, err = applySmokeTestProfile(cfg, opts)
	if err != nil {
		return err
	}
	if err := validateProviderModePrompt(opts.provider, opts.mode, opts.prompt); err != nil {
		return err
	}
	if opts.timeout <= 0 {
		return fmt.Errorf("--timeout must be greater than zero")
	}
	opts.model = resolveModel(cfg, opts.provider, opts.model)
	adapter, err := adapterFor(cfg, opts.provider, runner.New())
	if err != nil {
		return err
	}
	preview := adapter.Preview(cmd.Context(), providers.ProviderRequest{
		Provider:         opts.provider,
		Model:            opts.model,
		Mode:             opts.mode,
		Prompt:           opts.prompt,
		WorkingDirectory: wd,
		SessionID:        "<smoke-test-session>",
		StepID:           "smoke-test",
	})
	if preview.ErrorMessage != "" {
		return errors.New(preview.ErrorMessage)
	}
	printSmokeTestPreview(cmd, preview, opts.timeout)
	if !opts.yes {
		fmt.Fprintln(cmd.OutOrStdout(), "Smoke test will call the real provider CLI using local CLI subscription login.")
		fmt.Fprintln(cmd.OutOrStdout(), "No API key is required. AgentBridge will save local artifacts and usage estimates.")
		fmt.Fprintln(cmd.OutOrStdout(), "AgentBridge does not intentionally modify repository files during smoke-test.")
		fmt.Fprintln(cmd.OutOrStdout(), "The default prompt is read-only, but the provider CLI still runs in this repository.")
		fmt.Fprint(cmd.OutOrStdout(), "Type yes to continue: ")
		reader := bufio.NewReader(cmd.InOrStdin())
		answer, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(answer)) != "yes" {
			fmt.Fprintln(cmd.OutOrStdout(), "Smoke test cancelled.")
			return nil
		}
	}

	store := session.NewStore(paths.Sessions)
	now := time.Now().UTC()
	sess, err := store.Create("smoke test: "+opts.provider, now)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), opts.timeout)
	defer cancel()

	result, step, err := executeAndPersist(ctx, executionInput{
		WorkingDir: wd,
		Store:      store,
		UsagePath:  paths.Usage,
		Session:    sess,
		StepID:     "smoke-test",
		Sequence:   1,
		Adapter:    adapter,
		Request: providers.ProviderRequest{
			Provider:         opts.provider,
			Model:            opts.model,
			Mode:             opts.mode,
			Prompt:           opts.prompt,
			WorkingDirectory: wd,
			SessionID:        sess.ID,
			StepID:           "smoke-test",
		},
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Session: %s\n", sess.ID)
	fmt.Fprintf(cmd.OutOrStdout(), "Step artifacts: %s\n", step.Path)
	fmt.Fprintf(cmd.OutOrStdout(), "Exit code: %d\n", result.ExitCode)
	fmt.Fprintf(cmd.OutOrStdout(), "Stdout bytes: %d\n", len(result.Stdout))
	fmt.Fprintf(cmd.OutOrStdout(), "Stderr bytes: %d\n", len(result.Stderr))
	if strings.TrimSpace(result.Stdout) != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Stdout preview:\n%s\n", truncateForTerminal(result.Stdout, 1000))
	}
	if strings.TrimSpace(result.Stderr) != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Stderr preview:\n%s\n", truncateForTerminal(result.Stderr, 1000))
	}
	if !result.Success {
		guidance := providerFailureGuidance(result)
		if guidance != "" {
			fmt.Fprintln(cmd.OutOrStdout(), guidance)
		}
		return fmt.Errorf("smoke-test failed: %s", result.ErrorMessage)
	}
	return nil
}

func runWorkflow(cmd *cobra.Command, workflowPath string) error {
	wd, paths, cfg, err := prepareWorkspace()
	if err != nil {
		return err
	}
	wf, err := workflow.Load(workflowPath)
	if err != nil {
		return err
	}
	store := session.NewStore(paths.Sessions)
	objective := wf.Name
	if objective == "" {
		objective = filepath.Base(workflowPath)
	}
	sess, err := store.Create("workflow: "+objective, time.Now().UTC())
	if err != nil {
		return err
	}

	for i, workflowStep := range wf.Steps {
		workflowStep.Model = resolveModel(cfg, workflowStep.Provider, workflowStep.Model)
		adapter, err := adapterFor(cfg, workflowStep.Provider, runner.New())
		if err != nil {
			return err
		}
		contextText, err := store.BuildContext(sess.ID, workflowStep.InputFrom)
		if err != nil {
			return err
		}
		result, step, err := executeAndPersist(cmd.Context(), executionInput{
			WorkingDir: wd,
			Store:      store,
			UsagePath:  paths.Usage,
			Session:    sess,
			StepID:     workflowStep.ID,
			Sequence:   i + 1,
			Adapter:    adapter,
			Request: providers.ProviderRequest{
				Provider:         workflowStep.Provider,
				Model:            workflowStep.Model,
				Mode:             workflowStep.Mode,
				Prompt:           workflowStep.Prompt,
				Context:          contextText,
				WorkingDirectory: wd,
				SessionID:        sess.ID,
				StepID:           workflowStep.ID,
			},
		})
		if err != nil {
			return err
		}
		printStepResult(cmd, sess.ID, step.Path, result)
		if !result.Success && !workflowStep.ContinueOnError {
			return fmt.Errorf("step %s failed: %s", workflowStep.ID, result.ErrorMessage)
		}
		updated, err := store.Load(sess.ID)
		if err == nil {
			sess = updated
		}
	}
	return nil
}

type executionInput struct {
	WorkingDir string
	Store      session.Store
	UsagePath  string
	Session    session.Session
	StepID     string
	Sequence   int
	Adapter    providers.ProviderAdapter
	Request    providers.ProviderRequest
}

func executeAndPersist(ctx context.Context, input executionInput) (providers.ProviderResult, session.StepMeta, error) {
	before := gitutil.Capture(ctx, input.WorkingDir)
	result := input.Adapter.Execute(ctx, input.Request)
	after := gitutil.Capture(ctx, input.WorkingDir)
	changedFiles := gitutil.FormatChangedFiles(before, after)

	step, err := input.Store.SaveStep(input.Session.ID, session.StepRecord{
		ID:             input.StepID,
		Sequence:       input.Sequence,
		RequestPrompt:  input.Request.Prompt,
		HandoffContext: input.Request.Context,
		Result:         result,
		ChangedFiles:   changedFiles,
		GitDiff:        after.Diff,
	}, time.Now().UTC())
	if err != nil {
		return result, session.StepMeta{}, err
	}

	usageErr := usage.NewTracker(input.UsagePath).Record(usage.Record{
		Provider:  result.Provider,
		Model:     result.Model,
		Mode:      result.Mode,
		Success:   result.Success,
		StartedAt: result.StartedAt,
	})
	if usageErr != nil {
		return result, step, usageErr
	}
	return result, step, nil
}

func validateAskOptions(opts askOptions) error {
	return validateProviderModePrompt(opts.provider, opts.mode, opts.prompt)
}

func isEmptyAskOptions(opts askOptions) bool {
	return opts.profile == "" && opts.provider == "" && opts.model == "" && opts.mode == "" && opts.prompt == "" && opts.sessionID == ""
}

func applyAskProfile(cfg config.Config, opts askOptions) (askOptions, error) {
	if opts.profile == "" {
		return opts, nil
	}
	profile, err := lookupProfile(cfg, opts.profile)
	if err != nil {
		return opts, err
	}
	if opts.provider == "" {
		opts.provider = profile.Provider
	}
	if opts.model == "" {
		opts.model = profile.Model
	}
	if opts.mode == "" && profile.Mode != "" {
		opts.mode = profile.Mode
	}
	return opts, nil
}

func applyDryRunProfile(cfg config.Config, opts dryRunOptions) (dryRunOptions, error) {
	if opts.profile == "" {
		return opts, nil
	}
	profile, err := lookupProfile(cfg, opts.profile)
	if err != nil {
		return opts, err
	}
	if opts.provider == "" {
		opts.provider = profile.Provider
	}
	if opts.model == "" {
		opts.model = profile.Model
	}
	if !opts.modeSet && profile.Mode != "" {
		opts.mode = profile.Mode
	}
	return opts, nil
}

func applySmokeTestProfile(cfg config.Config, opts smokeTestOptions) (smokeTestOptions, error) {
	if opts.profile == "" {
		return opts, nil
	}
	profile, err := lookupProfile(cfg, opts.profile)
	if err != nil {
		return opts, err
	}
	if opts.provider == "" {
		opts.provider = profile.Provider
	}
	if opts.model == "" {
		opts.model = profile.Model
	}
	if !opts.modeSet && profile.Mode != "" {
		opts.mode = profile.Mode
	}
	return opts, nil
}

func lookupProfile(cfg config.Config, name string) (config.Profile, error) {
	profile, ok := cfg.Profiles[name]
	if !ok {
		return config.Profile{}, fmt.Errorf("profile %q is not configured in .agentbridge/config.json", name)
	}
	return profile, nil
}

func promptAskOptions(cmd *cobra.Command, cfg config.Config, store session.Store) (askOptions, error) {
	reader := bufio.NewReader(cmd.InOrStdin())
	opts := askOptions{}
	var err error

	opts.provider, err = promptChoice(cmd, reader, "Provider [claude/codex/gemini]", []string{"claude", "codex", "gemini"}, "")
	if err != nil {
		return opts, err
	}
	defaultModel := resolveModel(cfg, opts.provider, "")
	modelPrompt := fmt.Sprintf("Model suggestion [%s]", defaultModel)
	opts.model, err = promptLine(cmd, reader, modelPrompt, defaultModel)
	if err != nil {
		return opts, err
	}
	opts.mode, err = promptChoice(cmd, reader, "Mode [research/write/review/fix]", []string{"research", "write", "review", "fix"}, "research")
	if err != nil {
		return opts, err
	}
	opts.prompt, err = promptLine(cmd, reader, "Prompt", "")
	if err != nil {
		return opts, err
	}
	if strings.TrimSpace(opts.prompt) == "" {
		return opts, fmt.Errorf("prompt is required")
	}
	sessions, _ := store.List()
	if len(sessions) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "Existing sessions:")
		for _, sess := range sessions {
			fmt.Fprintf(cmd.OutOrStdout(), "- %s (%s)\n", sess.ID, sess.Objective)
		}
	}
	opts.sessionID, err = promptLine(cmd, reader, "Session ID (blank for new)", "")
	if err != nil {
		return opts, err
	}
	return opts, nil
}

func promptChoice(cmd *cobra.Command, reader *bufio.Reader, label string, allowed []string, defaultValue string) (string, error) {
	for {
		value, err := promptLine(cmd, reader, label, defaultValue)
		if err != nil {
			return "", err
		}
		for _, allowedValue := range allowed {
			if value == allowedValue {
				return value, nil
			}
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Choose one of: %s\n", strings.Join(allowed, ", "))
	}
}

func promptLine(cmd *cobra.Command, reader *bufio.Reader, label string, defaultValue string) (string, error) {
	if defaultValue != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "%s: ", label)
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "%s: ", label)
	}
	value, err := reader.ReadString('\n')
	if err != nil && len(value) == 0 {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return defaultValue, nil
	}
	return value, nil
}

func validateProviderModePrompt(providerName string, mode string, prompt string) error {
	if providerName != "claude" && providerName != "codex" && providerName != "gemini" {
		return fmt.Errorf("--provider must be one of claude, codex, or gemini")
	}
	switch mode {
	case "research", "write", "review", "fix":
	default:
		return fmt.Errorf("--mode must be one of research, write, review, or fix")
	}
	if strings.TrimSpace(prompt) == "" {
		return fmt.Errorf("--prompt is required")
	}
	return nil
}

func resolveModel(cfg config.Config, providerName string, model string) string {
	if strings.TrimSpace(model) != "" {
		return model
	}
	def, ok := cfg.Providers[providerName]
	if !ok {
		return ""
	}
	return def.DefaultModel
}

func printConfigValidation(cmd *cobra.Command, result config.ValidationResult) {
	status := "invalid"
	if result.Valid {
		status = "valid"
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Config path: %s\n", result.Path)
	fmt.Fprintf(cmd.OutOrStdout(), "Status: %s\n", status)
	fmt.Fprintf(cmd.OutOrStdout(), "Provider count: %d\n", result.ProviderCount)
	if len(result.Warnings) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "Warnings:")
		for _, warning := range result.Warnings {
			fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", warning)
		}
	}
	if len(result.Errors) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "Errors:")
		for _, validationError := range result.Errors {
			fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", validationError)
		}
	}
}

func prepareWorkspace() (string, config.Paths, config.Config, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", config.Paths{}, config.Config{}, err
	}
	paths, err := config.EnsureWorkspace(wd)
	if err != nil {
		return "", config.Paths{}, config.Config{}, err
	}
	cfg, err := config.Load(paths.Config)
	if err != nil {
		return "", config.Paths{}, config.Config{}, err
	}
	return wd, paths, cfg, nil
}

func loadConfigOrDefault(workingDir string) (config.Config, error) {
	paths := config.WorkspacePaths(workingDir)
	cfg, err := config.Load(paths.Config)
	if os.IsNotExist(err) {
		return config.Default(), nil
	}
	return cfg, err
}

func loadOrCreateSession(store session.Store, sessionID string, objective string, now time.Time) (session.Session, error) {
	if sessionID != "" {
		return store.Load(sessionID)
	}
	return store.Create(objective, now)
}

func buildAdapters(cfg config.Config, r providers.Runner) map[string]providers.ProviderAdapter {
	adapters := map[string]providers.ProviderAdapter{}
	for name, def := range cfg.Providers {
		if def.Name == "" {
			def.Name = name
		}
		adapters[name] = providers.NewCLIAdapter(def, r, nil)
	}
	return adapters
}

func adapterFor(cfg config.Config, providerName string, r providers.Runner) (providers.ProviderAdapter, error) {
	adapters := buildAdapters(cfg, r)
	adapter, ok := adapters[providerName]
	if !ok {
		return nil, fmt.Errorf("provider %q is not configured", providerName)
	}
	return adapter, nil
}

func printStepResult(cmd *cobra.Command, sessionID string, stepPath string, result providers.ProviderResult) {
	status := "failed"
	if result.Success {
		status = "succeeded"
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Session: %s\n", sessionID)
	fmt.Fprintf(cmd.OutOrStdout(), "Step artifacts: %s\n", stepPath)
	fmt.Fprintf(cmd.OutOrStdout(), "Provider: %s\n", result.Provider)
	fmt.Fprintf(cmd.OutOrStdout(), "Status: %s\n", status)
	if result.ErrorMessage != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Error: %s\n", result.ErrorMessage)
	}
}

func printSmokeTestPreview(cmd *cobra.Command, preview providers.CommandPreview, timeout time.Duration) {
	found := "no"
	if preview.Available {
		found = "yes"
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Provider: %s\n", preview.Provider)
	fmt.Fprintf(cmd.OutOrStdout(), "Executable: %s\n", preview.Executable)
	fmt.Fprintf(cmd.OutOrStdout(), "Executable found: %s\n", found)
	if preview.ExecutablePath != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Executable path: %s\n", preview.ExecutablePath)
	}
	for i, arg := range preview.SanitizedArgs {
		fmt.Fprintf(cmd.OutOrStdout(), "Arg %d: %s\n", i, arg)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Timeout: %s\n", timeout)
	fmt.Fprintf(cmd.OutOrStdout(), "Working directory: %s\n", preview.WorkingDirectory)
	if len(preview.Notes) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "Notes: %s\n", strings.Join(preview.Notes, "; "))
	}
}

func providerFailureGuidance(result providers.ProviderResult) string {
	errorText := strings.ToLower(result.ErrorMessage + "\n" + result.Stderr)
	switch {
	case strings.Contains(errorText, "not found"):
		return "Guidance: Provider CLI executable was not found. Install it or update PATH, then run `agentbridge providers`."
	case strings.Contains(errorText, "auth") || strings.Contains(errorText, "login") || strings.Contains(errorText, "unauthorized"):
		return "Guidance: The provider CLI may not be logged in. Run the provider CLI's own login/status command and retry. AgentBridge does not infer auth status unless the CLI reports it."
	case result.ExitCode != 0:
		return "Guidance: Provider CLI exited with an error. Inspect provider-result.json and raw-output.txt in the session artifacts."
	default:
		return ""
	}
}

func lastStep(sess session.Session) session.StepMeta {
	if len(sess.Steps) == 0 {
		return session.StepMeta{}
	}
	return sess.Steps[len(sess.Steps)-1]
}

func stepStatus(step session.StepMeta) string {
	if step.ID == "" {
		return "empty"
	}
	if step.Success {
		return "succeeded"
	}
	return "failed"
}

func printSessionDetails(cmd *cobra.Command, sess session.Session) {
	fmt.Fprintf(cmd.OutOrStdout(), "Session: %s\n", sess.ID)
	fmt.Fprintf(cmd.OutOrStdout(), "Objective: %s\n", sess.Objective)
	fmt.Fprintf(cmd.OutOrStdout(), "Created: %s\n", sess.CreatedAt.Format(time.RFC3339))
	fmt.Fprintf(cmd.OutOrStdout(), "Updated: %s\n", sess.UpdatedAt.Format(time.RFC3339))
	fmt.Fprintf(cmd.OutOrStdout(), "Path: %s\n\n", sess.Path)

	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Steps")
	fmt.Fprintln(w, "SEQ\tID\tPROVIDER\tMODE\tSTATUS\tPATH")
	for _, step := range sess.Steps {
		fmt.Fprintf(w, "%03d\t%s\t%s\t%s\t%s\t%s\n", step.Sequence, step.ID, step.Provider, step.Mode, stepStatus(step), step.Path)
	}
	_ = w.Flush()

	latest := lastStep(sess)
	if latest.ID == "" {
		return
	}
	handoffPath := filepath.Join(latest.Path, "handoff-context.md")
	summaryPath := filepath.Join(latest.Path, "summary.md")
	fmt.Fprintf(cmd.OutOrStdout(), "\nLatest handoff context: %s\n", handoffPath)
	fmt.Fprintln(cmd.OutOrStdout(), "Latest summary preview:")
	if data, err := os.ReadFile(summaryPath); err == nil {
		fmt.Fprintln(cmd.OutOrStdout(), truncateForTerminal(string(data), 1000))
	}
	fmt.Fprintln(cmd.OutOrStdout(), "\nArtifact paths:")
	for _, name := range []string{"summary.md", "handoff-context.md", "provider-result.json", "raw-output.txt", "changed-files.txt", "git-diff.patch"} {
		fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", filepath.Join(latest.Path, name))
	}
}

func truncateForTerminal(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "\n[truncated]"
}
