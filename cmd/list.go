package cmd

import (
	"fmt"

	"github.com/Kuntal6002/mc/internal/server"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all Mincraft servers",
	RunE: func(cmd *cobra.Command, args []string) error {

		// Call server.Get(name)
		servers,err :=server.List()

		if err != nil {
			return err
		}

		if len(servers) == 0 {
			fmt.Println("No servers found.")
			return nil
		}

		fmt.Printf("%-20s %-12s %-12s\n", "NAME", "TYPE", "VERSION")

		for _, srv := range servers {
			version := srv.Manifest.Version
			if version == "" {
				version = "-"
			}

			fmt.Printf(
				"%-20s %-12s %-12s\n",
				srv.Manifest.Name,
				srv.Manifest.Type,
				version,
			)
		}

		return nil
	},
}

func init(){
	rootCmd.AddCommand(listCmd)
}
