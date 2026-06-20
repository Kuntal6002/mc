package server

import (
	"fmt"
	"os"
	"path/filepath"
)

func Create(name string) error {
	if name == "" {
		return fmt.Errorf("server name cannot be empty")
	}

	serverDir := filepath.Join("servers", name)

	// Check if server already exists
	if _, err := os.Stat(serverDir); err == nil {
		return fmt.Errorf("server %q already exists", name)
	}

	// Create root directory
	if err := os.MkdirAll(serverDir, 0755); err != nil {
		return err
	}

	// Create subdirectories
	dirs := []string{
		"logs",
		"plugins",
		"worlds",
		"backups",
	}

	for _, dir := range dirs {
		path := filepath.Join(serverDir, dir)

		if err := os.MkdirAll(path, 0755); err != nil {
			return err
		}
	}

	// Create eula.txt
	eula := filepath.Join(serverDir, "eula.txt")
	if err := os.WriteFile(eula, []byte("eula=false\n"), 0644); err != nil {
		return err
	}

	// Create server.properties
	props := filepath.Join(serverDir, "server.properties")
	if err := os.WriteFile(props, []byte{}, 0644); err != nil {
		return err
	}

	return nil
}
