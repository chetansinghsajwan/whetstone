package testcase_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
)

func writeCase(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "greet.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadReadsACaseAndNamesItAfterTheFile(t *testing.T) {
	path := writeCase(t, `
prompt = "Say hi"
timeout_s = 30
tools = ["Read"]

[[assertions]]
type = "contains"
value = "hi"

[[assertions]]
type = "skill_loaded"

[[fixtures]]
path = "a/b.txt"
content = "x"
`)

	c, err := testcase.Load("demo", path)
	if err != nil {
		t.Fatal(err)
	}

	if c.Name != "greet" || c.Skill != "demo" || c.Prompt != "Say hi" || c.Timeout != 30*time.Second {
		t.Fatalf("case = %+v", c)
	}
	if len(c.Tools) != 1 || c.Tools[0] != "Read" || len(c.Fixtures) != 1 || c.Hash == "" {
		t.Fatalf("case = %+v", c)
	}
	if got := c.Assertions[1]; got.Kind != testcase.SkillLoaded || got.Value != "demo" {
		t.Fatalf("a skill assertion defaults to the skill under test, got %+v", got)
	}
}

func TestLoadDefaultsTheToolsAndTheTimeout(t *testing.T) {
	c, err := testcase.Load("demo", writeCase(t, "prompt = \"p\"\n[[assertions]]\ntype = \"contains\"\nvalue = \"x\"\n"))
	if err != nil {
		t.Fatal(err)
	}

	if len(c.Tools) != len(testcase.DefaultTools) || c.Timeout != testcase.DefaultTimeout {
		t.Fatalf("case = %+v", c)
	}
}

func TestLoadAnEmptyToolListMeansNoTools(t *testing.T) {
	c, err := testcase.Load("demo", writeCase(t, "prompt = \"p\"\ntools = []\n[[assertions]]\ntype = \"contains\"\nvalue = \"x\"\n"))
	if err != nil {
		t.Fatal(err)
	}

	if len(c.Tools) != 0 {
		t.Fatalf("tools = %v, want none", c.Tools)
	}
}

func TestLoadRejectsABrokenCase(t *testing.T) {
	assertion := "[[assertions]]\ntype = \"contains\"\nvalue = \"x\"\n"
	tests := map[string]struct{ content, want string }{
		"not toml":        {"prompt = ", "invalid TOML"},
		"no prompt":       {assertion, "`prompt` is required"},
		"no assertions":   {"prompt = \"p\"\n", "at least one"},
		"unknown type":    {"prompt = \"p\"\n[[assertions]]\ntype = \"nope\"\n", "unknown assertion type"},
		"no value":        {"prompt = \"p\"\n[[assertions]]\ntype = \"contains\"\n", "needs `value`"},
		"no file path":    {"prompt = \"p\"\n[[assertions]]\ntype = \"file_exists\"\n", "needs `path`"},
		"file no value":   {"prompt = \"p\"\n[[assertions]]\ntype = \"file_contains\"\npath = \"a\"\n", "needs `path` and `value`"},
		"unknown field":   {"prompt = \"p\"\nprmpt = \"q\"\n" + assertion, "invalid TOML"},
		"fixture no path": {"prompt = \"p\"\n[[fixtures]]\ncontent = \"x\"\n" + assertion, "fixture needs"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := testcase.Load("demo", writeCase(t, tc.content))

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestFindFiltersBySkillAndCase(t *testing.T) {
	root := t.TempDir()
	body := "prompt = \"p\"\n[[assertions]]\ntype = \"contains\"\nvalue = \"x\"\n"
	for _, path := range []string{"a/tests/cases/one.toml", "a/tests/cases/two.toml", "b/tests/cases/one.toml"} {
		full := filepath.Join(root, "skills", filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	names := func(skill, name string) string {
		t.Helper()
		cases, err := testcase.Find(root, skill, name)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, c := range cases {
			out = append(out, c.Skill+"/"+c.Name)
		}
		return strings.Join(out, " ")
	}

	if got := names("", ""); got != "a/one a/two b/one" {
		t.Fatalf("all = %q", got)
	}
	if got := names("a", ""); got != "a/one a/two" {
		t.Fatalf("skill a = %q", got)
	}
	if got := names("", "one"); got != "a/one b/one" {
		t.Fatalf("case one = %q", got)
	}
	if _, err := testcase.Find(root, "nope", ""); err == nil || !strings.Contains(err.Error(), "no skill named") {
		t.Fatalf("err = %v", err)
	}
}
