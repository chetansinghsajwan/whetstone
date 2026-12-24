package testcase

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// casesDir is where a skill keeps its cases, relative to the skill folder.
const casesDir = "tests/cases"

// Find loads the cases of every skill under root/skills, or of one skill or one case, sorted by
// skill and then name. It fails when a case file is invalid or skill names no skill.
func Find(root, skill, name string) ([]Case, error) {
	skillsDir := filepath.Join(root, "skills")
	if skill != "" {
		if info, err := os.Stat(filepath.Join(skillsDir, skill)); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("no skill named %q in %s", skill, skillsDir)
		}
	}
	files, err := filepath.Glob(filepath.Join(skillsDir, "*", filepath.FromSlash(casesDir), "*.toml"))
	if err != nil {
		return nil, fmt.Errorf("find the cases: %w", err)
	}
	slices.Sort(files)

	var cases []Case
	for _, file := range files {
		skillName := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(file))))
		if skill != "" && skillName != skill {
			continue
		}
		if name != "" && strings.TrimSuffix(filepath.Base(file), ".toml") != name {
			continue
		}
		c, err := Load(skillName, file)
		if err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	return cases, nil
}
