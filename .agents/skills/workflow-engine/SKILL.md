---
name: workflow-engine
description: Use when working on workflow.yml parsing, step execution, prompt routing, mode selection, sequential handoff, retries, dependencies, or result normalization.
---

# Workflow Engine

## Core Rule

The workflow engine coordinates steps and artifacts. It does not know provider command syntax, auth mechanics, or provider-specific output formats.

## Workflow Parsing

Use `workflow.yml` as the human-editable workflow contract. Parse it with a structured YAML parser and validate it before execution.

Expected step concepts:

- `id`
- `provider`
- `model`
- `mode`
- `prompt`
- `inputs`
- `dependsOn`
- `timeout`
- `retries`
- `artifacts`

Provider and model values must remain configurable examples, not hard-coded product assumptions.

## Execution Rules

- Resolve dependencies before running a step.
- Build prompt context from normalized session artifacts.
- Route execution through the selected provider adapter.
- Run handoffs sequentially unless a future design explicitly adds safe parallelism.
- Apply retries only when the failure is retryable and the step is idempotent enough to repeat.
- Stop and ask for review before destructive operations.
- Persist step status and artifacts after every step.

## Normalized Step Artifacts

Each step should produce:

- `summary.md`
- `handoff-context.md`
- `provider-result.json`
- `changed-files.txt`
- `git-diff.patch` when applicable

## Output Expected

Produce one or more of:

- Workflow schema or validation guidance.
- Step execution plan.
- State transition design.
- Retry and failure handling rules.
- Artifact normalization design.
- Docs updates for `docs/WORKFLOW_SPEC.md`.

## Common Mistakes

- Letting workflow parsing silently accept ambiguous or misspelled fields.
- Retrying steps that may duplicate destructive changes.
- Embedding provider-specific command flags in the workflow engine.
- Treating provider output as final state before artifacts are written.
