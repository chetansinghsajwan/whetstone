// Command whetstone-server stores the results of test runs in Postgres and serves them, with the
// page, over HTTP. It never runs tests: `whetstone run` does, and uploads the results here.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chetansinghsajwan/whetstone/backend/internal/server"
	"github.com/chetansinghsajwan/whetstone/backend/internal/store"
	"github.com/chetansinghsajwan/whetstone/backend/internal/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// minTokenLength is the shortest token the server accepts, so a placeholder cannot guard the API.
const minTokenLength = 16

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run starts the API and the page, stops on an interrupt, and returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("whetstone-server", flag.ContinueOnError)
	flags.SetOutput(stderr)
	showVersion := flags.Bool("version", false, "print the version and exit")
	addr := flags.String("addr", envOr("WHETSTONE_ADDR", "127.0.0.1:8080"), "the address to listen on")
	databaseURL := flags.String("database-url", os.Getenv("WHETSTONE_DATABASE_URL"), "the Postgres to store the runs in")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		_, _ = fmt.Fprintln(stdout, "whetstone-server", version)
		return 0
	}
	// The token comes from the environment only, so it never shows in the process list.
	token := os.Getenv("WHETSTONE_TOKEN")
	if len(token) < minTokenLength {
		_, _ = fmt.Fprintf(stderr, "whetstone-server: WHETSTONE_TOKEN is required and must be at least %d characters\n", minTokenLength)
		return 2
	}
	if *databaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "whetstone-server: --database-url or WHETSTONE_DATABASE_URL is required")
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, *databaseURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "whetstone-server:", err)
		return 1
	}
	defer db.Close()

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(db, web.Assets(), token),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() {
		slog.Info("server started", "addr", *addr)
		failed <- srv.ListenAndServe()
	}()

	select {
	case err := <-failed:
		_, _ = fmt.Fprintln(stderr, "whetstone-server:", err)
		return 1
	case <-ctx.Done():
	}
	slog.Info("server stopping")
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		_, _ = fmt.Fprintln(stderr, "whetstone-server:", err)
		return 1
	}
	return 0
}

// envOr returns the environment variable name, or fallback when it is not set.
func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
