# Usage Tracking

## Purpose

Usage tracking helps users understand local AgentBridge activity without pretending to know provider subscription internals.

## Current Assumptions

- Provider CLIs may not expose exact remaining usage.
- Local estimates can still be useful for workflow history and self-imposed budgets.
- Any provider-reported values must be labeled separately from local estimates.
- The MVP stores local estimates in `.agentbridge/usage.json`.

## MVP Scope

- Record local execution metadata per step.
- Track provider, model, mode, duration, status, and rough prompt/output size estimates when available.
- Label values as local estimates, provider-reported, unknown, or user-configured.
- Store usage records locally.
- Show provider, local request count, last used, last model, and last mode.
- Update local estimates after `ask`, workflow `run`, and `smoke-test` executions.
- Do not update usage for `dry-run` because no provider CLI is called.

## Display And Limits

`agentbridge usage` reports local request counts and last-used metadata from `.agentbridge/usage.json`.

Exact remaining subscription quota is usually not exposed by provider CLIs. AgentBridge must say that quota is unknown unless a provider CLI documents and returns an exact value.

## Non-Goals

- Exact subscription quota tracking without documented CLI support.
- Billing reconciliation.
- Token-perfect accounting for provider CLIs that do not expose token counts.
- Uploading usage data to a cloud service.

## Open Questions

- Which usage fields, if any, would justify adding SQLite later?
- Should users be able to configure local warning thresholds?
- Can any target CLI expose documented usage values safely?
- What wording best prevents users from confusing estimates with official quotas?
