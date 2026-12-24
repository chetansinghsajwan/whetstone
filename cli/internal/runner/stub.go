// Package runner runs tests and produces the runs the server stores.
package runner

import (
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
)

// Stub returns a made-up run with one passing case run. It stands in for the real agent until the
// runner exists, so the path from the CLI to the page can be built and tried end to end.
func Stub(now time.Time) api.Run {
	return api.Run{
		Id:         uuid.New(),
		StartedAt:  now,
		GitCommit:  "stub",
		GitDirty:   false,
		Model:      "stub",
		JudgeModel: "stub",
		Repeats:    1,
		CaseRuns: []api.CaseRun{{
			Id:               uuid.New(),
			Skill:            "stub-skill",
			SkillHash:        "stub",
			CaseName:         "stub-case",
			CaseHash:         "stub",
			Repeat:           1,
			Passed:           true,
			InputTokens:      10,
			CacheWriteTokens: 20,
			CacheReadTokens:  30,
			OutputTokens:     40,
			CostUsd:          0.01,
			DurationSeconds:  1.5,
		}},
	}
}
