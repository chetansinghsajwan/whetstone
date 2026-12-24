// Package api is the HTTP API. The types and the routing are generated from api/openapi.yaml, and
// Server answers the requests from a Store.
package api

import (
	"context"
	"fmt"
	"log/slog"
)

// Store keeps the runs. The Postgres store implements it, and tests use a fake.
type Store interface {
	// CreateRun stores a run, and reports false when a run with the same id was already stored.
	CreateRun(ctx context.Context, run Run) (bool, error)
	// ListRuns returns the newest runs first.
	ListRuns(ctx context.Context) ([]RunSummary, error)
}

// Server answers the API requests from a Store.
type Server struct {
	Store Store
}

var _ StrictServerInterface = Server{}

// ListRuns lists the runs, newest first.
func (s Server) ListRuns(ctx context.Context, _ ListRunsRequestObject) (ListRunsResponseObject, error) {
	runs, err := s.Store.ListRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the runs: %w", err)
	}
	return ListRuns200JSONResponse(runs), nil
}

// CreateRun stores a run.
func (s Server) CreateRun(ctx context.Context, request CreateRunRequestObject) (CreateRunResponseObject, error) {
	if request.Body == nil {
		return CreateRun400JSONResponse{Message: "the request has no body"}, nil
	}
	if problem := validate(*request.Body); problem != "" {
		return CreateRun400JSONResponse{Message: problem}, nil
	}
	created, err := s.Store.CreateRun(ctx, *request.Body)
	if err != nil {
		return nil, fmt.Errorf("store the run: %w", err)
	}
	slog.InfoContext(ctx, "run stored", "run", request.Body.Id, "created", created, "case_runs", len(request.Body.CaseRuns))
	if !created {
		return CreateRun200Response{}, nil
	}
	return CreateRun201Response{}, nil
}

// validate says what is wrong with a run, or returns "" when it is fine.
func validate(run Run) string {
	switch {
	case run.Model == "":
		return "model is required"
	case run.Repeats < 1:
		return "repeats must be at least 1"
	}
	for i, c := range run.CaseRuns {
		switch {
		case c.Skill == "" || c.CaseName == "":
			return fmt.Sprintf("case run %d needs a skill and a case name", i)
		case c.Repeat < 1:
			return fmt.Sprintf("case run %d: repeat must be at least 1", i)
		}
	}
	return ""
}
