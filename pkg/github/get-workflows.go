package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v84/github"
)

func (c *GithubClient) GetRepos() []string {
	ctx := context.Background()
	repos, _, err := c.Client.Repositories.ListByOrg(
		ctx,
		c.Org,
		&github.RepositoryListByOrgOptions{
			Type: "all",
			ListOptions: github.ListOptions{
				PerPage: 100,
			},
		},
	)

	if err != nil {
		fmt.Printf("failed to list repos: %w", err)
		return nil
	}

	result := []string{}

	for _, repo := range repos {
		result = append(result, repo.GetName())
	}

	return result

}

func (c *GithubClient) GetOrgWorkflows() []Workflow {
	ctx := context.Background()
	repos := c.GetRepos()

	fmt.Printf("Found %d repos\n", len(repos))

	org_workflows := []Workflow{}
	for _, r := range repos {
		wfs, _, _ := c.Client.Actions.ListWorkflows(
			ctx,
			c.Org,
			r,
			&github.ListOptions{
				PerPage: 100,
			},
		)

		for _, w := range wfs.Workflows {
			org_workflows = append(
				org_workflows,
				Workflow{
					ID:   w.GetID(),
					Name: w.GetName(),
					Repo: r,
				},
			)
		}
	}

	return org_workflows

}
