package agent_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
)

// fakeCLI writes an executable shell script that stands in for `claude`, and returns its path.
func fakeCLI(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil { // #nosec G306 -- a test script
		t.Fatal(err)
	}
	return path
}

func ask(t *testing.T, executable string, timeout time.Duration) (agent.Result, error) {
	t.Helper()
	return agent.CLI{Executable: executable}.Run(context.Background(), agent.Options{
		Prompt: "hi", Dir: t.TempDir(), Model: "m", Tools: []string{"Read"}, Timeout: timeout,
	})
}

func TestReturnsTheAnswerTheCostAndTheTokens(t *testing.T) {
	cli := fakeCLI(t, `echo '{"type": "result", "result": "hello", "total_cost_usd": 0.25, "usage": {"input_tokens": 1, "cache_creation_input_tokens": 2, "cache_read_input_tokens": 3, "output_tokens": 4}}'`)

	run, err := ask(t, cli, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}

	if run.Output != "hello" || run.CostUSD != 0.25 {
		t.Fatalf("run = %+v", run)
	}
	if want := (agent.Usage{Input: 1, CacheWrite: 2, CacheRead: 3, Output: 4}); run.Usage != want {
		t.Fatalf("usage = %+v, want %+v", run.Usage, want)
	}
	if run.Usage.New() != 7 {
		t.Fatalf("new tokens = %d, want 7: cache reads are left out", run.Usage.New())
	}
}

func TestSendsThePromptOnStdinAndIsolatesTheRun(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	cli := fakeCLI(t, `echo "$@" > `+log+`; cat >> `+log+`; echo '{"type": "result", "result": "x"}'`)

	if _, err := ask(t, cli, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	logged := string(data)
	for _, want := range []string{"--setting-sources project", "--tools Read", "--allowedTools Read"} {
		if !strings.Contains(logged, want) {
			t.Errorf("arguments lack %q: %s", want, logged)
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(logged), "hi") {
		t.Errorf("the prompt did not arrive on stdin: %s", logged)
	}
}

func TestReadsTheToolsAndSkillsTheAgentCalled(t *testing.T) {
	call := `{"type": "assistant", "message": {"content": [{"type": "tool_use", "name": "%s", "input": %s}]}}`
	subagent := strings.Replace(call, `"type": "assistant"`, `"type": "assistant", "parent_tool_use_id": "t1"`, 1)
	lines := []string{
		strings.Replace(strings.Replace(call, "%s", "Skill", 1), "%s", `{"skill": "demo"}`, 1),
		strings.Replace(strings.Replace(call, "%s", "Read", 1), "%s", `{"file_path": "a"}`, 1),
		strings.Replace(strings.Replace(subagent, "%s", "Bash", 1), "%s", "{}", 1),
		"not json",
		`{"type": "result", "result": "ok"}`,
	}
	var script strings.Builder
	for _, line := range lines {
		script.WriteString("echo '" + line + "'\n")
	}

	run, err := ask(t, fakeCLI(t, script.String()), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Join(run.ToolsUsed, ",") != "Skill,Read" || strings.Join(run.SkillsLoaded, ",") != "demo" {
		t.Fatalf("tools = %v, skills = %v", run.ToolsUsed, run.SkillsLoaded)
	}
}

func TestReportsAFailedRun(t *testing.T) {
	tests := map[string]struct{ script, want string }{
		"unreadable": {"echo nope; exit 1", "unreadable output"},
		"is_error":   {`echo '{"type": "result", "result": "bad", "is_error": true}'`, "bad"},
		"timeout":    {"sleep 5", "did not finish"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ask(t, fakeCLI(t, tc.script), time.Second)

			if !errors.Is(err, agent.ErrFailed) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want ErrFailed containing %q", err, tc.want)
			}
		})
	}
}

func TestReportsAMissingCLI(t *testing.T) {
	_, err := ask(t, filepath.Join(t.TempDir(), "missing"), time.Second)

	if !errors.Is(err, agent.ErrFailed) || !strings.Contains(err.Error(), "is Claude Code installed") {
		t.Fatalf("err = %v", err)
	}
}
