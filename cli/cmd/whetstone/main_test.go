package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionPrintsTheVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"version"}, &stdout, &stderr)

	if code != 0 || strings.TrimSpace(stdout.String()) != "whetstone "+version {
		t.Fatalf("run = %d, stdout = %q", code, stdout.String())
	}
}

func TestNoCommandAndAnUnknownCommandExit2(t *testing.T) {
	for _, args := range [][]string{{}, {"nope"}} {
		var stdout, stderr bytes.Buffer

		if code := run(args, &stdout, &stderr); code != 2 {
			t.Fatalf("run(%v) = %d, want 2", args, code)
		}
		if !strings.Contains(stderr.String(), "usage:") {
			t.Fatalf("run(%v) stderr = %q, want the usage", args, stderr.String())
		}
	}
}
