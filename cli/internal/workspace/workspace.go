// Package workspace builds the folder an agent works in, holding only the skill under test and the
// case's files.
package workspace

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chetansinghsajwan/whetstone/cli/internal/skill"
	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
)

// Build creates the workspace of a case in dir, which must not exist yet. The skill goes in
// without its tests and the fixtures are written beside it.
func Build(root string, c testcase.Case, dir string) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
		return fmt.Errorf("make the workspace: %w", err)
	}
	if err := os.Mkdir(dir, 0o750); err != nil {
		return fmt.Errorf("make the workspace: %w", err)
	}
	if err := skill.Install(filepath.Join(root, "skills", c.Skill), filepath.Join(dir, ".claude", "skills", c.Skill)); err != nil {
		return err
	}
	for _, f := range c.Fixtures {
		if !filepath.IsLocal(f.Path) {
			return fmt.Errorf("%s: fixture path %q leaves the workspace", c.Source, f.Path)
		}
		target := filepath.Join(dir, f.Path)
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return fmt.Errorf("write fixture %s: %w", f.Path, err)
		}
		if err := os.WriteFile(target, []byte(f.Content), 0o600); err != nil {
			return fmt.Errorf("write fixture %s: %w", f.Path, err)
		}
	}
	return nil
}
