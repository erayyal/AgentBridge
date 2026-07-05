# Troubleshooting

## CLI Not Found

Run:

```bash
agentbridge providers
```

If a provider shows as missing, install that CLI or update your `PATH`. AgentBridge uses `exec.LookPath`, so it can only find executables available to the current shell.

## Provider Not Logged In

AgentBridge uses existing provider CLI subscription login. It does not require API keys for the main flow.

Auth status may not be directly detectable. If a provider exits with an auth or login error, run that provider CLI's own login or status command, then retry `agentbridge smoke-test`.

## Provider Command Times Out

Increase the timeout:

```bash
agentbridge smoke-test --provider claude --timeout 120s
```

If the provider CLI is waiting for interactive input, adjust `.agentbridge/config.json` so the template uses that CLI's non-interactive mode.

## Non-Interactive CLI Syntax Differs

Provider CLI flags can vary by version. Preview the configured command:

```bash
agentbridge dry-run --provider codex --mode research --prompt "Say only: AgentBridge OK"
```

Then edit `.agentbridge/config.json`. Keep `args` as an array, not a shell string.

## Config Validation Fails

Run:

```bash
agentbridge config validate
```

Fix reported JSON, provider, profile, or template errors. Unknown provider names are warnings unless you select one directly and it is not configured.

## Smoke-Test Fails

Smoke tests save artifacts under `.agentbridge/sessions/`. Inspect:

- `provider-result.json`
- `raw-output.txt`
- `summary.md`

Common causes are missing CLI, provider login required, unsupported non-interactive flags, or provider-side errors.

## Usage Numbers Look Wrong

`agentbridge usage` is a local estimate only. Exact remaining subscription quota is usually not exposed by provider CLIs, so AgentBridge does not claim it.

Delete or edit `.agentbridge/usage.json` if you want to reset local estimates.

## Session Artifacts Not Created

Run `agentbridge init` first and confirm `.agentbridge/sessions/` exists. If a command fails before session creation, fix the configuration or provider executable issue and retry.

`dry-run` intentionally does not create session artifacts.

## Git Diff Is Empty

An empty `git-diff.patch` usually means no tracked files changed. AgentBridge captures `git diff --no-ext-diff`; it does not stage files, commit, reset, or discard changes.

If the directory is not a git repository, `changed-files.txt` notes that instead.

## Reset Local AgentBridge Runtime Files

This removes local AgentBridge runtime state for the current repository:

```bash
rm -rf .agentbridge
```

Then reinitialize:

```bash
agentbridge init
```

Do not remove project files, provider CLI config, or git data unless you explicitly intend to.
