// Package judge asks a model whether the agent's answer meets a rubric, for what a regex cannot check.
package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
)

const prompt = `You grade the work of an AI agent against a rubric.

Task given to the agent:
<task>
%s
</task>

The agent's final answer:
<answer>
%s
</answer>

Rubric:
<rubric>
%s
</rubric>

Judge only against the rubric. Reply with one JSON object and nothing else:
{"pass": true or false, "reason": "one sentence"}`

const timeout = 120 * time.Second

// Verdict is the judge's decision.
type Verdict struct {
	Passed bool
	// Reason is the judge's one-sentence reason.
	Reason  string
	CostUSD float64
	Usage   agent.Usage
}

var jsonObject = regexp.MustCompile(`(?s)\{.*\}`)

// ParseVerdict reads the pass flag and the reason out of the judge's reply, which may wrap the
// JSON in prose or a code fence.
func ParseVerdict(text string) (passed bool, reason string, err error) {
	found := jsonObject.FindString(text)
	if found == "" {
		return false, "", fmt.Errorf("the judge did not reply with JSON: %q", clip(text, 200))
	}
	var reply struct {
		Pass   *bool  `json:"pass"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(found), &reply); err != nil {
		return false, "", fmt.Errorf("the judge's JSON is invalid: %q", clip(text, 200))
	}
	if reply.Pass == nil {
		return false, "", fmt.Errorf("the judge's JSON has no boolean `pass`: %q", clip(text, 200))
	}
	return *reply.Pass, reply.Reason, nil
}

// Grade asks model, with no tools, to grade an answer against a rubric. A reply that is not valid
// JSON counts as a fail with the problem as the reason. It returns an error only when the judge
// run itself fails.
func Grade(ctx context.Context, runner agent.Agent, model, rubric, task, answer string) (Verdict, error) {
	slog.Info("judge started", "model", model, "rubric_chars", len(rubric))
	scratch, err := os.MkdirTemp("", "whetstone-judge-")
	if err != nil {
		return Verdict{}, fmt.Errorf("make the judge folder: %w", err)
	}
	defer func() { _ = os.RemoveAll(scratch) }()

	run, err := runner.Run(ctx, agent.Options{
		Prompt:  fmt.Sprintf(prompt, task, answer, rubric),
		Dir:     scratch,
		Model:   model,
		Timeout: timeout,
	})
	if err != nil {
		return Verdict{}, err
	}
	passed, reason, err := ParseVerdict(run.Output)
	if err != nil {
		return Verdict{Reason: err.Error(), CostUSD: run.CostUSD, Usage: run.Usage}, nil
	}
	return Verdict{Passed: passed, Reason: reason, CostUSD: run.CostUSD, Usage: run.Usage}, nil
}

func clip(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return text[:n]
}
