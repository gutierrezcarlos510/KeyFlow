//go:build windows

package main

import (
	"embed"
	"flag"
	"log"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/local/keyflow/internal/app"
	"github.com/local/keyflow/internal/config"
	"github.com/local/keyflow/internal/storage"
	"github.com/local/keyflow/internal/win32"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	portable := flag.Bool("portable", false, "Almacenar la base de datos junto al ejecutable en lugar de %APPDATA%")
	minimized := flag.Bool("minimized", false, "Iniciar oculto en la bandeja del sistema")
	flag.Parse()

	mutexH, showMsgID, alreadyRunning, err := win32.AcquireSingleInstance(
		"Local\\KeyFlow_SingleInstance_Mutex",
		"KeyFlow_ShowManager_Msg",
	)
	if err != nil {
		log.Fatalf("single instance check failed: %v", err)
	}
	if alreadyRunning {
		return
	}

	dataDir, err := config.ResolveDataDir(*portable)
	if err != nil {
		log.Fatalf("resolve data dir: %v", err)
	}

	store, err := storage.Open(filepath.Join(dataDir, "keyflow.db"))
	if err != nil {
		log.Fatalf("open storage: %v", err)
	}

	application, err := app.New(dataDir, *portable, *minimized, mutexH, showMsgID, store)
	if err != nil {
		_ = store.Close()
		log.Fatalf("init app: %v", err)
	}

	err = wails.Run(&options.App{
		Title:             "KeyFlow",
		Width:             1120,
		Height:            740,
		MinWidth:          900,
		MinHeight:         600,
		HideWindowOnClose: true,
		StartHidden:       *minimized,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 23, B: 42, A: 1},
		OnStartup:        application.Startup,
		OnShutdown:       application.Shutdown,
		Bind: []interface{}{
			application,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.SystemDefault,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
