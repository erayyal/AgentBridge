# Providers

## Purpose

This document describes how AgentBridge should think about provider support without coupling the core product to provider-specific behavior.

## Current Assumptions

- Initial target providers are Claude Code, OpenAI Codex, and Gemini CLI.
- Default auth uses each provider CLI's existing subscription login.
- CLI command shapes, model names, and structured output support may change.
- Provider CLIs may not expose exact usage or remaining subscription quota.
- Non-interactive provider syntax can vary by installed CLI version.
- `.agentbridge/config.json` owns provider command templates so users can adjust local CLI syntax without code changes.
- AgentBridge executes provider commands with argv arrays, not shell string interpolation.

## MVP Scope

- Model providers through adapters.
- Discover CLI availability and basic capability information.
- Normalize provider execution results.
- Provide clear user-facing errors when a provider is unavailable, unauthenticated, unsupported, timed out, or returns unparseable output.
- Use `exec.LookPath` for safe executable discovery.
- Try conservative version commands such as `--version` and `version`.
- Capture stdout, stderr, exit code, started/finished timestamps, and sanitized command strings.
- Provide a dry-run path that previews sanitized executable and args without invoking the provider.
- Provide a smoke-test path that invokes the real provider after warning or `--yes`.

## Adapter Contract

```go
type ProviderAdapter interface {
    Name() string
    CheckAvailability(ctx context.Context) ProviderAvailability
    Preview(ctx context.Context, request ProviderRequest) CommandPreview
    Execute(ctx context.Context, request ProviderRequest) ProviderResult
}
```

Provider command templates are configurable. The built-in defaults are starting points, not a promise that every installed CLI version supports the same flags.

## Default Command Templates

`agentbridge init` writes provider templates to `.agentbridge/config.json`:

```json
{
  "providers": {
    "codex": {
      "executable": "codex",
      "default_model": "gpt-5.5",
      "suggested_models": ["gpt-5.5", "gpt-5-codex"],
      "args": ["exec", "--sandbox", "workspace-write", "{{prompt}}"]
    },
    "claude": {
      "executable": "claude",
      "default_model": "sonnet",
      "suggested_models": ["sonnet", "opus", "haiku"],
      "args": ["-p", "{{prompt}}"]
    },
    "gemini": {
      "executable": "gemini",
      "default_model": "gemini-pro",
      "suggested_models": ["gemini-pro", "gemini-2.5-pro"],
      "args": ["-p", "{{prompt}}"]
    }
  }
}
```

The `args` array is passed directly to `exec.Command`. Do not combine flags into one shell string. Supported placeholders are:

- `{{provider}}`
- `{{model}}`
- `{{mode}}`
- `{{prompt}}`
- `{{context}}`
- `{{session_id}}`
- `{{step_id}}`

If a template contains a placeholder with no value, AgentBridge refuses to run it. If your local CLI supports model flags, add them explicitly, for example:

```json
{
  "args": ["-p", "{{prompt}}", "--model", "{{model}}"]
}
```

Then pass `--model` when running `ask`, `dry-run`, or `smoke-test`.

`default_model` and `suggested_models` are UX hints only. They are not provider availability claims. Edit them to match the models and aliases your local CLI supports.

## Provider Profiles

Profiles are reusable provider/model/mode defaults in `.agentbridge/config.json`:

```json
{
  "profiles": {
    "claude-sonnet": {
      "provider": "claude",
      "model": "sonnet",
      "mode": "research"
    }
  }
}
```

Use a profile with:

```bash
agentbridge dry-run --profile claude-sonnet --prompt "Say only: AgentBridge OK"
agentbridge ask --profile claude-sonnet --prompt "Inspect the repository structure."
```

Explicit flags override profile values. Profiles are suggestions only and do not prove model availability.

## How To Test Your Local Providers

Start with discovery:

```bash
agentbridge providers
```

Use `dry-run` before a real call. It prints the sanitized executable, argv, working directory, executable availability, and artifact path without calling the provider CLI.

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

Use `--yes` only when you intentionally want non-interactive execution:

```bash
agentbridge smoke-test --provider claude --prompt "Say only: AgentBridge OK" --timeout 60s --yes
```

Smoke tests save artifacts exactly like normal `ask` and workflow steps. If a provider is missing, not logged in, or exits with an error, inspect `provider-result.json` and `raw-output.txt` in the smoke-test session. AgentBridge does not claim auth status unless a provider CLI reports it directly.

## Non-Goals

- Official partnership claims.
- Required API tokens.
- Provider SDK abstractions in the default flow.
- Exact quota dashboards unless the CLI documents and exposes exact values.

## Open Questions

- What safe command can each CLI run for version/capability discovery?
- Which CLIs support non-interactive prompt execution?
- Which CLIs support resuming existing sessions?
- How should provider-specific model aliases be configured?
