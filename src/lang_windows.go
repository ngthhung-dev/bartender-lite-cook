//go:build windows

package main

import (
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// installerLangIDs maps the Windows language id NSIS stores for the
// installer language to the app's language code.
var installerLangIDs = map[string]string{
	"1066": "vi", // Vietnamese
	"2052": "zh", // Simplified Chinese
	"1042": "ko", // Korean
	"1033": "en", // English
}

// installerLanguage returns the language picked in the installer ("en",
// "vi", "zh" or "ko"). Without an installer choice it follows the Windows
// display language.
func installerLanguage() string {
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\bartender-lite`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if v, _, err := k.GetStringValue("InstallerLanguage"); err == nil && strings.TrimSpace(v) != "" {
			if lang, ok := installerLangIDs[strings.TrimSpace(v)]; ok {
				return lang
			}
			return "en"
		}
	}
	if langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME); err == nil && len(langs) > 0 {
		return langFromLocale(langs[0])
	}
	return "en"
}
