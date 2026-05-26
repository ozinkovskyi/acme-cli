package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/ozinkovskyi/acme-cli/internal/api"
)

type Workflow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type WorkflowList struct {
	Items      []Workflow `json:"items"`
	NextCursor *string    `json:"nextCursor"`
}

func NewWorkflowsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflows",
		Short: "List, get, and manage workflows",
	}
	cmd.AddCommand(newWorkflowsListCmd())
	cmd.AddCommand(newWorkflowsGetCmd())
	cmd.AddCommand(newWorkflowsRunCmd())
	return cmd
}

func newWorkflowsListCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List workflows in your account",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := api.New()
			if err != nil {
				return err
			}
			var list WorkflowList
			if err := client.Request("GET", "/workflows?limit=50", nil, &list); err != nil {
				return err
			}
			if jsonOut {
				return json.NewEncoder(os.Stdout).Encode(list)
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tSTATUS\tUPDATED")
			for _, wf := range list.Items {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", wf.ID, wf.Name, wf.Status, wf.UpdatedAt)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	return cmd
}

func newWorkflowsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <workflow-id>",
		Short: "Get a workflow by id",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client, err := api.New()
			if err != nil {
				return err
			}
			var wf Workflow
			if err := client.Request("GET", "/workflows/"+args[0], nil, &wf); err != nil {
				return err
			}
			return json.NewEncoder(os.Stdout).Encode(wf)
		},
	}
}

func newWorkflowsRunCmd() *cobra.Command {
	var inputJSON string
	cmd := &cobra.Command{
		Use:   "run <workflow-id>",
		Short: "Trigger a workflow run",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client, err := api.New()
			if err != nil {
				return err
			}
			var input map[string]any
			if inputJSON != "" {
				if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
					return fmt.Errorf("--input must be valid JSON: %w", err)
				}
			}
			body := map[string]any{"input": input}
			var run map[string]any
			if err := client.Request("POST", "/workflows/"+args[0]+"/runs", body, &run); err != nil {
				return err
			}
			return json.NewEncoder(os.Stdout).Encode(run)
		},
	}
	cmd.Flags().StringVar(&inputJSON, "input", "", "Input JSON for the workflow run")
	return cmd
}
