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

func TestItNeedsADatabase(t *testing.T) {
	t.Setenv("WHETSTONE_DATABASE_URL", "")
	var stdout, stderr bytes.Buffer

	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("run = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "WHETSTONE_DATABASE_URL") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
