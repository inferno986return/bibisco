package service

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bibisgo/internal/model"
)

var slugUnsafe = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// BackupService handles hot SQLite WAL snapshots and rotating ZIP backup archives (.bibisgo).
type BackupService struct {
	mgr *Manager
}

func NewBackupService(mgr *Manager) *BackupService {
	return &BackupService{mgr: mgr}
}

func Slugify(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = slugUnsafe.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		return "project"
	}
	return s
}

// CreateBackup snapshots the active project's SQLite DB via VACUUM INTO and bundles it with images/ into a .bibisgo ZIP.
func (s *BackupService) CreateBackup(ctx context.Context, suffix string) (string, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return "", err
	}
	backupDir, err := s.mgr.Global().GetProperty(ctx, "backupDirectory")
	if err != nil || strings.TrimSpace(backupDir) == "" {
		return "", errors.New("backup directory is not configured")
	}
	maxStr, _ := s.mgr.Global().GetProperty(ctx, "maxBackupNumber")
	maxBackups, err := strconv.Atoi(maxStr)
	if err != nil {
		maxBackups = 10
	}
	if maxBackups <= 0 {
		return "", nil
	}

	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", err
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		return "", err
	}

	ts := time.Now().Format("2006_01_02_15_04_05")
	filename := fmt.Sprintf("%s_%s_%s", Slugify(meta.Name), meta.ProjectUUID, ts)
	if suffix != "" {
		filename += "_" + suffix
	}
	filename += ".bibisgo"
	destZip := filepath.Join(backupDir, filename)

	if err := s.WriteProjectArchive(ctx, destZip); err != nil {
		return "", err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err = ps.DB().ExecContext(ctx, `INSERT INTO backups (filename, created_at) VALUES (?, ?)`, filename, now)
	if err != nil {
		return destZip, err
	}

	// Prune oldest backups beyond maxBackups
	s.pruneOldest(ctx, backupDir, maxBackups)
	s.mgr.Logger().Info("backup created", "file", destZip)
	return destZip, nil
}

// WriteProjectArchive writes a consistent hot snapshot of the active project into destZipPath.
func (s *BackupService) WriteProjectArchive(ctx context.Context, destZipPath string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tmpDir, err := os.MkdirTemp(s.mgr.Paths().TempDir, "snapshot-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	snapDB := filepath.Join(tmpDir, ps.UUID()+".db")
	if err := ps.VacuumInto(ctx, snapDB); err != nil {
		return fmt.Errorf("sqlite snapshot: %w", err)
	}

	outFile, err := os.Create(destZipPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	zw := zip.NewWriter(outFile)
	if err := addFileToZip(zw, snapDB, ps.UUID()+"/"+ps.UUID()+".db"); err != nil {
		_ = zw.Close()
		return err
	}

	// Add images/ directory entries
	entries, err := os.ReadDir(ps.ImagesDir())
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			src := filepath.Join(ps.ImagesDir(), e.Name())
			rel := ps.UUID() + "/images/" + e.Name()
			if err := addFileToZip(zw, src, rel); err != nil {
				_ = zw.Close()
				return err
			}
		}
	}

	return zw.Close()
}

// BackupIfChanged triggers an automatic backup if the active project has been modified since its last backup.
func (s *BackupService) BackupIfChanged(ctx context.Context, minDelta time.Duration) (string, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return "", nil
	}
	backupDir, _ := s.mgr.Global().GetProperty(ctx, "backupDirectory")
	if strings.TrimSpace(backupDir) == "" {
		return "", nil
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		return "", err
	}
	updatedAt, err := time.Parse(time.RFC3339, meta.UpdatedAt)
	if err != nil {
		return s.CreateBackup(ctx, "")
	}

	var lastBackupStr string
	err = ps.DB().QueryRowContext(ctx, `SELECT created_at FROM backups ORDER BY id DESC LIMIT 1`).Scan(&lastBackupStr)
	if err == nil && lastBackupStr != "" {
		if lastBackup, perr := time.Parse(time.RFC3339, lastBackupStr); perr == nil {
			if !updatedAt.After(lastBackup) {
				return "", nil
			}
			if minDelta > 0 && time.Since(lastBackup) < minDelta {
				return "", nil
			}
		}
	}
	return s.CreateBackup(ctx, "")
}

func (s *BackupService) ListBackups(ctx context.Context) ([]model.BackupRecord, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `SELECT id, filename, created_at FROM backups ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.BackupRecord
	for rows.Next() {
		var r model.BackupRecord
		if err := rows.Scan(&r.ID, &r.Filename, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *BackupService) pruneOldest(ctx context.Context, backupDir string, maxBackups int) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return
	}
	rows, err := ps.DB().QueryContext(ctx, `SELECT id, filename FROM backups ORDER BY id ASC`)
	if err != nil {
		return
	}
	var all []model.BackupRecord
	for rows.Next() {
		var r model.BackupRecord
		if err := rows.Scan(&r.ID, &r.Filename); err == nil {
			all = append(all, r)
		}
	}
	rows.Close()

	excess := len(all) - maxBackups
	for i := 0; i < excess; i++ {
		fname := filepath.Base(all[i].Filename)
		if fname != "" && fname != "." && fname != ".." {
			_ = os.Remove(filepath.Join(backupDir, fname))
		}
		_, _ = ps.DB().ExecContext(ctx, `DELETE FROM backups WHERE id = ?`, all[i].ID)
	}
}

func addFileToZip(zw *zip.Writer, srcPath, zipPath string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = zipPath
	hdr.Method = zip.Deflate

	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}
