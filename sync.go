package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Repo is the GitHub data the site shows. It leaves out star and download counts, which
// would go stale in a snapshot.
type Repo struct {
	URL       string         `json:"html_url"`
	Private   bool           `json:"private"`
	Created   time.Time      `json:"created_at"`
	Pushed    time.Time      `json:"pushed_at"`
	License   *License       `json:"license"`
	Languages map[string]int `json:"languages"`
}

// License is the SPDX identifier GitHub detected.
type License struct {
	ID string `json:"spdx_id"`
}

type metadata struct {
	Repos map[string]Repo `json:"repos"`
}

func getJSON(url string, v any) error {
	client := &http.Client{Timeout: 15 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", url, res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(v)
}

// sync refreshes content/github.json from the public GitHub API. It sends no token, so
// private repos can't end up on the site.
func syncMetadata() error {
	projects, err := loadProjects()
	if err != nil {
		return err
	}
	out := metadata{Repos: map[string]Repo{}}
	for _, p := range projects {
		api := "https://api.github.com/repos/trevv16/" + p.Repo
		var repo Repo
		if err := getJSON(api, &repo); err != nil {
			return err
		}
		if repo.Private {
			return fmt.Errorf("%s is private", p.Repo)
		}
		if err := getJSON(api+"/languages", &repo.Languages); err != nil {
			return err
		}
		out.Repos[p.Repo] = repo
	}
	body, err := json.MarshalIndent(out, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile("content/github.json", append(body, '\n'), 0o644)
}
