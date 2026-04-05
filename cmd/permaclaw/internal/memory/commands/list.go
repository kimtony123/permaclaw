package commands

import (
	"github.com/spf13/cobra"

	"github.com/aostore-ar/permaclaw/cmd/permaclaw/internal"
)

func NewListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List all memory processes owned by the current wallet",
		Example: `  permaclaw memory list`,
		RunE: func(_ *cobra.Command, _ []string) error {
			client, _, err := internal.LoadAOWalletAndConfig()
			if err != nil {
				return err
			}
			return internal.ListMemoryProcesses(client)
		},
	}
	return cmd
}
