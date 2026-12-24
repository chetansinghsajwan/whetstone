package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/outbox"
	"github.com/chetansinghsajwan/whetstone/cli/internal/push"
	"github.com/chetansinghsajwan/whetstone/cli/internal/runner"
)

// runCommand runs the tests, saves the run to the outbox, and tries to upload it.
func runCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("whetstone run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	outboxDir := flags.String("outbox", "", "the folder for runs that are not uploaded yet (default: the state directory)")
	serverURL := flags.String("server", envOr("WHETSTONE_SERVER", defaultServer), "the server to upload to")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	box, err := openOutbox(*outboxDir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "whetstone:", err)
		return 2
	}

	run := runner.Stub(time.Now())
	slog.Info("run finished", "run", run.Id, "case_runs", len(run.CaseRuns), "agent", "stub")
	path, err := box.Save(run)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "whetstone:", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "saved", path)

	// A server that is down is not a failure: the run is safe in the outbox for `whetstone push`.
	result, err := push.Run(context.Background(), box, *serverURL)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "whetstone: not uploaded, run `whetstone push` later: %v\n", err)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "uploaded %d, already stored %d\n", result.Uploaded, result.Known)
	return 0
}

// openOutbox returns the outbox in dir, or the default one when dir is empty.
func openOutbox(dir string) (outbox.Outbox, error) {
	if dir == "" {
		var err error
		if dir, err = outbox.DefaultDir(); err != nil {
			return outbox.Outbox{}, fmt.Errorf("find the outbox: %w", err)
		}
	}
	return outbox.Outbox{Dir: dir}, nil
}
