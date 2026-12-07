//go:build windows

package config

import (
	"os"
	"syscall"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

func DetectLanguage() string {
	for _, key := range []string{"OAR_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(key); value != "" {
			return NormalizeLanguage(value)
		}
	}
	languageID, _, _ := procGetUserDefaultUILanguage.Call()
	primary := languageID & 0x3ff
	sublang := (languageID >> 10) & 0x3f
	switch primary {
	case 0x04:
		if sublang == 0x01 {
			return "zh-TW"
		}
		return "zh-CN"
	case 0x11:
		return "ja"
	case 0x12:
		return "ko"
	default:
		return "en"
	}
}
