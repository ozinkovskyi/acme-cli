package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/ozinkovskyi/acme-cli/internal/api"
)

// NewLoginCommand stores an API key at ~/.acme/credentials with mode 0600.
// On macOS/Linux this is the standard pattern; Windows uses %USERPROFILE%.
func NewLoginCommand() *cobra.Command {
	var apiKey string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with an API key",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if apiKey == "" {
				return fmt.Errorf("--api-key is required")
			}
			if err := api.StoreKey(apiKey); err != nil {
				return fmt.Errorf("failed to store key: %w", err)
			}
			fmt.Println("✓ logged in")
			return nil
		},
	}
	cmd.Flags().StringVar(&apiKey, "api-key", "", "Your Acme API key (get one from the dashboard)")
	return cmd
}
