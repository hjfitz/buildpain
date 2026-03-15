package config

import (
	"flag"
)

type Config struct {
	ApiKey    string
	Org       string
	SoundsDir string
}

func GetConfig() Config {
	key := GetApiKey()

	org := flag.String("org", "", "The github organisation to scan")

	soundDir := flag.String(
		"sounds-dir", 
		"./sounds", 
		"A directory of sounds to read",
	)

	flag.Parse()

	return Config{ApiKey: key, Org: *org, SoundsDir: *soundDir}
}
