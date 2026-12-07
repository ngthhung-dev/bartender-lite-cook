package main

import (
	"context"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Window limits in screen-independent pixels. The minimum fits a 1366×768
// laptop at 125 % scaling (about 1093×614 usable) with the taskbar shown.
const (
	windowMinWidth  = 960
	windowMinHeight = 560
	windowMaxWidth  = 1680
	windowMaxHeight = 1050
)

// domReady sizes the hidden window to the screen it opens on, centres it and
// shows it, so the first frame already has the right size.
func (a *App) domReady(ctx context.Context) {
	fitWindowToScreen(ctx)
	wailsruntime.WindowShow(ctx)
}

func fitWindowToScreen(ctx context.Context) {
	screens, err := wailsruntime.ScreenGetAll(ctx)
	if err != nil || len(screens) == 0 {
		wailsruntime.WindowCenter(ctx)
		return
	}
	screen := screens[0]
	for _, s := range screens {
		if s.IsPrimary {
			screen = s
		}
	}
	for _, s := range screens {
		if s.IsCurrent {
			screen = s
			break
		}
	}
	sw, sh := screen.Size.Width, screen.Size.Height
	if sw <= 0 || sh <= 0 {
		sw, sh = screen.Width, screen.Height
	}
	if sw <= 0 || sh <= 0 {
		wailsruntime.WindowCenter(ctx)
		return
	}
	// Small screens (laptops): use the whole screen.
	if sw < 1440 || sh < 860 {
		wailsruntime.WindowMaximise(ctx)
		return
	}
	w := clampInt(sw*88/100, windowMinWidth, windowMaxWidth)
	h := clampInt(sh*85/100, windowMinHeight, windowMaxHeight)
	wailsruntime.WindowSetSize(ctx, w, h)
	wailsruntime.WindowCenter(ctx)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SetTheme matches the native window frame to the app theme
// ("light", "dark" or "system").
func (a *App) SetTheme(mode string) {
	if a.ctx == nil {
		return
	}
	switch mode {
	case "dark":
		wailsruntime.WindowSetDarkTheme(a.ctx)
	case "light":
		wailsruntime.WindowSetLightTheme(a.ctx)
	default:
		wailsruntime.WindowSetSystemDefaultTheme(a.ctx)
	}
}
