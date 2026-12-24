package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionPrintsTheVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"-version"}, &stdout, &stderr)

	if code != 0 || strings.TrimSpace(stdout.String()) != "whetstone-server "+version {
		t.Fatalf("run = %d, stdout = %q", code, stdout.String())
	}
}

func TestItNeedsAToken(t *testing.T) {
	for _, token := range []string{"", "too-short"} {
		t.Setenv("WHETSTONE_TOKEN", token)
		t.Setenv("WHETSTONE_DATABASE_URL", "postgresql://unused")
		var stdout, stderr bytes.Buffer

		if code := run(nil, &stdout, &stderr); code != 2 {
			t.Fatalf("token %q: run = %d, want 2", token, code)
		}
		if !strings.Contains(stderr.String(), "WHETSTONE_TOKEN") {
			t.Fatalf("token %q: stderr = %q", token, stderr.String())
		}
	}
}

func TestItNeedsADatabase(t *testing.T) {
	t.Setenv("WHETSTONE_TOKEN", "test-token-0123456789")
	t.Setenv("WHETSTONE_DATABASE_URL", "")
	var stdout, stderr bytes.Buffer

	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("run = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "WHETSTONE_DATABASE_URL") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
