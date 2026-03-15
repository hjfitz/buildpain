package config

import "os"

func GetApiKey() string {
	var key string
	candidates := []string{
		"GITHUB_TOKEN",
		"GH_TOKEN",
		"GITHUB_KEY",
	}

	for _, v := range candidates {
		c := os.Getenv(v)
		if len(c) > 0 {
			key = c
			break
		}
	}

	return key
}
