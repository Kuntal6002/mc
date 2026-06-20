package server

import (
	"os"
	"path/filepath"

	"github.com/Kuntal6002/mc/internal/manifest"
)

func List() ([]Server, error) {
	// All discovered servers will be collected here.
	var servers []Server

	// Read every entry inside the servers directory.
	entries, err := os.ReadDir("servers")
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		// Ignore regular files. We only care about server directories.
		if !entry.IsDir() {
			continue
		}

		serverDir := filepath.Join("servers", entry.Name())

		// Load the server's manifest.
		m, err := manifest.Read(
			filepath.Join(serverDir, "manifest.yaml"),
		)
		if err != nil {
			return nil, err
		}

		// Build the in-memory representation of the server.
		servers = append(servers, Server{
			Path:     serverDir,
			Manifest: m,
		})
	}

	return servers, nil
}
