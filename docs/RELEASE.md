# Release

## Purpose

This document describes the local release process for AgentBridge v0.1.0.

## Local Build

```bash
go test ./...
go build -o bin/agentbridge ./cmd/agentbridge
```

## Cross-Platform Builds

```bash
mkdir -p dist
GOOS=darwin GOARCH=arm64 go build -o dist/agentbridge-darwin-arm64 ./cmd/agentbridge
GOOS=linux GOARCH=amd64 go build -o dist/agentbridge-linux-amd64 ./cmd/agentbridge
GOOS=windows GOARCH=amd64 go build -o dist/agentbridge-windows-amd64.exe ./cmd/agentbridge
```

## Version Tagging

Use semantic version tags:

```bash
git tag v0.1.0
git push origin v0.1.0
```

Only tag after tests pass, release notes are written, and generated binaries are built from a clean source tree.

## GitHub Release Checklist

- Confirm GitHub Actions CI is green for the release commit.
- Confirm `go test ./...` passes.
- Confirm `go build ./cmd/agentbridge` passes.
- Confirm no `.agentbridge/` runtime files or local binaries are committed.
- Review `README.md` for current commands and limitations.
- Review `docs/PROVIDERS.md` for provider syntax assumptions.
- Attach cross-platform binaries if publishing binary artifacts.
- Include release notes with known limitations and upgrade notes.

## Future Packaging

A Homebrew formula is a future step. Do not publish a formula until the CLI install path, binary names, and release artifact names have stabilized.
