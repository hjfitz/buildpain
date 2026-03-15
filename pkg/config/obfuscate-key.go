package config

import "fmt"

func ObfuscateKey(key string) string {
	start := key[:10]
	end := key[len(key) - 5:len(key) - 1]
	return fmt.Sprintf("%s[...]%s", start, end)
}
