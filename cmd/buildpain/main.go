package main

import (
	"fmt"
	"time"

	"github.com/hjfitz/buildpain/pkg/config"
	"github.com/hjfitz/buildpain/pkg/github"
	"github.com/hjfitz/buildpain/pkg/scream"
)

func main() {
	cfg := config.GetConfig()
	c := github.NewClient(cfg.Org, cfg.ApiKey)
	s := scream.NewPlayer(cfg.SoundsDir)

	fmt.Printf(
		"Fetching for %s (key: %s)\n",
		cfg.Org,
		config.ObfuscateKey(cfg.ApiKey),
	)

	wfs := c.GetOrgWorkflows()

	fmt.Printf("Fetching failures for %d workflows\n", len(wfs))
	fails := c.GetFailedBuildResults(wfs)

	fmt.Printf("There were %d failures\n", len(fails))

	for {
		for _, fail := range fails {
			failedAt := fail.FailureDate
			now := time.Now().Unix()
			diff := now - failedAt
			fmt.Printf("failed at: %s, %d seconds ago\n", failedAt, diff)

			if diff <= 60 {
				s.Scream()
			}
		}

		time.Sleep(60)
	}
}
