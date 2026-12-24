// Package runner runs test cases against a real agent and produces the runs the server stores.
package runner

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
	"github.com/chetansinghsajwan/whetstone/cli/internal/check"
	"github.com/chetansinghsajwan/whetstone/cli/internal/git"
	"github.com/chetansinghsajwan/whetstone/cli/internal/judge"
	"github.com/chetansinghsajwan/whetstone/cli/internal/rate"
	"github.com/chetansinghsajwan/whetstone/cli/internal/skill"
	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
	"github.com/chetansinghsajwan/whetstone/cli/internal/workspace"
)

// Config says how to run the cases.
type Config struct {
	// Root is the repo root, which holds the skills/ folder.
	Root string
	// RunDir is the folder of this run. Each case works in a subfolder of it.
	RunDir string
	// Model plays the agent, JudgeModel grades the judge assertions.
	Model      string
	JudgeModel string
	// Jobs is how many cases run at the same time, at least 1.
	Jobs  int
	Agent agent.Agent
	// DryRun builds the workspaces and validates the assertions without calling the agent or the
	// judge, at no cost.
	DryRun bool
	// Rate turns dollars into rupees, nil when no rate is known.
	Rate *rate.Rate
	// OnDone is called the moment a case run finishes, for live progress. It may be nil.
	OnDone func(api.CaseRun)
}

// Run runs every case once and returns the run, with its case runs in the order of cases. A case
// that cannot run is recorded as a failed case run, not returned as an error, so the other cases
// still run. The error is only for what stops the whole run.
func Run(ctx context.Context, cfg Config, cases []testcase.Case) (api.Run, error) {
	hashes := map[string]string{}
	for _, c := range cases {
		if _, done := hashes[c.Skill]; done {
			continue
		}
		hash, err := skill.Hash(filepath.Join(cfg.Root, "skills", c.Skill))
		if err != nil {
			return api.Run{}, err
		}
		hashes[c.Skill] = hash
	}

	commit, dirty := git.State(cfg.Root)
	run := api.Run{
		Id:         uuid.New(),
		StartedAt:  time.Now().UTC(),
		GitCommit:  commit,
		GitDirty:   dirty,
		Model:      cfg.Model,
		JudgeModel: cfg.JudgeModel,
		Repeats:    1,
		CaseRuns:   make([]api.CaseRun, len(cases)),
	}
	if cfg.Rate != nil {
		usdInr := cfg.Rate.USDINR
		run.UsdInr = &usdInr
		if date, err := time.Parse(time.DateOnly, cfg.Rate.AsOf); err == nil {
			run.RateDate = &openapi_types.Date{Time: date}
		}
	}

	var wg sync.WaitGroup
	slots := make(chan struct{}, max(cfg.Jobs, 1))
	var mu sync.Mutex
	started := 0
	for i, c := range cases {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			// Numbers the cases in the order they actually start, which is not the list order when
			// Jobs > 1.
			mu.Lock()
			started++
			position := started
			mu.Unlock()
			caseRun := runCase(ctx, cfg, c, hashes[c.Skill], fmt.Sprintf("[%d/%d]", position, len(cases)))
			run.CaseRuns[i] = caseRun
			if cfg.OnDone != nil {
				mu.Lock()
				cfg.OnDone(caseRun)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return run, nil
}

// runCase runs one case in a fresh workspace. Each step is logged before it runs.
func runCase(ctx context.Context, cfg Config, c testcase.Case, skillHash, progress string) api.CaseRun {
	begin := time.Now()
	log := slog.With("case", c.Skill+"/"+c.Name)
	caseRun := api.CaseRun{
		Id:        uuid.New(),
		Skill:     c.Skill,
		SkillHash: skillHash,
		CaseName:  c.Name,
		CaseHash:  c.Hash,
		Repeat:    1,
	}
	fail := func(message string) api.CaseRun {
		caseRun.Error = &message
		caseRun.DurationSeconds = time.Since(begin).Seconds()
		return caseRun
	}

	log.Info(progress+" case started", "tools", c.Tools, "timeout", c.Timeout, "assertion_count", len(c.Assertions))
	dir := filepath.Join(cfg.RunDir, c.Skill, c.Name, "run-1")
	if err := workspace.Build(cfg.Root, c, dir); err != nil {
		log.Error("workspace failed", "error", err)
		return fail(err.Error())
	}
	log.Debug("workspace built", "workspace", dir, "fixture_count", len(c.Fixtures))

	var run agent.Result
	if cfg.DryRun {
		log.Info("agent skipped", "reason", "dry run")
	} else {
		log.Info("agent started", "model", cfg.Model)
		var err error
		run, err = cfg.Agent.Run(ctx, agent.Options{
			Prompt: c.Prompt, Dir: dir, Model: cfg.Model, Tools: c.Tools, Timeout: c.Timeout,
		})
		if err != nil {
			log.Error("agent failed", "error", err)
			return fail(err.Error())
		}
	}

	grade := func(rubric string) (judge.Verdict, error) {
		return judge.Grade(ctx, cfg.Agent, cfg.JudgeModel, rubric, c.Prompt, run.Output)
	}
	usage, costUSD := run.Usage, run.CostUSD
	passed := true
	results := make([]api.AssertionResult, 0, len(c.Assertions))
	for i, a := range c.Assertions {
		log.Debug("assertion started", "index", i+1, "assertion_count", len(c.Assertions), "kind", a.Kind)
		var outcome check.Outcome
		if cfg.DryRun {
			outcome = check.Dry(a)
		} else {
			outcome = check.Check(a, run, dir, grade)
		}
		usage = usage.Add(outcome.Usage)
		costUSD += outcome.CostUSD
		passed = passed && outcome.Passed
		results = append(results, assertionResult(outcome))
	}

	caseRun.Passed = passed
	caseRun.Assertions = &results
	caseRun.InputTokens = usage.Input
	caseRun.CacheWriteTokens = usage.CacheWrite
	caseRun.CacheReadTokens = usage.CacheRead
	caseRun.OutputTokens = usage.Output
	caseRun.CostUsd = costUSD
	if cfg.Rate != nil {
		inr := costUSD * cfg.Rate.USDINR
		caseRun.CostInr = &inr
	}
	if !passed && run.Output != "" {
		caseRun.Answer = &run.Output
	}
	if len(run.ToolsUsed) > 0 {
		caseRun.ToolsUsed = &run.ToolsUsed
	}
	if len(run.SkillsLoaded) > 0 {
		caseRun.SkillsLoaded = &run.SkillsLoaded
	}
	caseRun.DurationSeconds = time.Since(begin).Seconds()
	return caseRun
}

func assertionResult(o check.Outcome) api.AssertionResult {
	return api.AssertionResult{
		Kind:   string(o.Assertion.Kind),
		Value:  optional(o.Assertion.Value),
		Path:   optional(o.Assertion.Path),
		Passed: o.Passed,
		Detail: optional(o.Detail),
	}
}

// optional returns a pointer to text, or nil when it is empty, so an empty field is left out.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
