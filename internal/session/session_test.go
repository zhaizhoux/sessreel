package session

import (
	"strings"
	"testing"
)

func TestParseScrubAndRenderHTMLMarkdown(t *testing.T) {
	jsonl := strings.Join([]string{
		`{"timestamp":"2026-12-28T09:00:00Z","message":{"role":"user","content":"Fix failing test in /Users/alice/work/app"}}`,
		`{"timestamp":"2026-12-28T09:00:05Z","message":{"role":"assistant","usage":{"input_tokens":1200,"output_tokens":350},"content":[{"type":"tool_use","name":"bash","input":{"cmd":"go test ./..."}}]}}`,
		`{"timestamp":"2026-12-28T09:00:07Z","message":{"role":"user","content":[{"type":"tool_result","is_error":true,"content":"FAIL: header Bearer demo_secret_98765432101234 from dev@acme.example"}]}}`,
	}, "\n")

	rep, err := ParseJSONL(strings.NewReader(jsonl), "Auth Bug Postmortem", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Turns) != 3 || rep.ToolCallCount != 1 || rep.ErrorCount != 1 || rep.TotalInTok != 1200 {
		t.Fatalf("unexpected parsed replay stats: %+v", rep)
	}
	if rep.RedactedCount < 3 {
		t.Fatalf("expected >=3 redactions (home path, bearer, email), got %d", rep.RedactedCount)
	}

	md := RenderMarkdown(rep)
	htmlOut := RenderHTML(rep)
	for _, forbidden := range []string{"/Users/alice/", "demo_secret_98765432101234", "dev@acme.example"} {
		if strings.Contains(md, forbidden) || strings.Contains(htmlOut, forbidden) {
			t.Fatalf("redaction missed %q!", forbidden)
		}
	}
	if !strings.Contains(htmlOut, "<!doctype html>") || !strings.Contains(htmlOut, "Filter turns") {
		t.Fatalf("HTML replay missing interactive UI")
	}
}
