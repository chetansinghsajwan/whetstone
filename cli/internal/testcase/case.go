// Package testcase reads the test cases: what the agent is asked, which files it starts with and
// how its work is checked.
package testcase

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// DefaultTools are the tools every test agent may use. Bash is left out on purpose: a case that
// needs it lists it itself.
var DefaultTools = []string{"Skill", "Read", "Write", "Edit", "Glob", "Grep"}

// DefaultTimeout is how long the agent may run before the case fails.
const DefaultTimeout = 300 * time.Second

// Kind is a way to check the agent's work.
type Kind string

// The assertion kinds.
const (
	Contains       Kind = "contains"
	NotContains    Kind = "not_contains"
	Matches        Kind = "matches"
	FileExists     Kind = "file_exists"
	FileContains   Kind = "file_contains"
	Command        Kind = "command"
	Judge          Kind = "judge"
	SkillLoaded    Kind = "skill_loaded"
	SkillNotLoaded Kind = "skill_not_loaded"
	ToolUsed       Kind = "tool_used"
	ToolOrder      Kind = "tool_order"
)

var kinds = []Kind{
	Contains, NotContains, Matches, FileExists, FileContains, Command, Judge,
	SkillLoaded, SkillNotLoaded, ToolUsed, ToolOrder,
}

// Assertion is one check on the agent's final answer, on the files it left in the workspace, or
// on the tools and skills it used.
type Assertion struct {
	Kind Kind
	// Value is the text, regex, shell command, judge rubric, skill name, tool name or
	// comma-separated tool names in order, depending on the kind. A skill kind defaults to the
	// skill under test.
	Value string
	// Path is the workspace file for the file kinds, empty for the others.
	Path string
}

// Fixture is a file written into the workspace before the agent starts.
type Fixture struct {
	// Path is where the file goes, relative to the workspace.
	Path    string
	Content string
}

// Case is one test: a prompt for the agent and the assertions its work must pass.
type Case struct {
	// Skill is the skill under test, the name of its folder in skills/.
	Skill string
	// Name is the file name without the extension.
	Name       string
	Prompt     string
	Assertions []Assertion
	Fixtures   []Fixture
	Tools      []string
	Timeout    time.Duration
	// Source is the case file, for error messages.
	Source string
	// Hash is the SHA-256 of the case file, so an edit shows as a new case.
	Hash string
}

type rawCase struct {
	Prompt     string         `toml:"prompt"`
	Tools      *[]string      `toml:"tools"`
	TimeoutS   int            `toml:"timeout_s"`
	Assertions []rawAssertion `toml:"assertions"`
	Fixtures   []rawFixture   `toml:"fixtures"`
}

type rawAssertion struct {
	Type  string `toml:"type"`
	Value string `toml:"value"`
	Path  string `toml:"path"`
}

type rawFixture struct {
	Path    string `toml:"path"`
	Content string `toml:"content"`
}

// Load reads the case file at path, which belongs to skill, and names the case after the file.
func Load(skill, path string) (Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Case{}, fmt.Errorf("read the case: %w", err)
	}
	var raw rawCase
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return Case{}, fmt.Errorf("%s: invalid TOML: %w", path, err)
	}
	if raw.Prompt == "" {
		return Case{}, fmt.Errorf("%s: `prompt` is required", path)
	}
	if len(raw.Assertions) == 0 {
		return Case{}, fmt.Errorf("%s: at least one [[assertions]] entry is required", path)
	}

	c := Case{
		Skill:   skill,
		Name:    strings.TrimSuffix(filepath.Base(path), ".toml"),
		Prompt:  raw.Prompt,
		Tools:   DefaultTools,
		Timeout: DefaultTimeout,
		Source:  path,
		Hash:    hash(data),
	}
	if raw.Tools != nil {
		c.Tools = *raw.Tools
	}
	if raw.TimeoutS > 0 {
		c.Timeout = time.Duration(raw.TimeoutS) * time.Second
	}
	for _, item := range raw.Assertions {
		assertion, err := newAssertion(skill, item)
		if err != nil {
			return Case{}, fmt.Errorf("%s: %w", path, err)
		}
		c.Assertions = append(c.Assertions, assertion)
	}
	for _, item := range raw.Fixtures {
		if item.Path == "" {
			return Case{}, fmt.Errorf("%s: a fixture needs `path` and `content`", path)
		}
		c.Fixtures = append(c.Fixtures, Fixture(item))
	}
	return c, nil
}

// newAssertion turns one [[assertions]] table into an assertion, checking its fields fit its kind.
func newAssertion(skill string, raw rawAssertion) (Assertion, error) {
	kind := Kind(raw.Type)
	if !known(kind) {
		return Assertion{}, fmt.Errorf("unknown assertion type %q, use one of %s", raw.Type, kindList())
	}
	value := raw.Value
	if (kind == SkillLoaded || kind == SkillNotLoaded) && value == "" {
		value = skill
	}
	switch {
	case kind == FileExists && raw.Path == "":
		return Assertion{}, fmt.Errorf("`file_exists` needs `path`")
	case kind == FileContains && (raw.Path == "" || value == ""):
		return Assertion{}, fmt.Errorf("`file_contains` needs `path` and `value`")
	case kind != FileExists && kind != FileContains && value == "":
		return Assertion{}, fmt.Errorf("`%s` needs `value`", kind)
	}
	return Assertion{Kind: kind, Value: value, Path: raw.Path}, nil
}

func known(kind Kind) bool {
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

func kindList() string {
	names := make([]string, len(kinds))
	for i, k := range kinds {
		names[i] = string(k)
	}
	return strings.Join(names, ", ")
}

func hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
