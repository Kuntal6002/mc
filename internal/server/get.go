package server

import (
	"fmt"
	"os"
	"path/filepath"
	"github.com/Kuntal6002/mc/internal/manifest"
)


// Get returns a server by its name.
func Get(name string) (Server, error) {
	// Validate the provided server name.
	if err := ValidateName(name); err != nil {
		return Server{}, err
	}

	// Build the server's directory path.
	serverDir := filepath.Join("servers", name)

	// Ensure the server directory exists.
	if _, err := os.Stat(serverDir); err != nil {
		if os.IsNotExist(err) {
			return Server{}, fmt.Errorf("server %q does not exist", name)
		}
		return Server{}, err
	}

	// Load the server's manifest.
	manifestPath := filepath.Join(serverDir, "manifest.yaml")

	m, err := manifest.Read(manifestPath)
	if err != nil {
		return Server{}, err
	}

	// Return the in-memory representation of the server.
	return Server{
		Path:     serverDir,
		Manifest: m,
	}, nil
}
