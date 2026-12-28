package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhaizhoux/sessreel/internal/session"
)

var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "export":
		return cmdExport(args[1:], stdin, stdout, stderr)
	case "demo":
		return cmdDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "sessreel %s\n", version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "sessreel: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `sessreel %s — Coding-Agent Session Redactor & Zero-CDN Shareable HTML Postmortem Exporter

Turn raw Claude Code / Codex CLI / JSONL agent transcripts into secret-redacted,
zero-CDN interactive HTML replays or GitHub Issue/PR Markdown summaries.

Usage:
  sessreel <command> [flags]

Commands:
  export   Convert a JSONL transcript to redacted html, markdown, or json (--format html|markdown|json)
  demo     Run a 100%% offline showcase scrubbing secrets/paths and exporting Markdown + HTML replay
  version  Print sessreel version
`, version)
}

func cmdExport(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "html", "Output format: html, markdown, or json")
	title := fs.String("title", "Agent Session Replay", "Replay title")
	redact := fs.Bool("redact", true, "Scrub API keys, Bearer tokens, emails, and user home paths")
	outPath := fs.String("o", "", "Write output to file instead of stdout")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	var r io.Reader = stdin
	if fs.NArg() > 0 && fs.Arg(0) != "-" {
		f, err := os.Open(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "sessreel export: %v\n", err)
			return 2
		}
		defer f.Close()
		r = f
	}

	rep, err := session.ParseJSONL(r, *title, *redact)
	if err != nil {
		fmt.Fprintf(stderr, "sessreel export: %v\n", err)
		return 2
	}

	var rendered string
	switch strings.ToLower(*format) {
	case "markdown", "md":
		rendered = session.RenderMarkdown(rep)
	case "json":
		b, _ := json.MarshalIndent(rep, "", "  ")
		rendered = string(b) + "\n"
	default:
		rendered = session.RenderHTML(rep)
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(rendered), 0o644); err != nil {
			fmt.Fprintf(stderr, "sessreel export write: %v\n", err)
			return 2
		}
		fmt.Fprintf(stdout, "Wrote %s (%d turns, %d tools, %d errors, %d secrets/paths redacted)\n",
			*outPath, len(rep.Turns), rep.ToolCallCount, rep.ErrorCount, rep.RedactedCount)
		return 0
	}
	_, _ = io.WriteString(stdout, rendered)
	return 0
}

func cmdDemo(stdout, stderr io.Writer) int {
	sample := strings.Join([]string{
		`{"timestamp":"2026-12-28T09:00:00Z","message":{"role":"user","content":"Debug 500 error in /Users/bob/repos/payments-api reported by ops@acme.example"}}`,
		`{"timestamp":"2026-12-28T09:00:04Z","message":{"role":"assistant","usage":{"input_tokens":1850,"output_tokens":410},"content":[{"type":"tool_use","name":"run_command","input":{"cmd":"go test ./internal/payments"}}]}}`,
		`{"timestamp":"2026-12-28T09:00:06Z","message":{"role":"user","content":[{"type":"tool_result","is_error":true,"content":"FAIL TestCharge: upstream rejected Authorization: Bearer demo_live_bearer_token_99887766"}]}}`,
		`{"timestamp":"2026-12-28T09:00:12Z","message":{"role":"assistant","usage":{"input_tokens":2300,"output_tokens":520},"content":"Fixed token refresh header in /Users/bob/repos/payments-api/client.go; all tests now pass."}}`,
	}, "\n")

	rep, err := session.ParseJSONL(strings.NewReader(sample), "Payments API 500 Debugging Postmortem", true)
	if err != nil {
		fmt.Fprintf(stderr, "sessreel demo: %v\n", err)
		return 2
	}

	tmp, _ := os.MkdirTemp("", "sessreel-demo-*")
	defer os.RemoveAll(tmp)
	htmlPath := filepath.Join(tmp, "replay.html")
	htmlStr := session.RenderHTML(rep)
	_ = os.WriteFile(htmlPath, []byte(htmlStr), 0o644)

	fmt.Fprintln(stdout, "=== 1/2 REDACTED GITHUB ISSUE / PR MARKDOWN SUMMARY ===")
	fmt.Fprint(stdout, session.RenderMarkdown(rep))
	fmt.Fprintln(stdout, "=== 2/2 ZERO-CDN INTERACTIVE HTML REPLAY ===")
	fmt.Fprintf(stdout, "Generated standalone replay HTML (%d bytes, 0 external CDN deps, %d secrets/paths scrubbed)\n",
		len(htmlStr), rep.RedactedCount)
	return 0
}
