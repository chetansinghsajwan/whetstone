// Package report writes a run for the terminal.
package report

import (
	"fmt"
	"strings"

	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
	"github.com/chetansinghsajwan/whetstone/cli/internal/rate"
)

// CaseRun writes one case run: a PASS or FAIL line with its cost, then why it failed. A dry run
// case run is marked DRY, since nothing ran.
func CaseRun(c api.CaseRun, usdInr *float64, dry bool) string {
	status := "FAIL"
	switch {
	case dry && c.Passed:
		status = "DRY "
	case c.Passed:
		status = "PASS"
	}
	line := fmt.Sprintf("%s  %s/%s", status, c.Skill, c.CaseName)
	if !dry {
		line += fmt.Sprintf("  %.1fs  %s", c.DurationSeconds, Cost(c, usdInr))
	}
	var reasons []string
	if c.Error != nil && *c.Error != "" {
		reasons = append(reasons, "agent: "+*c.Error)
	}
	if c.Assertions != nil {
		for _, a := range *c.Assertions {
			if !a.Passed && a.Detail != nil {
				reasons = append(reasons, a.Kind+": "+*a.Detail)
			}
		}
	}
	for _, reason := range reasons {
		line += "\n      " + reason
	}
	return line
}

// Summary writes how many cases passed and what the run cost, then the exchange rate used.
func Summary(run api.Run, dry bool, r *rate.Rate) string {
	passed, total := 0, len(run.CaseRuns)
	var sum api.CaseRun
	for _, c := range run.CaseRuns {
		if c.Passed {
			passed++
		}
		sum.InputTokens += c.InputTokens
		sum.CacheWriteTokens += c.CacheWriteTokens
		sum.CacheReadTokens += c.CacheReadTokens
		sum.OutputTokens += c.OutputTokens
		sum.CostUsd += c.CostUsd
	}
	if dry {
		return fmt.Sprintf("%d/%d cases valid (dry run: the agent was not called, no cost)", passed, total)
	}
	var usdInr *float64
	if r != nil {
		usdInr = &r.USDINR
	}
	text := fmt.Sprintf("%d/%d cases passed, %s", passed, total, Cost(sum, usdInr))
	if r != nil {
		text += "\n" + r.Describe()
	}
	return text
}

// Cost writes a cost as tokens, dollars and rupees, with the cache reads apart from the new
// tokens. The rupees are left out when no rate is known.
func Cost(c api.CaseRun, usdInr *float64) string {
	text := fmt.Sprintf("%s new tokens (%s in, %s cache write, %s out), %s cache read, $%.3f",
		commas(c.InputTokens+c.CacheWriteTokens+c.OutputTokens), commas(c.InputTokens),
		commas(c.CacheWriteTokens), commas(c.OutputTokens), commas(c.CacheReadTokens), c.CostUsd)
	if usdInr != nil {
		text += fmt.Sprintf(", ₹%.2f", c.CostUsd**usdInr)
	}
	return text
}

// commas writes n with a comma between each group of three digits.
func commas(n int64) string {
	digits := fmt.Sprintf("%d", n)
	var out strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(digit)
	}
	return out.String()
}
