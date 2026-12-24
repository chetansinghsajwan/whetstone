package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/chetansinghsajwan/whetstone/cli/internal/outbox"
	"github.com/chetansinghsajwan/whetstone/cli/internal/push"
)

// uploadFlags are the flags of the commands that upload runs.
type uploadFlags struct {
	outbox string
	server string
}

func (f *uploadFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.outbox, "outbox", "", "the folder for runs that are not uploaded yet (default: the state directory)")
	cmd.Flags().StringVar(&f.server, "server", envOr("WHETSTONE_SERVER", defaultServer), "the server to upload to")
}

func newPushCmd() *cobra.Command {
	var flags uploadFlags
	cmd := &cobra.Command{
		Use:   "push",
		Short: "Upload the saved runs to the server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			box, err := openOutbox(flags.outbox)
			if err != nil {
				return usageError("%v", err)
			}
			result, err := push.Run(cmd.Context(), box, flags.server, os.Getenv("WHETSTONE_TOKEN"))
			if err != nil {
				return failure("%v", err)
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "uploaded %d, already stored %d\n", result.Uploaded, result.Known)
			return nil
		},
	}
	flags.add(cmd)
	return cmd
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
