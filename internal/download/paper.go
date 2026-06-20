package download

import (
	"fmt"
	"net/url"
	"net/http"
	"encoding/json"
)

//Domain Object Returned by our package
type Release struct{
	Version string
	Build int
	URL string
}

//Model the Json Returned by the Paper API
type VersionResponse struct{
	Version Version `json:"version"`
	Builds []int `json:"builds"`
}

//Nested Json object
type Version struct{
	ID string `json:"id"`
}

func Latest (version string) (Release,error){
	//Build the URL
	baseURL := "https://fill.papermc.io/v3/projects/paper/versions"
	reqUrl,err := url.JoinPath(baseURL,version)
	if err!=nil{
		return Release{},err
	}
	//Make request to URL
	resp,err := http.Get(reqUrl)
	if err!=nil{
		return Release{},err
	}
	//Close the response
	defer resp.Body.Close()

	//Decode the Json you received from reqUrl
	var result VersionResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
    	return Release{}, err
	}

	// Ensure at least one build exists.
	if len(result.Builds) == 0 {
		return Release{}, fmt.Errorf("no builds found for version %q", version)
	}

	// Paper returns builds newest-first.
	build := result.Builds[0]

	// Construct the download URL.
	downloadURL := fmt.Sprintf(
		"https://fill.papermc.io/v3/projects/paper/versions/%s/builds/%d/downloads/paper-%s-%d.jar",
		result.Version.ID,
		build,
		result.Version.ID,
		build,
	)

	return Release{
		Version: result.Version.ID,
		Build:   build,
		URL:     downloadURL,
	}, nil

}
