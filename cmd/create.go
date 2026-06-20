package cmd

import (
	"fmt"

	"github.com/Kuntal6002/mc/internal/server"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a Minecraft server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		if err := server.Create(name); err != nil {
			return err
		}

		fmt.Printf("✓ Created server %q\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
