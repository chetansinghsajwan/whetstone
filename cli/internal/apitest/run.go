// Package apitest builds runs for tests.
package apitest

import (
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
)

// Run returns a run with one passing case run.
func Run(now time.Time) api.Run {
	return api.Run{
		Id:         uuid.New(),
		StartedAt:  now,
		GitCommit:  "abc123",
		GitDirty:   false,
		Model:      "model",
		JudgeModel: "model",
		Repeats:    1,
		CaseRuns: []api.CaseRun{{
			Id:               uuid.New(),
			Skill:            "skill",
			SkillHash:        "hash",
			CaseName:         "case",
			CaseHash:         "hash",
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
