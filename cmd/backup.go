package cmd

import (
	"fmt"

	"github.com/Kuntal6002/mc/internal/backup"
	"github.com/Kuntal6002/mc/internal/server"

	"github.com/spf13/cobra"
)

var backupCmd = &cobra.Command{
	Use:   "backup <server>",
	Short: "Backup a Minecraft Server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		srv, err := server.Get(args[0])
		if err != nil {
			return err
		}

		path,err := backup.Create(srv.Path)
		if err != nil {
			return err
		}

		fmt.Printf("✓ Backup created: %s\n", path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(backupCmd)
}
