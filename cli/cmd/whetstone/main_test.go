package main

import (
	"bytes"
	"os"
	"path/filepath"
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
	for args, want := range map[string]string{"": "Usage:", "nope": "unknown command"} {
		var stdout, stderr bytes.Buffer

		if code := run(strings.Fields(args), &stdout, &stderr); code != 2 {
			t.Fatalf("run(%q) = %d, want 2", args, code)
		}
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("run(%q) stderr = %q, want %q", args, stderr.String(), want)
		}
	}
}

// repoWithOneCase writes a repo holding the skill demo and one case, and returns its root.
func repoWithOneCase(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	cases := filepath.Join(root, "skills", "demo", "tests", "cases")
	if err := os.MkdirAll(cases, 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(root, "skills", "demo", "SKILL.md"): "---\nname: demo\n---\n",
		filepath.Join(cases, "greet.toml"):                "prompt = \"Say hi\"\n[[assertions]]\ntype = \"contains\"\nvalue = \"hi\"\n",
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestListPrintsTheCases(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"run", "--list", "--repo", repoWithOneCase(t)}, &stdout, &stderr)

	if code != 0 || strings.TrimSpace(stdout.String()) != "demo/greet" {
		t.Fatalf("run = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestAnUnknownSkillExits2(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"run", "--list", "--repo", repoWithOneCase(t), "--skill", "nope"}, &stdout, &stderr)

	if code != 2 || !strings.Contains(stderr.String(), "no skill named") {
		t.Fatalf("run = %d, stderr = %q", code, stderr.String())
	}
}

func TestAnUnknownFlagExits2(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := run([]string{"run", "--nope"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run = %d, want 2", code)
	}
}

func TestJobsMustBePositive(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"run", "--repo", repoWithOneCase(t), "--jobs", "0"}, &stdout, &stderr)

	if code != 2 {
		t.Fatalf("run = %d, want 2", code)
	}
}

func TestADryRunCostsNothingAndSavesNothing(t *testing.T) {
	var stdout, stderr bytes.Buffer
	outbox := t.TempDir()

	code := run([]string{"run", "--dry-run", "--repo", repoWithOneCase(t), "--outbox", outbox}, &stdout, &stderr)

	if code != 0 || !strings.Contains(stdout.String(), "DRY   demo/greet") || !strings.Contains(stdout.String(), "1/1 cases valid") {
		t.Fatalf("run = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	if saved, _ := filepath.Glob(filepath.Join(outbox, "*")); len(saved) != 0 {
		t.Fatalf("a dry run saved %v", saved)
	}
}
