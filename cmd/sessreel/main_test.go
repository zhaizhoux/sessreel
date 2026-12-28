package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEndToEndBinaryDemo(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "sessreel")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build sessreel: %v\n%s", err, string(out))
	}
	out, err := exec.Command(bin, "demo").CombinedOutput()
	if err != nil {
		t.Fatalf("demo failed: %v\n%s", err, string(out))
	}
	s := string(out)
	for _, want := range []string{"[USER]", "[REDACTED_EMAIL]", "Bearer [REDACTED]", "0 external CDN deps"} {
		if !strings.Contains(s, want) {
			t.Fatalf("demo output missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "demo_live_bearer_token_99887766") || strings.Contains(s, "ops@acme.example") {
		t.Fatalf("secret or email leaked in demo output:\n%s", s)
	}
}
