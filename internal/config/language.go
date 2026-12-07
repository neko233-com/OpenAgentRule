//go:build !windows

package config

import "os"

func DetectLanguage() string {
	for _, key := range []string{"OAR_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(key); value != "" {
			return NormalizeLanguage(value)
		}
	}
	return "en"
}
