package session

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
)

// Turn represents one normalized event in an AI coding-agent session transcript.
type Turn struct {
	Index        int    `json:"index"`
	Timestamp    string `json:"timestamp,omitempty"`
	Role         string `json:"role"` // "user", "assistant", "tool", "error"
	ToolName     string `json:"tool_name,omitempty"`
	Content      string `json:"content"`
	InputTokens  int64  `json:"input_tokens,omitempty"`
	OutputTokens int64  `json:"output_tokens,omitempty"`
	IsError      bool   `json:"is_error,omitempty"`
}

// Replay holds a normalized, secret/PII-redacted coding-agent session.
type Replay struct {
	Title         string `json:"title"`
	Turns         []Turn `json:"turns"`
	TotalInTok    int64  `json:"total_input_tokens"`
	TotalOutTok   int64  `json:"total_output_tokens"`
	ToolCallCount int    `json:"tool_calls"`
	ErrorCount    int    `json:"errors"`
	RedactedCount int    `json:"redacted_items"`
}

var scrubRules = []struct {
	re  *regexp.Regexp
	rep string
}{
	{regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{12,}`), "Bearer [REDACTED]"},
	{regexp.MustCompile(`\bsk-(proj-|ant-)?[A-Za-z0-9_-]{20,}\b`), "[REDACTED_API_KEY]"},
	{regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`), "[REDACTED_GH_TOKEN]"},
	{regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`), "[REDACTED_GH_PAT]"},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "[REDACTED_AWS_KEY]"},
	{regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`), "[REDACTED_PRIVATE_KEY]"},
	{regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`), "[REDACTED_EMAIL]"},
	{regexp.MustCompile(`/(Users|home)/[A-Za-z0-9._-]+/`), "/$1/[USER]/"},
}

// Scrub removes secrets, emails, and local user home paths from text before sharing.
func Scrub(s string) (string, int) {
	out := s
	hits := 0
	for _, r := range scrubRules {
		if c := len(r.re.FindAllStringIndex(out, -1)); c > 0 {
			out = r.re.ReplaceAllString(out, r.rep)
			hits += c
		}
	}
	return out, hits
}

// ParseJSONL parses Claude Code, Codex CLI, or generic role/content JSONL session logs
// into a redacted Replay ready for HTML or Markdown export.
func ParseJSONL(r io.Reader, title string, redact bool) (Replay, error) {
	if strings.TrimSpace(title) == "" {
		title = "Agent Session Replay"
	}
	rep := Replay{Title: title}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)

	idx := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(line), &obj) != nil {
			continue
		}
		turn, ok := normalizeRecord(obj)
		if !ok {
			continue
		}
		idx++
		turn.Index = idx
		if redact {
			clean, hits := Scrub(turn.Content)
			turn.Content = clean
			rep.RedactedCount += hits
		}
		rep.TotalInTok += turn.InputTokens
		rep.TotalOutTok += turn.OutputTokens
		if turn.ToolName != "" {
			rep.ToolCallCount++
		}
		if turn.IsError {
			rep.ErrorCount++
		}
		rep.Turns = append(rep.Turns, turn)
	}
	return rep, sc.Err()
}

func normalizeRecord(obj map[string]any) (Turn, bool) {
	var t Turn
	if ts, ok := obj["timestamp"].(string); ok {
		t.Timestamp = ts
	}
	// Support both flat {role, content} and Claude Code nested {type, message: {role, content, usage}}
	src := obj
	if msg, ok := obj["message"].(map[string]any); ok {
		src = msg
	}
	if role, ok := src["role"].(string); ok {
		t.Role = strings.ToLower(role)
	} else if typ, ok := obj["type"].(string); ok {
		t.Role = strings.ToLower(typ)
	}
	if tool, ok := src["tool_name"].(string); ok {
		t.ToolName = tool
	} else if tool, ok := obj["tool"].(string); ok {
		t.ToolName = tool
	}
	if isErr, ok := obj["is_error"].(bool); ok {
		t.IsError = isErr
	}

	// Extract usage tokens
	if u, ok := src["usage"].(map[string]any); ok {
		t.InputTokens = maxInt64(asInt64(u["input_tokens"]), asInt64(u["prompt_tokens"]))
		t.OutputTokens = maxInt64(asInt64(u["output_tokens"]), asInt64(u["completion_tokens"]))
	}

	// Extract content (string or Claude content blocks array)
	switch c := src["content"].(type) {
	case string:
		t.Content = c
	case []any:
		var parts []string
		for _, item := range c {
			bm, _ := item.(map[string]any)
			bt, _ := bm["type"].(string)
			switch bt {
			case "text":
				if txt, ok := bm["text"].(string); ok {
					parts = append(parts, txt)
				}
			case "tool_use":
				name, _ := bm["name"].(string)
				t.ToolName = name
				inp, _ := json.Marshal(bm["input"])
				parts = append(parts, fmt.Sprintf("[tool_use %s] %s", name, string(inp)))
			case "tool_result":
				t.Role = "tool"
				if isE, ok := bm["is_error"].(bool); ok && isE {
					t.IsError = true
				}
				if txt, ok := bm["content"].(string); ok {
					parts = append(parts, txt)
				}
			}
		}
		t.Content = strings.Join(parts, "\n")
	}

	if t.Role == "" && t.Content == "" {
		return Turn{}, false
	}
	if t.Role == "" {
		t.Role = "assistant"
	}
	if strings.Contains(strings.ToLower(t.Content), "error:") || strings.Contains(strings.ToLower(t.Content), "fail") && t.Role == "tool" {
		t.IsError = true
	}
	return t, true
}

// RenderMarkdown produces a concise, shareable GitHub Issue / PR postmortem summary.
func RenderMarkdown(rep Replay) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", rep.Title)
	fmt.Fprintf(&b, "- **Turns:** %d | **Tool Calls:** %d | **Errors:** %d | **Tokens:** %d in / %d out | **Secrets/Paths Redacted:** %d\n\n",
		len(rep.Turns), rep.ToolCallCount, rep.ErrorCount, rep.TotalInTok, rep.TotalOutTok, rep.RedactedCount)
	for _, t := range rep.Turns {
		label := strings.ToUpper(t.Role)
		if t.ToolName != "" {
			label += " (`" + t.ToolName + "`)"
		}
		if t.IsError {
			label += " [ERROR]"
		}
		fmt.Fprintf(&b, "### #%d %s\n", t.Index, label)
		if t.InputTokens > 0 || t.OutputTokens > 0 {
			fmt.Fprintf(&b, "_Tokens: %d in / %d out_\n\n", t.InputTokens, t.OutputTokens)
		}
		fmt.Fprintf(&b, "```text\n%s\n```\n\n", strings.TrimSpace(t.Content))
	}
	return b.String()
}

// RenderHTML builds a zero-CDN, single-file interactive postmortem replay page.
func RenderHTML(rep Replay) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s — sessreel</title>
<style>
:root{--bg:#0d1117;--card:#161b22;--border:#30363d;--fg:#e6edf3;--muted:#8b949e;--user:#58a6ff;--asst:#3fb950;--tool:#d29922;--err:#f85149}
body{margin:0;padding:24px;background:var(--bg);color:var(--fg);font:14px/1.5 -apple-system,BlinkMacSystemFont,Segoe UI,Helvetica,Arial,sans-serif}
.wrap{max-width:960px;margin:0 auto}
header{border-bottom:1px solid var(--border);padding-bottom:16px;margin-bottom:20px}
.stats{display:flex;gap:16px;flex-wrap:wrap;color:var(--muted);font-size:13px;margin-top:8px}
.stat b{color:var(--fg)}
input#q{width:100%%;box-sizing:border-box;padding:10px 12px;margin:12px 0 20px;background:var(--card);border:1px solid var(--border);border-radius:8px;color:var(--fg)}
.turn{background:var(--card);border:1px solid var(--border);border-left:4px solid var(--asst);border-radius:8px;margin-bottom:12px;padding:12px 16px}
.turn.user{border-left-color:var(--user)}
.turn.tool{border-left-color:var(--tool)}
.turn.err{border-left-color:var(--err)}
.meta{display:flex;justify-content:space-between;font-size:12px;color:var(--muted);margin-bottom:8px}
.badge{font-weight:700;text-transform:uppercase;color:var(--fg)}
pre{margin:0;white-space:pre-wrap;word-break:break-word;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:13px}
</style>
</head>
<body><div class="wrap">
<header>
  <h1>%s</h1>
  <div class="stats">
    <span class="stat">Turns: <b>%d</b></span>
    <span class="stat">Tool Calls: <b>%d</b></span>
    <span class="stat">Errors: <b>%d</b></span>
    <span class="stat">Tokens: <b>%d in / %d out</b></span>
    <span class="stat">Redacted Secrets/Paths: <b>%d</b></span>
  </div>
  <input id="q" type="search" placeholder="Filter turns by keyword, tool name, or error...">
</header>
<main id="turns">
`, html.EscapeString(rep.Title), html.EscapeString(rep.Title),
		len(rep.Turns), rep.ToolCallCount, rep.ErrorCount, rep.TotalInTok, rep.TotalOutTok, rep.RedactedCount)

	for _, t := range rep.Turns {
		cls := t.Role
		if t.IsError {
			cls += " err"
		}
		badge := strings.ToUpper(t.Role)
		if t.ToolName != "" {
			badge += " · " + t.ToolName
		}
		if t.IsError {
			badge += " · ERROR"
		}
		tokStr := ""
		if t.InputTokens > 0 || t.OutputTokens > 0 {
			tokStr = fmt.Sprintf("%d in / %d out tok", t.InputTokens, t.OutputTokens)
		}
		fmt.Fprintf(&b, `<section class="turn %s"><div class="meta"><span class="badge">#%d %s</span><span>%s</span></div><pre>%s</pre></section>`+"\n",
			html.EscapeString(cls), t.Index, html.EscapeString(badge), html.EscapeString(tokStr), html.EscapeString(t.Content))
	}

	b.WriteString(`</main></div>
<script>
document.getElementById('q').addEventListener('input',function(e){
  var v=e.target.value.toLowerCase();
  document.querySelectorAll('.turn').forEach(function(el){
    el.style.display=el.textContent.toLowerCase().indexOf(v)>=0?'':'none';
  });
});
</script>
</body></html>
`)
	return b.String()
}

func asInt64(v any) int64 {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return 0
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
