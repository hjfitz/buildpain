package github

import (
	"github.com/google/go-github/v84/github"
)

type Workflow struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Repo string `json:"repo"`
}

type GithubCache struct {
	Repos     []string   `json:"repos"`
	Workflows []Workflow `json:"workflows"`
}

type GithubClient struct {
	Client *github.Client
	Org    string
	Cache  GithubCache
}

func NewClient(org, key string) *GithubClient {
	c := github.NewClient(nil).WithAuthToken(key)
	return &GithubClient{
		Client: c,
		Org:    org,
		Cache: GithubCache{
			Repos:     []string{},
			Workflows: []Workflow{},
		},
	}
}
