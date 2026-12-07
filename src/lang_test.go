package main

import "testing"

func TestLangFromLocale(t *testing.T) {
	cases := map[string]string{
		"vi-VN":       "vi",
		"zh-CN":       "zh",
		"zh_CN.UTF-8": "zh",
		"zh-Hans-SG":  "zh",
		"zh-TW":       "en",
		"zh-Hant-HK":  "en",
		"ko-KR":       "ko",
		"en-US":       "en",
		"C.UTF-8":     "en",
	}
	for in, want := range cases {
		if got := langFromLocale(in); got != want {
			t.Errorf("langFromLocale(%q) = %q, want %q", in, got, want)
		}
	}
}
