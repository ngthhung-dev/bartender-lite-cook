package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	app := NewApp()
	app.SetInitialFile(findSLDPath(os.Args[1:]))

	err := wails.Run(&options.App{
		Title:       "Bartender Lite by ngthhung",
		Width:       1280,
		Height:      800,
		MinWidth:    windowMinWidth,
		MinHeight:   windowMinHeight,
		StartHidden: true,
		// The title bar is drawn by the app (TitleBar in App.svelte) so it can
		// hold the theme and language buttons next to the window controls.
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 244, G: 245, B: 247, A: 1},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "vn.ngthhung.bartenderlite",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				go app.HandleSecondInstance(data.Args)
			},
		},
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme: windows.SystemDefault,
		},
		Linux: &linux.Options{
			ProgramName:      "bartender-lite",
			Icon:             appIcon,
			WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand,
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
