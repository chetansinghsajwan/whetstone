package report_test

import (
	"strings"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
	"github.com/chetansinghsajwan/whetstone/cli/internal/rate"
	"github.com/chetansinghsajwan/whetstone/cli/internal/report"
)

func TestCostSeparatesNewTokensFromCacheReads(t *testing.T) {
	c := api.CaseRun{InputTokens: 8, CacheWriteTokens: 23100, OutputTokens: 1278, CacheReadTokens: 49221, CostUsd: 0.092}
	rupees := 95.0

	got := report.Cost(c, &rupees)

	want := "24,386 new tokens (8 in, 23,100 cache write, 1,278 out), 49,221 cache read, $0.092, ₹8.74"
	if got != want {
		t.Fatalf("Cost = %q, want %q", got, want)
	}
	if strings.Contains(report.Cost(c, nil), "₹") {
		t.Error("with no rate the rupees must be left out")
	}
}

func TestCaseRunShowsWhyItFailed(t *testing.T) {
	detail, failure := "answer lacks 'hi'", "boom"
	c := api.CaseRun{
		Skill: "demo", CaseName: "greet", Error: &failure,
		Assertions: &[]api.AssertionResult{{Kind: "contains", Detail: &detail}, {Kind: "matches", Passed: true}},
	}

	got := report.CaseRun(c, nil, false)

	for _, want := range []string{"FAIL  demo/greet", "agent: boom", "contains: answer lacks 'hi'"} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q: %s", want, got)
		}
	}
}

func TestSummaryCountsThePassedCasesAndNamesTheRate(t *testing.T) {
	run := api.Run{CaseRuns: []api.CaseRun{{Passed: true, CostUsd: 0.1}, {CostUsd: 0.2}}}

	got := report.Summary(run, false, &rate.Rate{USDINR: 90, AsOf: "2026-12-21", Source: "frankfurter.dev"})

	for _, want := range []string{"1/2 cases passed", "$0.300", "1 USD = 90.00 INR (frankfurter.dev, 2026-12-21)"} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q: %s", want, got)
		}
	}
}
