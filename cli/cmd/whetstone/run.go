package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
	"github.com/chetansinghsajwan/whetstone/cli/internal/push"
	"github.com/chetansinghsajwan/whetstone/cli/internal/rate"
	"github.com/chetansinghsajwan/whetstone/cli/internal/report"
	"github.com/chetansinghsajwan/whetstone/cli/internal/runner"
	"github.com/chetansinghsajwan/whetstone/cli/internal/testcase"
)

// defaultModel plays the agent, and grades the judge assertions unless --judge-model says otherwise.
const defaultModel = "claude-sonnet-5-5"

type runFlags struct {
	uploadFlags
	repo       string
	skill      string
	caseName   string
	model      string
	judgeModel string
	jobs       int
	list       bool
	dryRun     bool
	usdInr     float64
}

func newRunCmd() *cobra.Command {
	var flags runFlags
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the cases against a real agent, save the run, and upload it",
		Long: "Run the test cases of the skills in a repo against a real agent, check what it did, save the " +
			"run to the outbox, and upload it. A run costs tokens, so run the cases that cover your change.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runCases(cmd, flags) },
	}
	f := cmd.Flags()
	f.StringVar(&flags.repo, "repo", ".", "the repo that holds the skills/ folder")
	f.StringVar(&flags.skill, "skill", "", "run only the cases of this skill")
	f.StringVar(&flags.caseName, "case", "", "run only the cases with this name")
	f.StringVar(&flags.model, "model", defaultModel, "the model that plays the agent")
	f.StringVar(&flags.judgeModel, "judge-model", "", "the model that grades judge assertions (default: --model)")
	f.IntVar(&flags.jobs, "jobs", 1, "how many cases run at once")
	f.BoolVar(&flags.list, "list", false, "list the cases and exit")
	f.BoolVar(&flags.dryRun, "dry-run", false, "build the workspaces and validate the assertions without calling the agent, at no cost")
	f.Float64Var(&flags.usdInr, "usd-inr", 0, "rupees per US dollar, for the cost in INR (default: fetched when the run starts)")
	flags.add(cmd)
	return cmd
}

// runCases finds the cases, runs them, prints each result as it finishes, and saves and uploads the run.
func runCases(cmd *cobra.Command, flags runFlags) error {
	stdout, stderr := cmd.OutOrStdout(), cmd.ErrOrStderr()
	if flags.jobs < 1 {
		return usageError("--jobs must be at least 1")
	}
	root, err := filepath.Abs(flags.repo)
	if err != nil {
		return usageError("%v", err)
	}
	cases, err := testcase.Find(root, flags.skill, flags.caseName)
	if err != nil {
		return usageError("%v", err)
	}
	if len(cases) == 0 {
		return usageError("no cases found in %s", filepath.Join(root, "skills"))
	}
	if flags.list {
		for _, c := range cases {
			_, _ = fmt.Fprintf(stdout, "%s/%s\n", c.Skill, c.Name)
		}
		return nil
	}

	usdInr, err := exchangeRate(cmd, flags)
	if err != nil {
		return err
	}
	judgeModel := flags.judgeModel
	if judgeModel == "" {
		judgeModel = flags.model
	}
	var rupees *float64
	if usdInr != nil {
		rupees = &usdInr.USDINR
	}
	result, err := runner.Run(cmd.Context(), runner.Config{
		Root:       root,
		RunDir:     filepath.Join(root, ".tmp", "evals", time.Now().Format("20060102-150405")),
		Model:      flags.model,
		JudgeModel: judgeModel,
		Jobs:       flags.jobs,
		Agent:      agent.CLI{},
		DryRun:     flags.dryRun,
		Rate:       usdInr,
		OnDone: func(c api.CaseRun) {
			_, _ = fmt.Fprintln(stdout, report.CaseRun(c, rupees, flags.dryRun))
		},
	}, cases)
	if err != nil {
		return failure("%v", err)
	}
	_, _ = fmt.Fprintln(stdout, report.Summary(result, flags.dryRun, usdInr))

	allPassed := true
	for _, c := range result.CaseRuns {
		allPassed = allPassed && c.Passed
	}
	if flags.dryRun {
		return passOrFail(allPassed)
	}

	box, err := openOutbox(flags.outbox)
	if err != nil {
		return usageError("%v", err)
	}
	path, err := box.Save(result)
	if err != nil {
		return failure("%v", err)
	}
	_, _ = fmt.Fprintln(stdout, "saved", path)
	// A server that is down is not a failure: the run is safe in the outbox for `whetstone push`.
	pushed, err := push.Run(cmd.Context(), box, flags.server, os.Getenv("WHETSTONE_TOKEN"))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "whetstone: not uploaded, run `whetstone push` later: %v\n", err)
	} else {
		_, _ = fmt.Fprintf(stdout, "uploaded %d, already stored %d\n", pushed.Uploaded, pushed.Known)
	}
	return passOrFail(allPassed)
}

// exchangeRate returns the rate for the rupee costs: the one given by --usd-inr, else the one
// fetched now. A dry run costs nothing, so it needs none.
func exchangeRate(cmd *cobra.Command, flags runFlags) (*rate.Rate, error) {
	switch {
	case flags.dryRun:
		return nil, nil
	case flags.usdInr < 0:
		return nil, usageError("--usd-inr must be positive")
	case flags.usdInr > 0:
		return &rate.Rate{USDINR: flags.usdInr, Source: "--usd-inr"}, nil
	}
	fetched, err := rate.Fetch(cmd.Context(), rate.URL)
	if err != nil {
		return nil, usageError("%v; pass --usd-inr to give the rate", err)
	}
	return &fetched, nil
}

func passOrFail(passed bool) error {
	if passed {
		return nil
	}
	return exitError{code: 1, err: fmt.Errorf("some cases failed")}
}
