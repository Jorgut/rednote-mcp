# Rednote MCP

A policy-first MCP project for Xiaohongshu / RedNote integrations.

## Current scope

Version 0.1.0 is an informational MCP scaffold. It exposes `rednote_capabilities` over stdio and performs no account login, scraping, browser automation, publishing, or engagement actions.

The capability registry deliberately separates `available`, `planned`, and `disabled` features. A feature must not move to `available` until its official authorization, current platform policy, and implementation safety have been reviewed.

## Run

Requires Go 1.24 or newer.

```sh
go run ./cmd/rednote
```

The MCP server communicates over stdin/stdout. Keep diagnostics on stderr; do not expose this process as an unauthenticated network service.

## Policy baseline

Research snapshot: 2026-10-30. The official Open Platform documents OAuth 2.0 and the `basic_info` scope as currently available. Read-note and write-note scopes are listed as planned; `write_notes` requires additional review. The separate Share Open Platform advertises app-mediated sharing, but its homepage currently says intake is paused.

Sources and monitoring design are recorded in [`docs/policy-and-risk.md`](docs/policy-and-risk.md). These notes are a dated snapshot, not a guarantee of current authorization. Recheck the linked official sources before enabling account-facing functionality.
