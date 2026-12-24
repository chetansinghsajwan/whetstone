// Package apitest builds sample API values for the tests.
package apitest

import (
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/whetstone/backend/internal/api"
)

// Run returns a run with one passing case run.
func Run(now time.Time) api.Run {
	return api.Run{
		Id:         uuid.New(),
		StartedAt:  now,
		GitCommit:  "abc123",
		Model:      "test-model",
		JudgeModel: "test-model",
		Repeats:    1,
		CaseRuns: []api.CaseRun{{
			Id:               uuid.New(),
			Skill:            "demo",
			SkillHash:        "skill-hash",
			CaseName:         "greet",
			CaseHash:         "case-hash",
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
