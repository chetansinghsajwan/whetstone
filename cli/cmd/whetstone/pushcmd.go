package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/chetansinghsajwan/whetstone/cli/internal/push"
)

// pushCommand uploads every saved run to the server.
func pushCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("whetstone push", flag.ContinueOnError)
	flags.SetOutput(stderr)
	outboxDir := flags.String("outbox", "", "the folder of runs that are not uploaded yet (default: the state directory)")
	serverURL := flags.String("server", envOr("WHETSTONE_SERVER", defaultServer), "the server to upload to")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	box, err := openOutbox(*outboxDir)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "whetstone:", err)
		return 2
	}
	result, err := push.Run(context.Background(), box, *serverURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "whetstone:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "uploaded %d, already stored %d\n", result.Uploaded, result.Known)
	return 0
}
