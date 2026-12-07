package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"bibisgo/frontend"
	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/i18n"
	"bibisgo/internal/service"
	"bibisgo/internal/spellcheck"
	"bibisgo/internal/web"
)

func main() {
	paths, err := config.ResolvePaths()
	if err != nil {
		log.Fatalf("resolve app paths: %v", err)
	}

	logger, logCloser, err := config.InitLogger(paths.LogsDir, os.Getenv("BIBISGO_DEBUG") == "1")
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer logCloser.Close()

	globalStore, err := db.OpenGlobalStore(paths.GlobalDBPath)
	if err != nil {
		log.Fatalf("open global sqlite db: %v", err)
	}

	bundle, err := i18n.Load(frontend.LocalesFS, "locales")
	if err != nil {
		log.Fatalf("load embedded locales: %v", err)
	}

	// Look for .bibidic dictionary zips in user data dir, executable dir, or reference original/ dir
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	checker := spellcheck.NewChecker(
		paths.DictionariesDir,
		filepath.Join(exeDir, "dictionaries"),
		filepath.Join("original", "bibisco", "app", "dictionaries"),
	)

	mgr := service.NewManager(paths, globalStore, logger)
	webServer, err := web.NewServer(mgr, bundle, checker)
	if err != nil {
		log.Fatalf("init web server: %v", err)
	}

	app := NewApp(mgr)

	err = wails.Run(&options.App{
		Title:     config.AppName,
		Width:     1180,
		Height:    760,
		MinWidth:  980,
		MinHeight: 620,
		AssetServer: &assetserver.Options{
			Handler: webServer,
		},
		OnStartup:     app.startup,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind: []any{
			app,
		},
	})
	if err != nil {
		log.Fatalf("wails run: %v", err)
	}
}
