// Command whetstone tests agent skills and agents by running a real agent against them.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: whetstone <command> [flags]

commands:
  run      run the tests, save the run, and upload it
  push     upload the saved runs to the server
  version  print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command named by args[0] and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return runCommand(args[1:], stdout, stderr)
	case "push":
		return pushCommand(args[1:], stdout, stderr)
	case "version", "-version", "--version":
		_, _ = fmt.Fprintln(stdout, "whetstone", version)
		return 0
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "whetstone: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

// defaultServer is where `whetstone-server` listens unless told otherwise.
const defaultServer = "http://127.0.0.1:8080"

// envOr returns the environment variable name, or fallback when it is not set.
func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
