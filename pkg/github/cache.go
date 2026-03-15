package github

import (
	"encoding/json"
	"errors"
	"os"
)

const CACHE_FILE_NAME = "./gh-cache.json"

func WriteCache(cache GithubCache) {
	out, _ := json.MarshalIndent(cache, "", "  ")

	b := []byte(out)

	os.WriteFile(CACHE_FILE_NAME, b, 0644)

}

func ReadCache() GithubCache {
	if _, err := os.Stat(CACHE_FILE_NAME); errors.Is(err, os.ErrNotExist) {
		return GithubCache{
			Repos:     []string{},
			Workflows: []Workflow{},
		}
	}

	return GithubCache{
		Repos:     []string{},
		Workflows: []Workflow{},
	}
}
