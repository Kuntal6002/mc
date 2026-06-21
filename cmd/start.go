package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/Kuntal6002/mc/internal/server"

)
var runCmd= &cobra.Command{
	Use:   "run <server>",
	Short: "run Jar for a Minecraft server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverName := args[0]

		if err := server.Start(serverName); err != nil {
			return err
		}

		fmt.Printf("Ran Jar for server %q\n",serverName,)

		return nil
	},

}

func init() {
	rootCmd.AddCommand(runCmd)
}

