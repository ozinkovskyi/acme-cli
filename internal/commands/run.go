package commands

import (
	"github.com/spf13/cobra"
)

// NewRunCommand is a top-level alias for `acme workflows run` — power users
// expect `acme run <wf>` to work without typing the parent command.
func NewRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "run <workflow-id>",
		Short: "Alias for `acme workflows run <workflow-id>`",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			runCmd := newWorkflowsRunCmd()
			return runCmd.RunE(cmd, args)
		},
	}
}
