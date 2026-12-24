// Package check runs a case's assertions against the agent's answer and the files it left behind.
package check

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
	"github.com/chetansinghsajwan/whetstone/cli/internal/judge"
	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
)

const commandTimeout = 60 * time.Second

// Judge grades an answer against a rubric. It is a function so tests need no model.
type Judge func(rubric string) (judge.Verdict, error)

// Outcome is the result of one assertion.
type Outcome struct {
	Assertion testcase.Assertion
	Passed    bool
	// Detail is why it failed, or what the judge said. Empty for a plain pass.
	Detail string
	// CostUSD and Usage are what the check cost, which is only more than zero for a judge.
	CostUSD float64
	Usage   agent.Usage
}

// Check runs one assertion against what the agent produced and the workspace it worked in.
func Check(a testcase.Assertion, run agent.Result, workspace string, grade Judge) Outcome {
	switch a.Kind {
	case testcase.Contains:
		return result(a, strings.Contains(run.Output, a.Value), "answer lacks %q", a.Value)
	case testcase.NotContains:
		return result(a, !strings.Contains(run.Output, a.Value), "answer holds %q", a.Value)
	case testcase.Matches:
		re, err := regexp.Compile("(?m)" + a.Value)
		if err != nil {
			return Outcome{Assertion: a, Detail: fmt.Sprintf("invalid regex: %v", err)}
		}
		return result(a, re.MatchString(run.Output), "answer does not match /%s/", a.Value)
	case testcase.FileExists:
		return result(a, isFile(filepath.Join(workspace, a.Path)), "no file %s", a.Path)
	case testcase.FileContains:
		data, err := os.ReadFile(filepath.Join(workspace, a.Path))
		if err != nil {
			return Outcome{Assertion: a, Detail: "no file " + a.Path}
		}
		return result(a, strings.Contains(string(data), a.Value), "%s lacks %q", a.Path, a.Value)
	case testcase.Command:
		return runCommand(a, workspace)
	case testcase.SkillLoaded:
		return result(a, wasLoaded(a.Value, run.SkillsLoaded), "skill %q was not loaded, loaded: %v", a.Value, run.SkillsLoaded)
	case testcase.SkillNotLoaded:
		return result(a, !wasLoaded(a.Value, run.SkillsLoaded), "skill %q was loaded", a.Value)
	case testcase.ToolUsed:
		return result(a, slices.Contains(run.ToolsUsed, a.Value), "tool %q was not used, used: %v", a.Value, run.ToolsUsed)
	case testcase.ToolOrder:
		return result(a, inOrder(splitNames(a.Value), run.ToolsUsed),
			"tools %q were not used in that order, used: %v", a.Value, run.ToolsUsed)
	case testcase.Judge:
		verdict, err := grade(a.Value)
		if err != nil {
			return Outcome{Assertion: a, Detail: fmt.Sprintf("judge failed: %v", err)}
		}
		return Outcome{Assertion: a, Passed: verdict.Passed, Detail: verdict.Reason, CostUSD: verdict.CostUSD, Usage: verdict.Usage}
	}
	return Outcome{Assertion: a, Detail: fmt.Sprintf("unknown assertion kind %q", a.Kind)}
}

// Dry validates an assertion without an answer to check it against, for a dry run. It fails only
// when a `matches` pattern is not a valid regex.
func Dry(a testcase.Assertion) Outcome {
	if a.Kind == testcase.Matches {
		if _, err := regexp.Compile("(?m)" + a.Value); err != nil {
			return Outcome{Assertion: a, Detail: fmt.Sprintf("invalid regex: %v", err)}
		}
	}
	return Outcome{Assertion: a, Passed: true}
}

// result builds an outcome that carries its failure detail only when it failed.
func result(a testcase.Assertion, passed bool, detail string, args ...any) Outcome {
	if passed {
		return Outcome{Assertion: a, Passed: true}
	}
	return Outcome{Assertion: a, Detail: fmt.Sprintf(detail, args...)}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// wasLoaded says whether a skill was loaded. A plugin skill is listed as `plugin:name`, so the
// part after the colon counts.
func wasLoaded(name string, loaded []string) bool {
	return slices.ContainsFunc(loaded, func(item string) bool {
		return item == name || strings.HasSuffix(item, ":"+name)
	})
}

func splitNames(value string) []string {
	names := strings.Split(value, ",")
	for i, name := range names {
		names[i] = strings.TrimSpace(name)
	}
	return names
}

// inOrder says whether the names appear in the calls in that order, with other calls allowed
// between them.
func inOrder(names, calls []string) bool {
	next := 0
	for _, call := range calls {
		if next < len(names) && call == names[next] {
			next++
		}
	}
	return next == len(names)
}

// runCommand runs a shell command in the workspace and passes when it exits 0.
func runCommand(a testcase.Assertion, workspace string) Outcome {
	// The command comes from a case file the user wrote, never from the agent, so a shell is the
	// point: a case writes a pipeline.
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", a.Value) // #nosec G204 -- see above
	cmd.Dir = workspace
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return Outcome{Assertion: a, Detail: fmt.Sprintf("command ran over %s", commandTimeout)}
	}
	if err == nil {
		return Outcome{Assertion: a, Passed: true}
	}
	tail := strings.TrimSpace(string(out))
	if len(tail) > 200 {
		tail = tail[len(tail)-200:]
	}
	return Outcome{Assertion: a, Detail: fmt.Sprintf("%v: %s", err, tail)}
}
