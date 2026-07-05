# Workflow Spec

## Purpose

`workflow.yml` defines how AgentBridge routes a coding task across providers, models, modes, and handoff steps.

## Current Assumptions

- Workflows are sequential for MVP.
- Provider/model values are configurable and machine-dependent.
- Steps should produce normalized artifacts after execution.
- YAML validation should fail early on ambiguous or unsupported fields.
- The MVP parser uses goccy/go-yaml.

## MVP Scope

- Workflow metadata such as `version` and `name`.
- Steps with `id`, `provider`, `model`, `mode`, `prompt`, `input_from`, and `continue_on_error`.
- Sequential handoff from one step's artifacts to the next step's prompt context.
- Stop on failure unless `continue_on_error` is true.
- Route every step through a provider adapter.

## MVP Step Shape

```yaml
version: 1
name: sample-handoff
steps:
  - id: research
    provider: claude
    model: sonnet
    mode: research
    prompt: Inspect the repository.
  - id: implementation
    provider: codex
    model: gpt-5.5
    mode: write
    input_from:
      - research
    continue_on_error: false
    prompt: Implement the plan.
```

## Non-Goals

- Parallel execution.
- Arbitrary shell pipelines.
- Destructive actions without review.
- Provider-specific command flags inside the core workflow schema.
- Retry policies beyond `continue_on_error`.

## Open Questions

- Should prompts be inline strings, file references, or both?
- What validation errors should be warnings vs hard failures?
- How should workflows reference external artifacts?
- How much conditional branching belongs after the MVP schema stabilizes?
