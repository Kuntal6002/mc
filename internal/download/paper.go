package download

import (
	"fmt"
	"net/url"
	"net/http"
	"encoding/json"
	"os"
	"io"
	"strconv"
)

//Domain Object Returned by our package
type Release struct{
	Version string
	Build int
	URL string
}

// Response from:
// GET /v3/projects/paper/versions/{version}
type VersionResponse struct {
	Version Version `json:"version"`
	Builds  []int   `json:"builds"`
}

type Version struct {
	ID string `json:"id"`
}

// Response from:
// GET /v3/projects/paper/versions/{version}/builds/{build}
type BuildResponse struct {
	ID        int       `json:"id"`
	Downloads Downloads `json:"downloads"`
}

type Downloads struct {
	ServerDefault DownloadInfo `json:"server:default"`
}

type DownloadInfo struct {
	Name      string     `json:"name"`
	URL       string     `json:"url"`
	Size      int64      `json:"size"`
	Checksums Checksums  `json:"checksums"`
}

type Checksums struct {
	SHA256 string `json:"sha256"`
}

func Latest(version string) (Release, error) {
	baseURL := "https://fill.papermc.io/v3/projects/paper/versions"

	// ---------------------------------------------------
	// First request:
	// GET /versions/{version}
	// ---------------------------------------------------
	versionURL, err := url.JoinPath(baseURL, version)
	if err != nil {
		return Release{}, err
	}

	resp, err := http.Get(versionURL)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var versionResp VersionResponse
	if err := json.NewDecoder(resp.Body).Decode(&versionResp); err != nil {
		return Release{}, err
	}

	if len(versionResp.Builds) == 0 {
		return Release{}, fmt.Errorf("no builds found for version %s", version)
	}

	latestBuild := versionResp.Builds[0]

	// ---------------------------------------------------
	// Second request:
	// GET /versions/{version}/builds/{build}
	// ---------------------------------------------------
	buildURL, err := url.JoinPath(
		baseURL,
		version,
		"builds",
		strconv.Itoa(latestBuild),
	)
	if err != nil {
		return Release{}, err
	}

	resp, err = http.Get(buildURL)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var buildResp BuildResponse
	if err := json.NewDecoder(resp.Body).Decode(&buildResp); err != nil {
		return Release{}, err
	}

	return Release{
		Version: version,
		Build:   latestBuild,
		URL:     buildResp.Downloads.ServerDefault.URL,
	}, nil
}
//This Downloads the JAR from the URL
func Download (release Release,destination string) error {
	// Download the JAR from the Paper server.
	resp, err := http.Get(release.URL)
	if err != nil {
	return err
	}
	defer resp.Body.Close()

	//Creates a Destination to save to  also Opens a Stream
	file, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer file.Close()

	//Copies Stream of resp.Body to file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return err
	}
	return nil
}
