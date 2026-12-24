// Package agent runs the Claude Code CLI headless, as the agent under test.
package agent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

// isolationArgs load only the project's settings, which keeps the user's own skills, plugins and
// hooks out of the run, so the skill under test is the only custom skill the agent sees.
var isolationArgs = []string{
	"--setting-sources", "project",
	"--no-session-persistence",
	"--permission-mode", "dontAsk",
}

// killDelay is how long a timed-out CLI gets to let go of its output pipes after it is killed.
const killDelay = 2 * time.Second

// ErrFailed means the agent run failed: the CLI crashed, timed out or answered something unreadable.
var ErrFailed = errors.New("agent run failed")

// Options is one question for the agent.
type Options struct {
	// Prompt goes in through stdin.
	Prompt string
	// Dir is the folder the agent works in, which holds the skill under test.
	Dir   string
	Model string
	// Tools are the only tools the agent may use, and all of them run without asking.
	Tools   []string
	Timeout time.Duration
}

// Result is what one agent run produced.
type Result struct {
	// Output is the agent's final answer.
	Output string
	// CostUSD is what the run cost, as the CLI reports it.
	CostUSD float64
	Usage   Usage
	// ToolsUsed are the names of the tools the agent called, in order.
	ToolsUsed []string
	// SkillsLoaded are the skills the agent loaded, in order.
	SkillsLoaded []string
}

// Agent answers one question. It is an interface so tests need no model.
type Agent interface {
	Run(ctx context.Context, options Options) (Result, error)
}

// CLI is the Claude Code CLI.
type CLI struct {
	// Executable is the program to run, "claude" when empty.
	Executable string
}

// Run asks the agent one question in a folder and waits for its final answer. It returns an error
// that wraps ErrFailed when the CLI fails, times out or ends without a result event.
func (c CLI) Run(ctx context.Context, options Options) (Result, error) {
	executable := c.Executable
	if executable == "" {
		executable = "claude"
	}
	args := []string{"--print", "--output-format", "stream-json", "--verbose", "--model", options.Model}
	args = append(args, isolationArgs...)
	args = append(args, "--tools", strings.Join(options.Tools, ","))
	if len(options.Tools) > 0 {
		args = append(args, "--allowedTools", strings.Join(options.Tools, ","))
	}

	ctx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = options.Dir
	cmd.Stdin = strings.NewReader(options.Prompt)
	cmd.WaitDelay = killDelay
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	slog.Debug("claude started", "model", options.Model, "dir", options.Dir, "tools", options.Tools,
		"timeout", options.Timeout, "prompt_chars", len(options.Prompt))
	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Result{}, fmt.Errorf("%w: the agent did not finish in %s", ErrFailed, options.Timeout)
	}
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return Result{}, fmt.Errorf("%w: cannot run %q: is Claude Code installed?", ErrFailed, executable)
	}

	if cmd.ProcessState == nil {
		return Result{}, fmt.Errorf("%w: cannot run %q: %w", ErrFailed, executable, err)
	}
	s := readStream(stdout.Bytes())
	exit := cmd.ProcessState.ExitCode()
	if s.reply == nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		return Result{}, fmt.Errorf("%w: exit %d, unreadable output: %s", ErrFailed, exit, clip(detail, 300))
	}
	if exit != 0 || s.reply.IsError {
		return Result{}, fmt.Errorf("%w: exit %d: %s", ErrFailed, exit, clip(s.reply.Result, 300))
	}
	return Result{
		Output:  s.reply.Result,
		CostUSD: s.reply.TotalCostUSD,
		Usage: Usage{
			Input:      s.reply.Usage.InputTokens,
			CacheWrite: s.reply.Usage.CacheCreationInputTokens,
			CacheRead:  s.reply.Usage.CacheReadInputTokens,
			Output:     s.reply.Usage.OutputTokens,
		},
		ToolsUsed:    s.toolsUsed,
		SkillsLoaded: s.skillsLoaded,
	}, nil
}

// clip returns the first n bytes of text.
func clip(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return text[:n]
}
