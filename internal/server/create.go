package server

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Kuntal6002/mc/internal/manifest"
)

// Create creates a new Minecraft server on disk.

func Create(name string) error {
	// Validate the requested server name.
	if name == "" {
		return fmt.Errorf("server name cannot be empty")
	}

	serverDir := filepath.Join("servers", name)

	// Prevent accidentally overwriting an existing server.
	if _, err := os.Stat(serverDir); err == nil {
		return fmt.Errorf("server %q already exists", name)
	}

	// Create the server root directory.
	if err := os.MkdirAll(serverDir, 0755); err != nil {
		return err
	}

	// Initialize the standard directory layout.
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

	// Create the default Minecraft configuration files.
	eula := filepath.Join(serverDir, "eula.txt")
	if err := os.WriteFile(eula, []byte("eula=false\n"), 0644); err != nil {
		return err
	}

	props := filepath.Join(serverDir, "server.properties")
	if err := os.WriteFile(props, []byte{}, 0644); err != nil {
		return err
	}

	// Persist the server metadata.
	m := manifest.Manifest{
		Name:      name,
		Type:      "vanilla",
		Version:   "",
		Java:      "",
		CreatedAt: time.Now().UTC(),
	}

	if err := manifest.Write(
		filepath.Join(serverDir, "manifest.yaml"),
		m,
	); err != nil {
		return err
	}

	return nil
}
