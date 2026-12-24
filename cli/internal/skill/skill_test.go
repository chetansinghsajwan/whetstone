package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/skill"
)

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestHashIgnoresTheTestsAndChangesWithTheSkill(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "SKILL.md"), "a", 0o600)
	first, err := skill.Hash(dir)
	if err != nil {
		t.Fatal(err)
	}

	write(t, filepath.Join(dir, "tests", "cases", "x.toml"), "b", 0o600)
	write(t, filepath.Join(dir, "scripts", "__pycache__", "x.pyc"), "b", 0o600)
	withTests, err := skill.Hash(dir)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "SKILL.md"), "c", 0o600)
	edited, err := skill.Hash(dir)
	if err != nil {
		t.Fatal(err)
	}

	if withTests != first {
		t.Error("the tests and the bytecode must not change the hash")
	}
	if edited == first {
		t.Error("an edit to the skill must change the hash")
	}
}

func TestInstallCopiesTheSkillWithoutItsTestsAndKeepsModes(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "installed")
	write(t, filepath.Join(src, "SKILL.md"), "x", 0o600)
	write(t, filepath.Join(src, "scripts", "run.sh"), "#!/bin/sh", 0o700) // #nosec G306 -- a test script
	write(t, filepath.Join(src, "tests", "cases", "a.toml"), "x", 0o600)

	if err := skill.Install(src, dst); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dst, "SKILL.md")); err != nil {
		t.Error("SKILL.md was not installed")
	}
	if _, err := os.Stat(filepath.Join(dst, "tests")); err == nil {
		t.Error("the tests were installed")
	}
	if info, err := os.Stat(filepath.Join(dst, "scripts", "run.sh")); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("the script lost its mode: %v, %v", info, err)
	}
}
