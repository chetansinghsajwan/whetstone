package check_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
	"github.com/chetansinghsajwan/whetstone/cli/internal/check"
	"github.com/chetansinghsajwan/whetstone/cli/internal/judge"
	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
)

func noJudge(string) (judge.Verdict, error) { panic("the judge must not run") }

func run(kind testcase.Kind, value string, result agent.Result, workspace string) check.Outcome {
	return check.Check(testcase.Assertion{Kind: kind, Value: value}, result, workspace, noJudge)
}

func TestTextAssertions(t *testing.T) {
	tests := []struct {
		kind   testcase.Kind
		output string
		value  string
		passed bool
	}{
		{testcase.Contains, "a cat", "cat", true},
		{testcase.Contains, "a dog", "cat", false},
		{testcase.NotContains, "a dog", "cat", true},
		{testcase.NotContains, "a cat", "cat", false},
		{testcase.Matches, "fix: a\nfeat: b", "^feat: ", true},
		{testcase.Matches, "my feat: b", "^feat: ", false},
	}
	for _, tc := range tests {
		got := run(tc.kind, tc.value, agent.Result{Output: tc.output}, t.TempDir())

		if got.Passed != tc.passed || (tc.passed && got.Detail != "") || (!tc.passed && got.Detail == "") {
			t.Errorf("%s %q in %q: outcome = %+v, want passed = %v", tc.kind, tc.value, tc.output, got, tc.passed)
		}
	}
}

func TestAnInvalidRegexFails(t *testing.T) {
	got := run(testcase.Matches, "(", agent.Result{}, t.TempDir())

	if got.Passed || !strings.Contains(got.Detail, "invalid regex") {
		t.Fatalf("outcome = %+v", got)
	}
}

func TestFileAssertions(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "out.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := func(kind testcase.Kind, path, value string) check.Outcome {
		return check.Check(testcase.Assertion{Kind: kind, Path: path, Value: value}, agent.Result{}, dir, noJudge)
	}

	if !file(testcase.FileExists, "out.txt", "").Passed || file(testcase.FileExists, "nope.txt", "").Passed {
		t.Error("file_exists is wrong")
	}
	if !file(testcase.FileContains, "out.txt", "ell").Passed || file(testcase.FileContains, "out.txt", "xyz").Passed {
		t.Error("file_contains is wrong")
	}
	if got := file(testcase.FileContains, "nope.txt", "x"); got.Passed || !strings.Contains(got.Detail, "no file") {
		t.Errorf("a missing file: %+v", got)
	}
}

func TestCommandAssertion(t *testing.T) {
	if !run(testcase.Command, "true", agent.Result{}, t.TempDir()).Passed {
		t.Error("`true` must pass")
	}

	failed := run(testcase.Command, "echo boom >&2; exit 3", agent.Result{}, t.TempDir())

	if failed.Passed || !strings.Contains(failed.Detail, "exit status 3") || !strings.Contains(failed.Detail, "boom") {
		t.Fatalf("outcome = %+v", failed)
	}
}

func TestJudgeAssertionUsesTheVerdict(t *testing.T) {
	grade := func(rubric string) (judge.Verdict, error) {
		return judge.Verdict{Passed: false, Reason: "too long: " + rubric, CostUSD: 0.5}, nil
	}

	got := check.Check(testcase.Assertion{Kind: testcase.Judge, Value: "be short"}, agent.Result{}, t.TempDir(), grade)

	if got.Passed || got.Detail != "too long: be short" || got.CostUSD != 0.5 {
		t.Fatalf("outcome = %+v", got)
	}
}

func TestAJudgeThatFailsFailsTheAssertion(t *testing.T) {
	grade := func(string) (judge.Verdict, error) { return judge.Verdict{}, errors.New("boom") }

	got := check.Check(testcase.Assertion{Kind: testcase.Judge, Value: "r"}, agent.Result{}, t.TempDir(), grade)

	if got.Passed || !strings.Contains(got.Detail, "judge failed: boom") {
		t.Fatalf("outcome = %+v", got)
	}
}

func TestSkillAssertions(t *testing.T) {
	tests := []struct {
		kind   testcase.Kind
		skills []string
		passed bool
	}{
		{testcase.SkillLoaded, []string{"demo"}, true},
		{testcase.SkillLoaded, []string{"plugin:demo"}, true},
		{testcase.SkillLoaded, []string{"other"}, false},
		{testcase.SkillLoaded, nil, false},
		{testcase.SkillNotLoaded, nil, true},
		{testcase.SkillNotLoaded, []string{"demo"}, false},
	}
	for _, tc := range tests {
		if got := run(tc.kind, "demo", agent.Result{SkillsLoaded: tc.skills}, t.TempDir()); got.Passed != tc.passed {
			t.Errorf("%s with %v: passed = %v, want %v", tc.kind, tc.skills, got.Passed, tc.passed)
		}
	}
}

func TestToolAssertions(t *testing.T) {
	tests := []struct {
		kind   testcase.Kind
		value  string
		tools  []string
		passed bool
	}{
		{testcase.ToolUsed, "Write", []string{"Read", "Write"}, true},
		{testcase.ToolUsed, "Edit", []string{"Read", "Write"}, false},
		{testcase.ToolOrder, "Read,Write", []string{"Read", "Grep", "Write"}, true},
		{testcase.ToolOrder, "Read, Write", []string{"Read", "Write"}, true},
		{testcase.ToolOrder, "Write,Read", []string{"Read", "Write"}, false},
		{testcase.ToolOrder, "Read,Read", []string{"Read"}, false},
	}
	for _, tc := range tests {
		if got := run(tc.kind, tc.value, agent.Result{ToolsUsed: tc.tools}, t.TempDir()); got.Passed != tc.passed {
			t.Errorf("%s %q with %v: passed = %v, want %v", tc.kind, tc.value, tc.tools, got.Passed, tc.passed)
		}
	}
}

func TestDryOnlyChecksTheRegex(t *testing.T) {
	if check.Dry(testcase.Assertion{Kind: testcase.Matches, Value: "("}).Passed {
		t.Error("an invalid regex must fail")
	}
	if !check.Dry(testcase.Assertion{Kind: testcase.Contains, Value: "x"}).Passed {
		t.Error("a contains assertion must pass")
	}
}
