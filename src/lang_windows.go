//go:build windows

package main

import (
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// installerLanguage returns the language picked in the installer ("vi" or
// "en"). NSIS stores it as a Windows language id (1066 = Vietnamese). Without
// an installer choice it follows the Windows display language.
func installerLanguage() string {
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\bartender-lite`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if v, _, err := k.GetStringValue("InstallerLanguage"); err == nil && strings.TrimSpace(v) != "" {
			if strings.TrimSpace(v) == "1066" {
				return "vi"
			}
			return "en"
		}
	}
	if langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME); err == nil && len(langs) > 0 {
		if strings.HasPrefix(strings.ToLower(langs[0]), "vi") {
			return "vi"
		}
	}
	return "en"
}
