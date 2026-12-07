package service

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/platform"
	"bibisgo/internal/textutil"
)

var (
	ErrNoActiveProject = errors.New("no active project open")
	ErrNotFound        = errors.New("record not found")
)

// Manager owns application-wide state, global settings DB, and the currently active ProjectStore.
type Manager struct {
	mu      sync.RWMutex
	paths   *config.Paths
	global  *db.GlobalStore
	logger  *slog.Logger
	active  *db.ProjectStore
	wordMod string // cached word_count_mode of active project
}

func NewManager(paths *config.Paths, global *db.GlobalStore, logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	return &Manager{
		paths:  paths,
		global: global,
		logger: logger,
	}
}

func (m *Manager) Paths() *config.Paths    { return m.paths }
func (m *Manager) Global() *db.GlobalStore { return m.global }
func (m *Manager) Logger() *slog.Logger    { return m.logger }

func (m *Manager) ActiveProject() (*db.ProjectStore, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil {
		return nil, ErrNoActiveProject
	}
	return m.active, nil
}

func (m *Manager) ActiveProjectID() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active == nil {
		return ""
	}
	return m.active.UUID()
}

func (m *Manager) ActiveWordCountMode() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.wordMod == "" {
		return textutil.WordCountMode1Word
	}
	return m.wordMod
}

func (m *Manager) setActiveProject(ps *db.ProjectStore, wordMode string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil && m.active != ps {
		_ = m.active.Close()
	}
	m.active = ps
	if wordMode == "" {
		wordMode = textutil.WordCountMode1Word
	}
	m.wordMod = wordMode
}

// CloseActiveProject closes the currently active project DB (if any).
func (m *Manager) CloseActiveProject() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil
	}
	err := m.active.Close()
	m.active = nil
	m.wordMod = ""
	return err
}

// ProjectsRoot returns the normalized internal projects directory path.
func (m *Manager) ProjectsRoot(ctx context.Context) (string, error) {
	dir, err := m.global.GetProperty(ctx, "projectsDirectory")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(dir), nil
}

// ConfigureDirectories normalizes and creates the projects and backup directories.
func (m *Manager) ConfigureDirectories(ctx context.Context, projectsDir, backupDir string) error {
	projectsDir = platform.NormalizeUserPath(projectsDir)
	backupDir = platform.NormalizeUserPath(backupDir)
	if projectsDir == "" {
		return errors.New("projects directory is required")
	}
	if !strings.HasSuffix(filepath.Clean(projectsDir), config.InternalProjectsDirName) {
		projectsDir = filepath.Join(projectsDir, config.InternalProjectsDirName)
	}
	if err := os.MkdirAll(projectsDir, 0o755); err != nil {
		return err
	}
	if backupDir != "" {
		if filepath.Clean(backupDir) == filepath.Clean(projectsDir) {
			return errors.New("backup directory must differ from projects directory")
		}
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			return err
		}
	}
	return m.global.SetProperties(ctx, map[string]string{
		"projectsDirectory": projectsDir,
		"backupDirectory":   backupDir,
	})
}

// IsConfigured returns true when projectsDirectory is configured and exists on disk.
func (m *Manager) IsConfigured(ctx context.Context) bool {
	dir, err := m.ProjectsRoot(ctx)
	if err != nil || dir == "" {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}
