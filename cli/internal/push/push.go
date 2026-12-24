// Package push uploads the runs in the outbox to the server.
package push

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
	"github.com/chetansinghsajwan/whetstone/cli/internal/outbox"
)

// requestTimeout is how long one upload may take before the run stays in the outbox.
const requestTimeout = 30 * time.Second

// Result counts what a push did.
type Result struct {
	// Uploaded is how many runs the server stored.
	Uploaded int
	// Known is how many runs the server already had.
	Known int
}

// Run uploads every run in the outbox to the server at serverURL, with the bearer token, and removes each one the server
// has. It stops at the first failure and leaves that run and the rest in the outbox.
func Run(ctx context.Context, box outbox.Outbox, serverURL, token string) (Result, error) {
	var result Result
	paths, err := box.List()
	if err != nil {
		return result, err
	}
	client, err := api.NewClientWithResponses(serverURL+"/api/v1", api.WithHTTPClient(&http.Client{Timeout: requestTimeout}),
		api.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer "+token)
			return nil
		}),
	)
	if err != nil {
		return result, fmt.Errorf("set up the client: %w", err)
	}
	for _, path := range paths {
		run, err := box.Load(path)
		if err != nil {
			return result, err
		}
		slog.InfoContext(ctx, "uploading run", "run", run.Id, "server", serverURL)
		response, err := client.CreateRunWithResponse(ctx, run)
		if err != nil {
			return result, fmt.Errorf("upload run %s: %w", run.Id, err)
		}
		switch response.StatusCode() {
		case http.StatusUnauthorized:
			return result, fmt.Errorf("upload run %s: the server refused the token, check WHETSTONE_TOKEN", run.Id)
		case http.StatusCreated:
			result.Uploaded++
		case http.StatusOK:
			result.Known++
		default:
			return result, fmt.Errorf("upload run %s: the server answered %s", run.Id, response.Status())
		}
		if err := box.Remove(path); err != nil {
			return result, err
		}
	}
	return result, nil
}
