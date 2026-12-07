package platform

import (
	"path/filepath"
	"runtime"
	"strings"
)

// NormalizeUserPath cleans a user-supplied filesystem path.
// It strips surrounding quotes (e.g. Windows Explorer "Copy as path") and, when running
// on Linux/WSL, translates Windows drive paths like `C:\Users\alice\file` (or mixed slashes)
// to `/mnt/c/Users/alice/file`.
func NormalizeUserPath(raw string) string {
	return normalizeUserPathForOS(raw, runtime.GOOS)
}

func normalizeUserPathForOS(raw, goos string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	if s == "" {
		return ""
	}

	if goos == "linux" {
		// Handle \\wsl$\Distro\path or \\wsl.localhost\Distro\path
		lower := strings.ToLower(s)
		if strings.HasPrefix(lower, `\\wsl$\`) || strings.HasPrefix(lower, `\\wsl.localhost\`) {
			rest := strings.ReplaceAll(s[2:], `\`, `/`)
			parts := strings.SplitN(rest, "/", 3)
			if len(parts) == 3 {
				return filepath.Clean("/" + parts[2])
			}
		}

		// Handle C:\Users\... or C:/Users/... (including mixed slashes like C:\a\b/c.scriv)
		if len(s) >= 2 && isASCIIAlpha(s[0]) && s[1] == ':' && (len(s) == 2 || s[2] == '\\' || s[2] == '/') {
			drive := strings.ToLower(s[:1])
			rest := strings.ReplaceAll(s[2:], `\`, `/`)
			rest = strings.TrimLeft(rest, "/")
			if rest == "" {
				return "/mnt/" + drive
			}
			return filepath.Clean("/mnt/" + drive + "/" + rest)
		}
	}

	return filepath.Clean(s)
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
