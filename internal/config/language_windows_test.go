//go:build windows

package config

import "testing"

func TestDetectLanguagePrefersEnvironment(t *testing.T) {
	cases := map[string]string{
		"zh-CN":       "zh-CN",
		"zh_TW":       "zh-TW",
		"ja_JP.UTF-8": "ja",
		"fr_FR":       "en",
	}
	for value, want := range cases {
		t.Setenv("OAR_LANG", value)
		t.Setenv("LC_ALL", "")
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", "")
		if got := DetectLanguage(); got != want {
			t.Errorf("DetectLanguage(OAR_LANG=%q)=%q want %q", value, got, want)
		}
	}
}

func TestDetectLanguageFallsBackToLANG(t *testing.T) {
	t.Setenv("OAR_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "ko_KR.UTF-8")
	if got := DetectLanguage(); got != "ko" {
		t.Fatalf("DetectLanguage()=%q want ko", got)
	}
}

func TestDetectLanguageUsesWindowsDefault(t *testing.T) {
	t.Setenv("OAR_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	got := DetectLanguage()
	switch got {
	case "zh-CN", "zh-TW", "ja", "ko", "en":
	default:
		t.Fatalf("unexpected language %q", got)
	}
}
