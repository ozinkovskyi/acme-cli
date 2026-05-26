package commands

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"
	"github.com/ozinkovskyi/acme-cli/internal/api"
)

func NewUsersCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "users",
		Short: "User-related operations",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "me",
		Short: "Show the currently authenticated user",
		RunE: func(_ *cobra.Command, _ []string) error {
			client, err := api.New()
			if err != nil {
				return err
			}
			var me map[string]any
			if err := client.Request("GET", "/users/me", nil, &me); err != nil {
				return err
			}
			return json.NewEncoder(os.Stdout).Encode(me)
		},
	})
	return cmd
}
