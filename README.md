# AgentBridge

Local multi-provider AI coding workflow orchestrator for Claude Code, Codex, and Gemini CLI.

AgentBridge gives local CLI coding agents a shared workflow and session layer. It can run a prompt through one provider, preserve normalized handoff artifacts, and continue the same task through another provider without relying on a hosted service.

## Why This Exists

Developers often use more than one coding agent CLI. Each tool has different strengths, but moving a task between them usually means copying context manually. AgentBridge keeps that handoff local and repeatable:

- one workflow file,
- provider adapters behind a common interface,
- session summaries and handoff context on disk,
- local usage estimates,
- no cloud service by default.

## Features

- Local-first Go CLI.
- Provider adapters for Claude Code, OpenAI Codex, and Gemini CLI.
- Subscription CLI login by default; no OpenAI, Anthropic, or Gemini API keys required for the main flow.
- Configurable argv-based provider command templates in `.agentbridge/config.json`.
- Config validation with warnings and errors.
- Provider profiles for reusable provider/model/mode defaults.
- `dry-run` command preview before provider execution.
- Guarded `smoke-test` command for real local provider checks.
- Interactive `ask` flow when no flags are supplied.
- Sequential workflow runner for `workflow.yml`.
- Portable session artifacts: summaries, handoff context, provider result JSON, raw output, changed files, and git diff.
- Local estimated usage tracking.
- Non-destructive git status and diff capture.

## Installation From Source

Requirements:

- Go 1.26 or newer.
- Any provider CLIs you want to use installed separately.

Build:

```bash
go test ./...
go build -o bin/agentbridge ./cmd/agentbridge
```

Run from source:

```bash
go run ./cmd/agentbridge --help
```

## Quick Start

```bash
go run ./cmd/agentbridge init
go run ./cmd/agentbridge config validate
go run ./cmd/agentbridge providers
go run ./cmd/agentbridge dry-run --provider claude --mode research --prompt "Say only: AgentBridge OK"
go run ./cmd/agentbridge smoke-test --provider claude --prompt "Say only: AgentBridge OK" --timeout 60s
go run ./cmd/agentbridge ask
go run ./cmd/agentbridge run examples/demo-handoff.yml
go run ./cmd/agentbridge sessions
go run ./cmd/agentbridge usage
```

`agentbridge init` creates:

```text
.agentbridge/
  config.json
  logs/
  sessions/
  usage.json
```

## Provider Setup Expectations

Install and authenticate provider CLIs yourself:

- `claude`
- `codex`
- `gemini`

AgentBridge assumes existing local CLI subscription login. It does not claim auth status unless a provider CLI directly reports it. It does not require API keys for the main workflow.

Default command templates from `init`:

```json
{
  "providers": {
    "claude": {
      "default_model": "sonnet",
      "suggested_models": ["sonnet", "opus", "haiku"],
      "executable": "claude",
      "args": ["-p", "{{prompt}}"]
    },
    "codex": {
      "default_model": "gpt-5.5",
      "suggested_models": ["gpt-5.5", "gpt-5-codex"],
      "executable": "codex",
      "args": ["exec", "--sandbox", "workspace-write", "{{prompt}}"]
    },
    "gemini": {
      "default_model": "gemini-pro",
      "suggested_models": ["gemini-pro", "gemini-2.5-pro"],
      "executable": "gemini",
      "args": ["-p", "{{prompt}}"]
    }
  }
}
```

Model values are suggestions only. Provider/model availability can vary by CLI version and subscription. Edit `.agentbridge/config.json` to match your local CLI syntax.

Default profiles from `init`:

```json
{
  "profiles": {
    "claude-sonnet": {
      "provider": "claude",
      "model": "sonnet",
      "mode": "research"
    },
    "codex-gpt55": {
      "provider": "codex",
      "model": "gpt-5.5",
      "mode": "write"
    },
    "gemini-reviewer": {
      "provider": "gemini",
      "model": "gemini-pro",
      "mode": "review"
    }
  }
}
```

Profiles are suggestions only. Explicit flags override profile values.

## Commands

Initialize local storage:

```bash
agentbridge init
```

Validate configuration:

```bash
agentbridge config validate
```

Check provider executables:

```bash
agentbridge providers
```

Preview a provider command without running it:

```bash
agentbridge dry-run --provider codex --mode research --prompt "Say only: AgentBridge OK"
```

Preview using a profile:

```bash
agentbridge dry-run --profile claude-sonnet --prompt "Say only: AgentBridge OK"
```

Run a real provider smoke test:

```bash
agentbridge smoke-test --provider claude --prompt "Say only: AgentBridge OK" --timeout 60s
```

Use `--yes` for non-interactive smoke tests:

```bash
agentbridge smoke-test --provider gemini --prompt "Say only: AgentBridge OK" --timeout 60s --yes
```

Interactive ask flow:

```bash
agentbridge ask
```

Flag-based ask:

```bash
agentbridge ask \
  --provider claude \
  --model sonnet \
  --mode research \
  --prompt "Inspect this repository and summarize the next implementation step."
```

Profile-based ask:

```bash
agentbridge ask \
  --profile gemini-reviewer \
  --prompt "Review the README for unsupported claims."
```

Run a workflow:

```bash
agentbridge run examples/workflow.yml
```

Run the safer demo handoff workflow:

```bash
agentbridge run examples/demo-handoff.yml
```

List and inspect sessions:

```bash
agentbridge sessions
agentbridge show <session-id>
```

Show local estimated usage:

```bash
agentbridge usage
```

## How To Test Your Local Providers

Claude:

```bash
agentbridge dry-run --provider claude --mode research --prompt "Say only: AgentBridge OK"
agentbridge smoke-test --provider claude --prompt "Say only: AgentBridge OK" --timeout 60s
```

Codex:

```bash
agentbridge dry-run --provider codex --mode research --prompt "Say only: AgentBridge OK"
agentbridge smoke-test --provider codex --prompt "Say only: AgentBridge OK" --timeout 60s
```

Gemini:

```bash
agentbridge dry-run --provider gemini --mode research --prompt "Say only: AgentBridge OK"
agentbridge smoke-test --provider gemini --prompt "Say only: AgentBridge OK" --timeout 60s
```

If a provider command fails, inspect the saved `provider-result.json` and `raw-output.txt` under `.agentbridge/sessions/`.

See [Troubleshooting](docs/TROUBLESHOOTING.md) for provider CLI, config, smoke-test, usage, session, and git-diff issues.

## Workflow YAML Example

```yaml
version: 1
name: sample-multi-provider-handoff
steps:
  - id: research
    provider: claude
    model: sonnet
    mode: research
    prompt: Inspect the repository and produce an implementation plan.

  - id: implementation
    provider: codex
    model: gpt-5.5
    mode: write
    input_from:
      - research
    continue_on_error: false
    prompt: Implement the approved plan.

  - id: review
    provider: gemini
    model: gemini-pro
    mode: review
    input_from:
      - implementation
    prompt: Review the implementation for bugs and missing tests.
```

## Session Handoff

Each step writes artifacts under:

```text
.agentbridge/sessions/<session-id>/steps/<step>/
  summary.md
  handoff-context.md
  provider-result.json
  raw-output.txt
  changed-files.txt
  git-diff.patch
```

`summary.md` is the compact human-readable step summary. `handoff-context.md` is the portable context intended for the next provider. `provider-result.json` stores structured process metadata such as exit code, timestamps, sanitized command, stdout, and stderr.

## Usage Tracking Limitations

`agentbridge usage` reports local estimates from `.agentbridge/usage.json`.

AgentBridge does not claim exact remaining subscription quota unless a provider CLI explicitly exposes that value in documented output. Most provider CLIs do not expose exact remaining quota, so treat AgentBridge usage as local activity history, not billing or quota truth.

## Privacy And Security

- No cloud service is used by default.
- API keys are not required for the main flow.
- Provider commands are executed with argv arrays through `exec.Command`, not shell string interpolation.
- Session artifacts and raw provider output stay local.
- AgentBridge captures git status and diff when inside a git repository.
- AgentBridge does not commit, reset, discard files, force push, or run destructive git commands.
- Do not put secrets in prompts, workflow files, provider command templates, examples, or session artifacts.

## Roadmap

Near-term:

- Harden provider command templates through real CLI testing.
- Improve workflow validation messages.
- Add release binaries and checksums.
- Add optional richer TUI flows only where they reduce friction.

Later:

- Optional provider SDK/API-key mode behind adapters.
- Optional persistent DB if filesystem storage becomes limiting.
- Homebrew formula after release artifact names stabilize.

Non-goals for v0.1.0:

- Hosted SaaS orchestration.
- Official provider quota dashboard.
- Cloud sync.
- Automatic destructive git operations.

## Contributing

Issues and focused pull requests are welcome. Keep changes local-first, provider-adapter-based, and honest about provider limitations. Do not add API-key requirements to the default flow.

Before opening a pull request:

```bash
gofmt -w cmd internal
go test ./...
go build ./cmd/agentbridge
```

## License

MIT. See `LICENSE`.
