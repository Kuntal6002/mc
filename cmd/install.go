package cmd

import (
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "Install <server>",
	Short: "Install MineCraft paper server",
}
