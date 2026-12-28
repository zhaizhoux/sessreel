# sessreel

[![CI](https://github.com/zhaizhoux/sessreel/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/sessreel/actions/workflows/ci.yml)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](#quick-start)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **Turn raw Claude Code, Codex CLI, or JSONL agent transcripts into secret-redacted, zero-CDN interactive HTML postmortem replays or GitHub Issue/PR Markdown summaries — automatically scrubbing API keys, Bearer tokens, emails, and `/Users/<name>` home paths before you share.**

[中文文档 (README_CN.md)](README_CN.md)

---

## Quick Start

```bash
go install github.com/zhaizhoux/sessreel/cmd/sessreel@latest

# 100% offline showcase scrubbing secrets, emails, and user home paths
sessreel demo

# Export a Claude Code / Codex JSONL session to standalone interactive HTML
sessreel export --format html --title "Auth Fix Postmortem" session.jsonl -o replay.html

# Export a concise GitHub Issue / PR Markdown timeline
sessreel export --format markdown session.jsonl -o summary.md
```

Real `sessreel demo` output:

```text
## Payments API 500 Debugging Postmortem

- **Turns:** 4 | **Tool Calls:** 1 | **Errors:** 1 | **Tokens:** 4150 in / 930 out | **Secrets/Paths Redacted:** 4

### #1 USER
Debug 500 error in /Users/[USER]/repos/payments-api reported by [REDACTED_EMAIL]

### #3 TOOL [ERROR]
FAIL TestCharge: upstream rejected Authorization: Bearer [REDACTED]

Generated standalone replay HTML (3175 bytes, 0 external CDN deps, 4 secrets/paths scrubbed)
```

## Development & Verification

```bash
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```

Licensed under the [MIT License](LICENSE).
