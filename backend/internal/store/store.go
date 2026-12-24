// Package store keeps runs in Postgres. It is the only package that talks to the database.
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/oapi-codegen/runtime/types"
	"github.com/pressly/goose/v3"

	"github.com/chetansinghsajwan/whetstone/backend/internal/api"
	"github.com/chetansinghsajwan/whetstone/backend/migrations"
)

// maxListed is how many runs the list returns. Paging comes with the compare view.
const maxListed = 200

// Store is a pool of connections to the results database.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects to the database at url and brings its tables up to date.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect to the database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("reach the database: %w", err)
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

// Close releases the connections.
func (s *Store) Close() {
	s.pool.Close()
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	provider, err := goose.NewProvider(goose.DialectPostgres, stdlib.OpenDBFromPool(pool), migrations.FS)
	if err != nil {
		return fmt.Errorf("set up the migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply the migrations: %w", err)
	}
	return nil
}

// CreateRun stores a run and its case runs in one transaction. It reports false, and changes
// nothing, when a run with the same id is already stored.
func (s *Store) CreateRun(ctx context.Context, run api.Run) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx,
		`insert into runs (id, started_at, git_commit, git_dirty, model, judge_model, repeats, usd_inr, rate_date)
		 values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 on conflict (id) do nothing`,
		run.Id, run.StartedAt, run.GitCommit, run.GitDirty, run.Model, run.JudgeModel, run.Repeats,
		run.UsdInr, dateOrNil(run.RateDate),
	)
	if err != nil {
		return false, fmt.Errorf("insert the run: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}

	for _, c := range run.CaseRuns {
		detail, err := json.Marshal(map[string]any{
			"assertions":   c.Assertions,
			"toolsUsed":    c.ToolsUsed,
			"skillsLoaded": c.SkillsLoaded,
		})
		if err != nil {
			return false, fmt.Errorf("encode the detail of case run %s: %w", c.Id, err)
		}
		_, err = tx.Exec(ctx,
			`insert into case_runs (id, run_id, skill, skill_hash, case_name, case_hash, repeat, passed, error, answer,
			                        input_tokens, cache_write_tokens, cache_read_tokens, output_tokens,
			                        cost_usd, cost_inr, duration_seconds, detail)
			 values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
			c.Id, run.Id, c.Skill, c.SkillHash, c.CaseName, c.CaseHash, c.Repeat, c.Passed, deref(c.Error), c.Answer,
			c.InputTokens, c.CacheWriteTokens, c.CacheReadTokens, c.OutputTokens,
			c.CostUsd, c.CostInr, c.DurationSeconds, detail,
		)
		if err != nil {
			return false, fmt.Errorf("insert case run %s: %w", c.Id, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit: %w", err)
	}
	return true, nil
}

// ListRuns returns the newest runs first, each with its totals.
func (s *Store) ListRuns(ctx context.Context) ([]api.RunSummary, error) {
	rows, err := s.pool.Query(ctx,
		`select r.id, r.started_at, r.git_commit, r.git_dirty, r.model, r.judge_model, r.repeats,
		        r.usd_inr, r.rate_date,
		        count(c.id), count(c.id) filter (where c.passed), coalesce(sum(c.cost_usd), 0)
		 from runs r left join case_runs c on c.run_id = r.id
		 group by r.id
		 order by r.started_at desc, r.id
		 limit $1`, maxListed)
	if err != nil {
		return nil, fmt.Errorf("query the runs: %w", err)
	}
	defer rows.Close()

	summaries := []api.RunSummary{}
	for rows.Next() {
		var run api.RunSummary
		var rateDate *time.Time
		if err := rows.Scan(&run.Id, &run.StartedAt, &run.GitCommit, &run.GitDirty, &run.Model, &run.JudgeModel,
			&run.Repeats, &run.UsdInr, &rateDate, &run.CaseRunCount, &run.PassedCount, &run.CostUsd); err != nil {
			return nil, fmt.Errorf("read a run: %w", err)
		}
		if rateDate != nil {
			run.RateDate = &types.Date{Time: *rateDate}
		}
		summaries = append(summaries, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the runs: %w", err)
	}
	return summaries, nil
}

func dateOrNil(d *types.Date) *time.Time {
	if d == nil {
		return nil
	}
	return &d.Time
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
