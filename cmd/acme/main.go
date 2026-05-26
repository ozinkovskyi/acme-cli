package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/ozinkovskyi/acme-cli/internal/commands"
)

const version = "1.2.1"

func main() {
	root := &cobra.Command{
		Use:     "acme",
		Short:   "Acme Workflow CLI",
		Version: version,
	}

	root.AddCommand(commands.NewLoginCommand())
	root.AddCommand(commands.NewWorkflowsCommand())
	root.AddCommand(commands.NewRunCommand())
	root.AddCommand(commands.NewUsersCommand())

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
