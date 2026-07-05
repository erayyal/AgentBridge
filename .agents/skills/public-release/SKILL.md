---
name: public-release
description: Use when preparing AgentBridge for public GitHub release, README content, docs, examples, license, install instructions, privacy/security claims, or release polish.
---

# Public Release

## Core Rule

Keep public-facing material accurate, modest, and useful. AgentBridge should present itself as a local orchestration tool over existing CLIs, not as an official provider product or a quota oracle.

## Release Content Checks

- README and docs explain local-first behavior.
- Installation instructions do not require provider API keys for the main flow.
- Examples use fake paths, fake session IDs, and configurable provider/model values.
- Privacy and security claims are limited to implemented behavior.
- Provider names are used factually without implying official partnership.
- License and contribution guidance are clear before public launch.

## Documentation Expectations

Public docs should cover:

- What AgentBridge does.
- What it does not do.
- Supported and planned providers.
- Auth model.
- Workflow file example.
- Session artifacts.
- Usage tracking limitations.
- Security and privacy defaults.

## Output Expected

Produce one or more of:

- Release readiness checklist.
- README or docs outline.
- Example review.
- Unsupported-claim audit.
- Installation guidance.
- Privacy and security wording.

## Common Mistakes

- Overstating provider support before adapters exist.
- Claiming exact subscription usage tracking.
- Publishing examples with real secrets or private local paths.
- Making API-key setup sound required for the default workflow.
