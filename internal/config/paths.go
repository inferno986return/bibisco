package config

import (
	"os"
	"path/filepath"
)

const (
	AppName                 = "Bibis-go"
	AppVersion              = "0.1.0"
	InternalProjectsDirName = "_internal_bibisgo_projects_db_"
)

// Paths holds canonical filesystem paths for the application.
type Paths struct {
	UserDataDir     string
	GlobalDBPath    string
	LogsDir         string
	TempDir         string
	DictionariesDir string
	DocumentsDir    string
}

// ResolvePaths determines OS-appropriate application data directories and creates them if needed.
func ResolvePaths() (*Paths, error) {
	userDataDir := os.Getenv("BIBISGO_DATA_DIR")
	if userDataDir == "" {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			home, herr := os.UserHomeDir()
			if herr != nil {
				return nil, err
			}
			cfgDir = filepath.Join(home, ".config")
		}
		userDataDir = filepath.Join(cfgDir, "bibisgo")
	}

	home, _ := os.UserHomeDir()
	docsDir := ""
	if home != "" {
		candidate := filepath.Join(home, "Documents")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			docsDir = candidate
		} else {
			docsDir = home
		}
	}

	p := &Paths{
		UserDataDir:     userDataDir,
		GlobalDBPath:    filepath.Join(userDataDir, "bibisgo.db"),
		LogsDir:         filepath.Join(userDataDir, "logs"),
		TempDir:         filepath.Join(userDataDir, "temp"),
		DictionariesDir: filepath.Join(userDataDir, "dictionaries"),
		DocumentsDir:    docsDir,
	}

	for _, dir := range []string{p.UserDataDir, p.LogsDir, p.TempDir, p.DictionariesDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	return p, nil
}
