package main

import (
	"context"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"bibisgo/internal/platform"
	"bibisgo/internal/service"
)

// App exposes native desktop capabilities to the WebView via Wails v2 bindings.
type App struct {
	ctx        context.Context
	mgr        *service.Manager
	stopBackup chan struct{}
}

func NewApp(mgr *service.Manager) *App {
	return &App{
		mgr:        mgr,
		stopBackup: make(chan struct{}),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.autoBackupLoop()
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.mgr.ActiveProjectID() != "" {
		props, _ := a.mgr.Global().GetAllProperties(ctx)
		if props["autoBackupOnExit"] != "false" {
			if path, err := service.NewBackupService(a.mgr).BackupIfChanged(ctx, time.Second); err == nil && path != "" {
				a.mgr.Logger().Info("auto-backup on exit completed", "path", path)
			}
		}
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	close(a.stopBackup)
	_ = a.mgr.CloseActiveProject()
	_ = a.mgr.Global().Close()
}

func (a *App) autoBackupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-a.stopBackup:
			return
		case <-ticker.C:
			if a.mgr.ActiveProjectID() == "" {
				continue
			}
			ctx := context.Background()
			freq, _ := a.mgr.Global().GetProperty(ctx, "autoBackupFrequency")
			var delta time.Duration
			switch freq {
			case "NEVER":
				continue
			case "THIRTY_MINUTES":
				delta = 30 * time.Minute
			case "ONE_HOUR":
				delta = time.Hour
			case "FOUR_HOURS":
				delta = 4 * time.Hour
			default:
				delta = 2 * time.Hour
			}
			_, _ = service.NewBackupService(a.mgr).BackupIfChanged(ctx, delta)
		}
	}
}

// SelectDirectory opens a native OS folder picker dialog.
func (a *App) SelectDirectory(defaultPath string) (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select Directory",
		DefaultDirectory: defaultPath,
		CanCreateDirectories: true,
	})
}

// SelectFile opens a native OS file picker dialog.
func (a *App) SelectFile(title, pattern, defaultPath string) (string, error) {
	var filters []runtime.FileFilter
	if strings.TrimSpace(pattern) != "" && pattern != "*" {
		filters = append(filters, runtime.FileFilter{
			DisplayName: title,
			Pattern:     pattern,
		})
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: defaultPath,
		Filters:          filters,
	})
}

// SetFullscreen switches native desktop window fullscreen state.
func (a *App) SetFullscreen(enabled bool) {
	if enabled {
		runtime.WindowFullscreen(a.ctx)
	} else {
		runtime.WindowUnfullscreen(a.ctx)
	}
}

// OpenExternal opens an external URL in the user's default browser.
func (a *App) OpenExternal(url string) {
	runtime.BrowserOpenURL(a.ctx, url)
}

// RevealInFolder opens the OS file manager highlighting the specified path.
func (a *App) RevealInFolder(targetPath string) error {
	return platform.RevealInFolder(targetPath)
}
