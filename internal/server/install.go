package server

import (
	"path/filepath"

	"github.com/Kuntal6002/mc/internal/download"
	"github.com/Kuntal6002/mc/internal/manifest"
)

func Install(serverName string, version string) error {
	//Get a server by it's name
	server, err := Get(serverName)
	if err != nil {
		return err
	}

	//This Gets the Release URL
	release, err := download.Latest(version)
	if err != nil {
		return err
	}

	//Download the Release version
	jarPath := filepath.Join(server.Path, "server.jar")
	if err := download.Download(release, jarPath); err != nil {
		return err
	}
	//Update the manifest
	server.Manifest.Version = version
	server.Manifest.Type = "paper"

	//Write the manifest to disk
	manifestPath := filepath.Join(server.Path, "manifest.yaml")
	if err = manifest.Write(manifestPath, server.Manifest); err != nil {
		return err
	}

	return nil

}
// TODO:
// Installation is not transactional.
// If downloading succeeds but manifest writing fails,
// the server may be left in a partially installed state.
