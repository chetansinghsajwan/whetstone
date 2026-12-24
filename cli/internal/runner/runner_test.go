package runner_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
	"github.com/chetansinghsajwan/whetstone/cli/internal/rate"
	"github.com/chetansinghsajwan/whetstone/cli/internal/runner"
	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
)

// fakeAgent answers every prompt the same way, and fails when err is set.
type fakeAgent struct {
	result agent.Result
	err    error
}

func (f fakeAgent) Run(context.Context, agent.Options) (agent.Result, error) { return f.result, f.err }

func repoWithCase(t *testing.T) (string, []testcase.Case) {
	t.Helper()
	root := t.TempDir()
	cases := filepath.Join(root, "skills", "demo", "tests", "cases")
	if err := os.MkdirAll(cases, 0o750); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(root, "skills", "demo", "SKILL.md"): "x",
		filepath.Join(cases, "greet.toml"):                "prompt = \"Say hi\"\n[[assertions]]\ntype = \"contains\"\nvalue = \"hi\"\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	found, err := testcase.Find(root, "", "")
	if err != nil {
		t.Fatal(err)
	}
	return root, found
}

func config(root string, fake agent.Agent) runner.Config {
	return runner.Config{Root: root, RunDir: filepath.Join(root, "run"), Model: "m", JudgeModel: "j", Jobs: 2, Agent: fake}
}

func TestAPassingCaseRecordsTheTokensToolsAndSkills(t *testing.T) {
	root, cases := repoWithCase(t)
	cfg := config(root, fakeAgent{result: agent.Result{
		Output: "hi there", CostUSD: 0.1, Usage: agent.Usage{Input: 1, CacheWrite: 2, CacheRead: 3, Output: 4},
		ToolsUsed: []string{"Skill"}, SkillsLoaded: []string{"demo"},
	}})
	cfg.Rate = &rate.Rate{USDINR: 90, AsOf: "2026-12-21", Source: "frankfurter.dev"}

	run, err := runner.Run(context.Background(), cfg, cases)
	if err != nil {
		t.Fatal(err)
	}

	c := run.CaseRuns[0]
	if !c.Passed || c.CostUsd != 0.1 || c.CacheReadTokens != 3 || c.Skill != "demo" || c.CaseName != "greet" {
		t.Fatalf("case run = %+v", c)
	}
	if c.CostInr == nil || *c.CostInr != 9 || run.UsdInr == nil || run.RateDate == nil {
		t.Fatalf("rupees = %v, run = %+v", c.CostInr, run)
	}
	if c.SkillHash == "" || c.CaseHash == "" || c.Answer != nil || c.ToolsUsed == nil || len(*c.SkillsLoaded) != 1 {
		t.Fatalf("case run = %+v", c)
	}
	if run.Model != "m" || run.JudgeModel != "j" || run.Repeats != 1 {
		t.Fatalf("run = %+v", run)
	}
	if _, err := os.Stat(filepath.Join(root, "run", "demo", "greet", "run-1", ".claude", "skills", "demo", "SKILL.md")); err != nil {
		t.Errorf("the workspace was not kept: %v", err)
	}
}

func TestAFailedAssertionKeepsTheAnswer(t *testing.T) {
	root, cases := repoWithCase(t)

	run, err := runner.Run(context.Background(), config(root, fakeAgent{result: agent.Result{Output: "bye"}}), cases)
	if err != nil {
		t.Fatal(err)
	}

	c := run.CaseRuns[0]
	if c.Passed || c.Answer == nil || *c.Answer != "bye" || c.Assertions == nil || (*c.Assertions)[0].Passed {
		t.Fatalf("case run = %+v", c)
	}
}

func TestAnAgentFailureIsRecordedNotReturned(t *testing.T) {
	root, cases := repoWithCase(t)

	run, err := runner.Run(context.Background(), config(root, fakeAgent{err: errors.New("boom")}), cases)
	if err != nil {
		t.Fatal(err)
	}

	if c := run.CaseRuns[0]; c.Passed || c.Error == nil || *c.Error != "boom" {
		t.Fatalf("case run = %+v", c)
	}
}

func TestADryRunNeverCallsTheAgent(t *testing.T) {
	root, cases := repoWithCase(t)
	cfg := config(root, nil)
	cfg.DryRun = true
	var done []api.CaseRun
	cfg.OnDone = func(c api.CaseRun) { done = append(done, c) }

	run, err := runner.Run(context.Background(), cfg, cases)
	if err != nil {
		t.Fatal(err)
	}

	if c := run.CaseRuns[0]; !c.Passed || c.CostUsd != 0 || len(done) != 1 {
		t.Fatalf("case run = %+v, done = %d", c, len(done))
	}
}
