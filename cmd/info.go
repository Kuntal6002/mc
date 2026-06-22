package cmd

import (
	"fmt"

	"github.com/Kuntal6002/mc/internal/server"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Show information about a Minecraft server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]


		// Call server.Get(name)
		srv,err :=server.Get(name)
		if err!=nil{
			return err
		}

		// Print the information
		fmt.Printf("Name       : %s\n", srv.Manifest.Name)
		fmt.Printf("Type       : %s\n", srv.Manifest.Type)
		fmt.Printf("Version    : %s\n", srv.Manifest.Version)
		fmt.Printf("Java       : %s\n", srv.Manifest.Java)
		fmt.Printf("Created At : %s\n", srv.Manifest.CreatedAt)
		fmt.Printf("Path       : %s\n", srv.Path)
		// Return nil
		return nil
	},
}

func init(){
	rootCmd.AddCommand(infoCmd)
}
