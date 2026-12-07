package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// RevealInFolder opens the OS file manager highlighting or displaying the target path.
func RevealInFolder(targetPath string) error {
	abs, err := filepath.Abs(targetPath)
	if err != nil {
		abs = targetPath
	}

	switch runtime.GOOS {
	case "windows":
		// explorer /select,"<path>" selects the file or directory in Windows Explorer.
		return exec.Command("explorer.exe", "/select,"+abs).Start()
	case "darwin":
		return exec.Command("open", "-R", abs).Start()
	case "linux":
		dir := abs
		if info, err := os.Stat(abs); err == nil && !info.IsDir() {
			dir = filepath.Dir(abs)
		}
		return exec.Command("xdg-open", dir).Start()
	default:
		return fmt.Errorf("reveal in folder unsupported on %s", runtime.GOOS)
	}
}
