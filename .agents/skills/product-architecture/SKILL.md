---
name: product-architecture
description: Use when defining AgentBridge product scope, MVP boundaries, architecture decisions, public repo positioning, naming, roadmap, or tradeoffs.
---

# Product Architecture

## Core Rule

Keep AgentBridge local-first, CLI-first, multi-provider, and subscription-login-first. The product is a workflow/session layer over existing coding agent CLIs, not a hosted agent platform and not an API-first SDK.

## Required Checks

- Confirm the main flow works through existing Claude Code, OpenAI Codex, and Gemini CLI logins.
- Keep API-key or SDK support optional, isolated, and outside the MVP critical path.
- Separate MVP requirements from later enhancements.
- Keep provider-specific decisions out of the core domain.
- Write assumptions down when provider behavior or product scope is uncertain.
- Avoid unsupported public claims about provider quotas, model availability, or official integrations.

## Architecture Direction

- Use a core domain that depends on interfaces, not concrete provider CLIs.
- Treat `ProviderAdapter`, `WorkflowEngine`, `SessionStore`, `UsageTracker`, and `ContextBuilder` as separate responsibilities.
- Prefer normalized artifacts over hidden process state so another provider can continue the work.
- Make local privacy and readable failure modes part of the product design, not an afterthought.

## Output Expected

Produce one or more of:

- A short product decision with rationale, constraints, and tradeoffs.
- An MVP boundary list with explicit non-goals.
- A roadmap update that separates now, next, and later.
- A docs update recommendation for `docs/PRODUCT.md`, `docs/ARCHITECTURE.md`, or `docs/ROADMAP.md`.

## Common Mistakes

- Making the MVP depend on paid APIs.
- Designing cloud sync, hosted execution, or account systems before the local CLI workflow exists.
- Claiming official provider usage limits or capabilities without a documented source.
- Letting provider names leak into core workflow logic instead of adapter contracts.
