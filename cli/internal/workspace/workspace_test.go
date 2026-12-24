package workspace_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
	"github.com/chetansinghsajwan/whetstone/cli/internal/workspace"
)

func repoWithSkill(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "skills", "demo"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "demo", "SKILL.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBuildInstallsTheSkillAndWritesTheFixtures(t *testing.T) {
	root := repoWithSkill(t)
	dir := filepath.Join(t.TempDir(), "work")
	c := testcase.Case{Skill: "demo", Fixtures: []testcase.Fixture{{Path: "a/b.txt", Content: "hello"}}}

	if err := workspace.Build(root, c, dir); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, ".claude", "skills", "demo", "SKILL.md")); err != nil {
		t.Error("the skill was not installed")
	}
	if data, err := os.ReadFile(filepath.Join(dir, "a", "b.txt")); err != nil || string(data) != "hello" {
		t.Errorf("fixture = %q, %v", data, err)
	}
}

func TestBuildRejectsAFixtureThatLeavesTheWorkspace(t *testing.T) {
	c := testcase.Case{Skill: "demo", Fixtures: []testcase.Fixture{{Path: "../out.txt", Content: "x"}}}

	err := workspace.Build(repoWithSkill(t), c, filepath.Join(t.TempDir(), "work"))

	if err == nil || !strings.Contains(err.Error(), "leaves the workspace") {
		t.Fatalf("err = %v", err)
	}
}

func TestBuildFailsWhenTheWorkspaceExists(t *testing.T) {
	if err := workspace.Build(repoWithSkill(t), testcase.Case{Skill: "demo"}, t.TempDir()); err == nil {
		t.Fatal("building over an existing workspace must fail")
	}
}
