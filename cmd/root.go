/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)



// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mc",
	Short: "Manage self-hosted Minecraft servers",
	Long: `mc is a CLI for managing self-hosted Minecraft servers.It aims to simplify downloading server software,
managing Java installations, worlds, plugins,
backups, and server lifecycle.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(
		createCmd,
		versionCmd,
		listCmd,
		infoCmd,
		installCmd,
		runCmd,
	)
}


