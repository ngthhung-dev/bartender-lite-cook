package main

import "strings"

// langFromLocale maps a locale name such as "vi-VN", "zh_CN.UTF-8" or "ko-KR"
// to an interface language. Traditional Chinese locales stay English, since
// the app only ships Simplified Chinese.
func langFromLocale(locale string) string {
	l := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	switch {
	case strings.HasPrefix(l, "vi"):
		return "vi"
	case strings.HasPrefix(l, "ko"):
		return "ko"
	case strings.HasPrefix(l, "zh"):
		if strings.Contains(l, "hant") || strings.Contains(l, "-tw") || strings.Contains(l, "-hk") || strings.Contains(l, "-mo") {
			return "en"
		}
		return "zh"
	}
	return "en"
}
