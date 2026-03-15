package github

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-github/v84/github"
)

type WorkflowResult struct {
	ID          int64
	Name        string
	IsSuccess   bool
	FailureDate int64
}

func (c *GithubClient) GetFailedBuildResults(workflows []Workflow) []WorkflowResult {
	results := []WorkflowResult{}
	ctx := context.Background()

	yday := time.Now().AddDate(0, 0, -1)
	filter := fmt.Sprintf(">%s", yday.Format("2006-01-02"))

	for _, w := range workflows {
		runs, _, err := c.Client.Actions.ListWorkflowRunsByID(
			ctx,
			c.Org,
			w.Repo,
			w.ID,
			&github.ListWorkflowRunsOptions{
				Created: filter,
			},
		)

		if err != nil || runs == nil {
			continue
		}

		for _, run := range runs.WorkflowRuns {
			if run.GetConclusion() == "failure" || run.GetConclusion() == "timed_out" {
				result := WorkflowResult{
					Name:        run.GetName(),
					ID:          w.ID,
					FailureDate: run.GetCreatedAt().Unix(),
					IsSuccess:   false,
				}
				results = append(results, result)
			}
		}
	}

	return results
}
