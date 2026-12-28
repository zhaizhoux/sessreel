# sessreel

[![CI](https://github.com/zhaizhoux/sessreel/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/sessreel/actions/workflows/ci.yml)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](#快速开始)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **将 Claude Code / Codex CLI / 通用 JSONL 编码 Agent 会话日志一键转换为脱敏、零 CDN 的交互式单文件 HTML 回放页面或 GitHub Issue/PR Markdown 复盘摘要（自动抹除 API Key、Bearer Token、邮箱与 `/Users/<name>` 本机路径）。**

[English Documentation (README.md)](README.md)

---

## 快速开始

```bash
go install github.com/zhaizhoux/sessreel/cmd/sessreel@latest
sessreel demo
sessreel export --format html session.jsonl -o replay.html
```

基于 [MIT License](LICENSE) 开源。
