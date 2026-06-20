package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a Minecraft server",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating a Minecraft server...")
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
