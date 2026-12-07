package config

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

const maxLogSizeBytes = 1024 * 1024 // 1 MB

// rotatingFileWriter is a lightweight pure-Go rotating log writer.
type rotatingFileWriter struct {
	mu      sync.Mutex
	path    string
	maxSize int64
	file    *os.File
	size    int64
}

func newRotatingFileWriter(path string, maxSize int64) (*rotatingFileWriter, error) {
	w := &rotatingFileWriter{path: path, maxSize: maxSize}
	if err := w.open(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *rotatingFileWriter) open() error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	w.file = f
	w.size = info.Size()
	return nil
}

func (w *rotatingFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.size+int64(len(p)) > w.maxSize {
		_ = w.file.Close()
		_ = os.Remove(w.path + ".1")
		_ = os.Rename(w.path, w.path+".1")
		if err := w.open(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *rotatingFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}

// InitLogger creates a structured slog.Logger writing to bibisgo.log (and stderr in debug mode).
func InitLogger(logsDir string, debug bool) (*slog.Logger, io.Closer, error) {
	logPath := filepath.Join(logsDir, "bibisgo.log")
	rw, err := newRotatingFileWriter(logPath, maxLogSizeBytes)
	if err != nil {
		return nil, nil, err
	}

	var out io.Writer = rw
	level := slog.LevelInfo
	if debug {
		out = io.MultiWriter(os.Stderr, rw)
		level = slog.LevelDebug
	}

	logger := slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: level}))
	return logger, rw, nil
}
