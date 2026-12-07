//go:build !windows

package main

import "os"

// installerLanguage follows the system locale outside Windows.
func installerLanguage() string {
	for _, v := range []string{os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")} {
		if v != "" {
			return langFromLocale(v)
		}
	}
	return "en"
}
