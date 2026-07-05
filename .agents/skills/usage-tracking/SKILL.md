---
name: usage-tracking
description: Use when tracking usage, limits, quotas, subscription state, local estimates, provider-reported usage, warnings, dashboards, or usage-related claims.
---

# Usage Tracking

## Core Rule

Separate official provider-reported usage from local estimated usage. Never claim exact remaining subscription quota unless a provider CLI exposes that value in documented output.

## Usage Categories

- Official provider-reported usage: Values directly exposed by a provider CLI or documented provider command.
- Local estimated usage: AgentBridge observations such as step count, process duration, prompt size estimate, output size estimate, and provider/model labels.
- User-entered limits: Optional local budgets configured by the user.

Always label which category is being displayed.

## Tracking Rules

- Store local usage records in structured local storage.
- Include provider, model, workflow step, start time, duration, exit status, and estimate confidence.
- Avoid storing full prompts or outputs unless the user explicitly enables artifact capture and the data is redacted.
- Do not infer subscription reset times, remaining messages, token balances, or hidden provider quotas.
- If provider usage cannot be read, say so plainly.

## Display Rules

Use wording such as:

- "Local estimate"
- "Provider-reported"
- "Unknown"
- "Not exposed by this CLI"

Avoid wording such as:

- "You have exactly N requests left"
- "Subscription quota remaining"
- "Official usage" unless it is directly provider-reported.

## Output Expected

Produce one or more of:

- Usage data model.
- Local estimate algorithm notes.
- Provider-reported usage boundaries.
- CLI display wording.
- Docs updates for `docs/USAGE_TRACKING.md`.

## Common Mistakes

- Treating local estimates as official limits.
- Inventing quota endpoints or commands.
- Storing prompts or secrets in usage logs.
- Making public README claims that the project can track exact subscription quota without documented support.
