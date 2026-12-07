package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	"bibisgo/frontend"
	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/i18n"
	"bibisgo/internal/service"
	"bibisgo/internal/spellcheck"
	"bibisgo/internal/web"
)

// Standalone pure-Go HTTP server runner for testing/using Bibis-go in a browser without GTK/WebKit.
func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "listen address")
	flag.Parse()

	paths, err := config.ResolvePaths()
	if err != nil {
		log.Fatalf("resolve paths: %v", err)
	}
	logger, closer, err := config.InitLogger(paths.LogsDir, true)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer closer.Close()

	gs, err := db.OpenGlobalStore(paths.GlobalDBPath)
	if err != nil {
		log.Fatalf("open global db: %v", err)
	}
	defer gs.Close()

	bundle, err := i18n.Load(frontend.LocalesFS, "locales")
	if err != nil {
		log.Fatalf("load locales: %v", err)
	}

	checker := spellcheck.NewChecker(
		paths.DictionariesDir,
		filepath.Join("original", "bibisco", "app", "dictionaries"),
	)
	mgr := service.NewManager(paths, gs, logger)
	defer mgr.CloseActiveProject()

	srv, err := web.NewServer(mgr, bundle, checker)
	if err != nil {
		log.Fatalf("init web server: %v", err)
	}

	fmt.Printf("Bibis-go pure-Go server listening on http://%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv))
}
