package cmd

import (
	"fmt"

	"github.com/Kuntal6002/mc/internal/server"
	"github.com/spf13/cobra"
)

var version string

var installCmd = &cobra.Command{
	Use:   "install <server>",
	Short: "Install Paper for a Minecraft server",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		serverName := args[0]

		if version == "" {
			return fmt.Errorf("please specify a Minecraft version using --version")
		}

		if err := server.Install(serverName, version); err != nil {
			return err
		}

		fmt.Printf(
			"✓ Installed Paper %s for server %q\n",
			version,
			serverName,
		)

		return nil
	},
}

func init() {
	installCmd.Flags().StringVar(
		&version,
		"version",
		"",
		"Minecraft version (e.g. 1.21.8)",
	)

	rootCmd.AddCommand(installCmd)
}
