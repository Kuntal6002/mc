package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const Version = "development"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show mc version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("mc %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
