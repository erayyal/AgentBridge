# AgentBridge

Local multi-provider AI coding workflow orchestrator for Claude Code, Codex, and Gemini CLI.

[![CI](https://github.com/erayyal/AgentBridge/actions/workflows/ci.yml/badge.svg)](https://github.com/erayyal/AgentBridge/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/erayyal/AgentBridge?include_prereleases&label=release)](https://github.com/erayyal/AgentBridge/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8.svg)](go.mod)

AgentBridge is a local CLI layer for developers who already use multiple AI coding agents. It lets you run Claude Code, Codex, and Gemini CLI in a shared workflow, save normalized session artifacts, and hand context from one provider to the next without copying everything manually.

It does not replace those provider CLIs. It orchestrates them.

## Languages

| Language | Summary |
| --- | --- |
| [English](#what-agentbridge-does) | Main documentation. |
| [Türkçe](#türkçe-özet) | Kısa açıklama ve başlangıç komutları. |
| [Deutsch](#deutsche-kurzfassung) | Kurze Beschreibung und Einstieg. |
| [Español](#resumen-en-español) | Resumen breve e inicio rápido. |
| [Français](#résumé-en-français) | Résumé court et démarrage rapide. |

## What AgentBridge Does

| You need | AgentBridge gives you |
| --- | --- |
| Move a task between coding agents | Session summaries and handoff context files |
| Test local provider commands safely | `dry-run` and guarded `smoke-test` |
| Avoid API-key setup for the main flow | Existing local CLI login is used |
| Keep workflows repeatable | YAML workflow files and provider profiles |
| Review what happened later | Markdown and JSON artifacts per session step |
| Track local activity | Local estimates, without claiming exact provider quota |

## What It Does Not Do

- It is not a hosted SaaS service.
- It is not an official product of Anthropic, OpenAI, Google, or any provider.
- It does not require provider API keys for the main workflow.
- It does not claim exact remaining subscription quota unless a provider CLI exposes it directly.
- It does not commit, reset, discard, force-push, or intentionally modify git history.

## Features

- Local-first Go CLI.
- Provider adapters for Claude Code, Codex, and Gemini CLI.
- Configurable argv-based provider command templates in `.agentbridge/config.json`.
- Provider profiles for reusable provider, model, and mode defaults.
- Interactive `ask` flow for terminal use.
- `dry-run` command preview before provider execution.
- Guarded `smoke-test` command for real local provider checks.
- Sequential workflow runner for YAML handoffs.
- Portable session artifacts: `summary.md`, `handoff-context.md`, `provider-result.json`, raw output, changed files, and git diff.
- Local estimated usage tracking.
- GitHub Actions CI, release docs, troubleshooting docs, and issue templates.

## Quick Start

Run from source:

```bash
git clone https://github.com/erayyal/AgentBridge.git
cd AgentBridge
go run ./cmd/agentbridge --help
```

Initialize local runtime files:

```bash
go run ./cmd/agentbridge init
go run ./cmd/agentbridge config validate
go run ./cmd/agentbridge providers
```

Preview a provider command without calling it:

```bash
go run ./cmd/agentbridge dry-run \
  --profile codex-gpt55 \
  --prompt "Say only: AgentBridge OK"
```

Run the interactive prompt flow:

```bash
go run ./cmd/agentbridge ask
```

Run the demo workflow:

```bash
go run ./cmd/agentbridge run examples/demo-handoff.yml
```

## Installation From Source

Requirements:

- Go 1.26 or newer.
- Any provider CLIs you want to use installed separately.

Build:

```bash
go test ./...
go build -o bin/agentbridge ./cmd/agentbridge
```

Use the binary:

```bash
./bin/agentbridge --help
./bin/agentbridge init
```

Cross-platform release build examples are in [docs/RELEASE.md](docs/RELEASE.md).

## Provider Setup

AgentBridge expects provider CLIs to be installed and authenticated outside AgentBridge.

| Provider integration | Expected executable | Default command template |
| --- | --- | --- |
| Claude Code | `claude` | `claude -p "{{prompt}}"` |
| Codex | `codex` | `codex exec --sandbox workspace-write "{{prompt}}"` |
| Gemini CLI | `gemini` | `gemini -p "{{prompt}}"` |

AgentBridge assumes existing local CLI subscription login. It does not infer auth status unless the provider CLI reports it directly.

Default configuration created by `agentbridge init`:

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

Model names are suggestions only. Provider CLI versions, subscriptions, and supported model names can change. Edit `.agentbridge/config.json` to match your local setup.

## Provider Profiles

Profiles are shortcuts for common provider, model, and mode combinations.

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

Explicit flags override profile values:

```bash
agentbridge dry-run \
  --profile claude-sonnet \
  --mode review \
  --prompt "Review the project README for unsupported claims."
```

## Command Guide

| Command | Purpose |
| --- | --- |
| `agentbridge init` | Create `.agentbridge/` config, session, log, and usage files |
| `agentbridge config validate` | Validate `.agentbridge/config.json` |
| `agentbridge providers` | Check provider executable availability |
| `agentbridge dry-run` | Show the exact command that would run without calling the provider |
| `agentbridge smoke-test` | Call one real provider CLI with a safe prompt |
| `agentbridge ask` | Run one provider step; interactive when no flags are supplied |
| `agentbridge run <workflow.yml>` | Run a sequential handoff workflow |
| `agentbridge sessions` | List local sessions |
| `agentbridge show <session-id>` | Inspect one session |
| `agentbridge usage` | Show local estimated usage |

## Common Examples

Validate config:

```bash
agentbridge config validate
```

Check providers:

```bash
agentbridge providers
```

Dry-run Claude:

```bash
agentbridge dry-run \
  --provider claude \
  --mode research \
  --prompt "Say only: AgentBridge OK"
```

Dry-run Codex with a profile:

```bash
agentbridge dry-run \
  --profile codex-gpt55 \
  --prompt "Say only: AgentBridge OK"
```

Run a guarded provider smoke test:

```bash
agentbridge smoke-test \
  --provider codex \
  --prompt "Say only: AgentBridge OK" \
  --timeout 60s
```

Run smoke-test non-interactively:

```bash
agentbridge smoke-test \
  --profile gemini-reviewer \
  --prompt "Say only: AgentBridge OK" \
  --timeout 60s \
  --yes
```

Start interactive ask:

```bash
agentbridge ask
```

Run a workflow:

```bash
agentbridge run examples/demo-handoff.yml
```

List and inspect sessions:

```bash
agentbridge sessions
agentbridge show <session-id>
```

## How To Test Your Local Providers

Start with dry-run. It does not call the provider CLI:

```bash
agentbridge dry-run --provider claude --prompt "Say only: AgentBridge OK"
agentbridge dry-run --provider codex --prompt "Say only: AgentBridge OK"
agentbridge dry-run --provider gemini --prompt "Say only: AgentBridge OK"
```

Then run smoke tests for the CLIs available on your machine:

```bash
agentbridge smoke-test --provider claude --prompt "Say only: AgentBridge OK" --timeout 60s
agentbridge smoke-test --provider codex --prompt "Say only: AgentBridge OK" --timeout 60s
agentbridge smoke-test --provider gemini --prompt "Say only: AgentBridge OK" --timeout 60s
```

Use `--yes` in CI-like or non-interactive environments. If a provider fails, inspect `provider-result.json` and `raw-output.txt` under `.agentbridge/sessions/`.

See [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md) for CLI not found, login, timeout, config, smoke-test, usage, session, and git-diff issues.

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

The safer demo workflow lives at [examples/demo-handoff.yml](examples/demo-handoff.yml).

## Session Artifacts

Every provider step writes a normalized artifact folder:

```text
.agentbridge/sessions/<session-id>/steps/<step>/
  summary.md
  handoff-context.md
  provider-result.json
  raw-output.txt
  changed-files.txt
  git-diff.patch
```

The important files:

| File | Purpose |
| --- | --- |
| `summary.md` | Human-readable step summary |
| `handoff-context.md` | Portable context for the next provider |
| `provider-result.json` | Structured command metadata, status, stdout, stderr, and timing |
| `raw-output.txt` | Raw provider output for local inspection |
| `changed-files.txt` | Git changed file list when available |
| `git-diff.patch` | Git diff when available |

## Usage Tracking

`agentbridge usage` reads local estimates from `.agentbridge/usage.json`.

This is activity tracking, not billing truth. Most provider CLIs do not expose exact remaining subscription quota, so AgentBridge does not claim exact remaining quota unless a provider CLI exposes it directly.

More detail: [docs/USAGE_TRACKING.md](docs/USAGE_TRACKING.md).

## Privacy And Security

- No cloud service is used by default.
- API keys are not required for the main workflow.
- Provider commands run through argv arrays with `exec.Command`, not shell string interpolation.
- Session artifacts and raw provider output stay local.
- Git status and diff capture are read-only.
- AgentBridge does not commit, reset, discard files, force-push, or intentionally rewrite git history.
- Do not put secrets in prompts, workflow files, provider command templates, examples, or session artifacts.

More detail: [docs/SECURITY.md](docs/SECURITY.md).

## Documentation

| Document | Topic |
| --- | --- |
| [docs/PROVIDERS.md](docs/PROVIDERS.md) | Provider command templates and CLI assumptions |
| [docs/WORKFLOW_SPEC.md](docs/WORKFLOW_SPEC.md) | Workflow YAML structure |
| [docs/SESSION_CONTEXT.md](docs/SESSION_CONTEXT.md) | Session and handoff artifact model |
| [docs/USAGE_TRACKING.md](docs/USAGE_TRACKING.md) | Local usage estimates and limits |
| [docs/SECURITY.md](docs/SECURITY.md) | Privacy and security model |
| [docs/TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md) | Common local failures |
| [docs/RELEASE.md](docs/RELEASE.md) | Release build checklist |
| [docs/ROADMAP.md](docs/ROADMAP.md) | Planned direction |

## Roadmap

Near-term:

- More real CLI compatibility testing.
- Clearer workflow validation messages.
- Release binaries and checksums.
- Optional richer terminal UI only where it reduces friction.

Later:

- Optional provider SDK or API-key mode behind adapters.
- Optional persistent storage if filesystem storage becomes limiting.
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

MIT. See [LICENSE](LICENSE).

---

## Türkçe Özet

AgentBridge, Claude Code, Codex ve Gemini CLI kullanan geliştiriciler için yerel bir iş akışı katmanıdır. Amaç, bir görevi bir sağlayıcıdan diğerine taşırken bağlamı elle kopyalamadan devam edebilmektir.

Kısaca:

- Yerel çalışır; varsayılan olarak bulut servisi kullanmaz.
- Ana akış için API key istemez.
- Mevcut CLI girişlerinizi kullanır.
- Her adım için özet, handoff context, provider sonucu, raw output ve git diff artefact’leri üretir.
- Kalan kota konusunda kesin iddia vermez; yalnızca yerel kullanım tahmini tutar.

Başlangıç:

```bash
git clone https://github.com/erayyal/AgentBridge.git
cd AgentBridge
go run ./cmd/agentbridge init
go run ./cmd/agentbridge config validate
go run ./cmd/agentbridge providers
go run ./cmd/agentbridge ask
```

Önce güvenli deneme:

```bash
go run ./cmd/agentbridge dry-run --profile codex-gpt55 --prompt "Say only: AgentBridge OK"
```

Gerçek provider testi:

```bash
go run ./cmd/agentbridge smoke-test --profile codex-gpt55 --prompt "Say only: AgentBridge OK" --timeout 60s
```

## Deutsche Kurzfassung

AgentBridge ist eine lokale CLI-Schicht für Entwickler, die Claude Code, Codex und Gemini CLI zusammen in wiederholbaren Workflows nutzen möchten.

- Keine Cloud-Orchestrierung standardmäßig.
- Keine API-Schlüssel für den Hauptablauf erforderlich.
- Provider-Befehle bleiben in `.agentbridge/config.json` konfigurierbar.
- Jede Ausführung speichert lokale Session-Artefakte für Übergaben zwischen Providern.
- Nutzungszahlen sind lokale Schätzungen, keine exakten Kontingente.

Start:

```bash
git clone https://github.com/erayyal/AgentBridge.git
cd AgentBridge
go run ./cmd/agentbridge init
go run ./cmd/agentbridge dry-run --profile codex-gpt55 --prompt "Say only: AgentBridge OK"
```

## Resumen En Español

AgentBridge es una capa CLI local para coordinar flujos de trabajo entre Claude Code, Codex y Gemini CLI.

- Funciona localmente por defecto.
- No requiere API keys para el flujo principal.
- Usa los inicios de sesión existentes de cada CLI.
- Guarda artefactos de sesión para pasar contexto entre proveedores.
- El uso mostrado es una estimación local, no una cuota exacta.

Inicio rápido:

```bash
git clone https://github.com/erayyal/AgentBridge.git
cd AgentBridge
go run ./cmd/agentbridge init
go run ./cmd/agentbridge providers
go run ./cmd/agentbridge ask
```

## Résumé En Français

AgentBridge est une couche CLI locale pour orchestrer des workflows entre Claude Code, Codex et Gemini CLI.

- Fonctionne localement par défaut.
- Ne demande pas de clés API pour le flux principal.
- Utilise les connexions CLI déjà configurées.
- Écrit des artefacts de session pour transmettre le contexte entre fournisseurs.
- Le suivi d’usage est une estimation locale, pas un quota exact.

Démarrage rapide:

```bash
git clone https://github.com/erayyal/AgentBridge.git
cd AgentBridge
go run ./cmd/agentbridge init
go run ./cmd/agentbridge config validate
go run ./cmd/agentbridge dry-run --profile codex-gpt55 --prompt "Say only: AgentBridge OK"
```
