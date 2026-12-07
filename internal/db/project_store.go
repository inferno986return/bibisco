package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

// ProjectStore manages a single project's pure-Go SQLite database (<projectId>.db).
type ProjectStore struct {
	db        *sql.DB
	dbPath    string
	dir       string
	imagesDir string
	uuid      string
}

// OpenProjectStore opens (or creates) a project SQLite database and applies all migrations.
func OpenProjectStore(projectDir, projectUUID string) (*ProjectStore, error) {
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		return nil, fmt.Errorf("create project dir: %w", err)
	}
	imagesDir := filepath.Join(projectDir, "images")
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		return nil, fmt.Errorf("create images dir: %w", err)
	}

	dbPath := filepath.Join(projectDir, projectUUID+".db")
	conn, err := OpenSQLite(dbPath)
	if err != nil {
		return nil, err
	}
	if err := RunMigrations(context.Background(), conn, migrationsFS, "migrations/project"); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &ProjectStore{
		db:        conn,
		dbPath:    dbPath,
		dir:       projectDir,
		imagesDir: imagesDir,
		uuid:      projectUUID,
	}, nil
}

func (s *ProjectStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *ProjectStore) DB() *sql.DB        { return s.db }
func (s *ProjectStore) DBPath() string     { return s.dbPath }
func (s *ProjectStore) Dir() string        { return s.dir }
func (s *ProjectStore) ImagesDir() string  { return s.imagesDir }
func (s *ProjectStore) UUID() string       { return s.uuid }

// VacuumInto writes a hot, consistent SQLite snapshot into destPath (safe in WAL mode).
func (s *ProjectStore) VacuumInto(ctx context.Context, destPath string) error {
	_ = os.Remove(destPath)
	escaped := strings.ReplaceAll(filepath.ToSlash(destPath), "'", "''")
	_, err := s.db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s';", escaped))
	return err
}

// SeedNewProject initializes project_meta and the 3 Community Edition architecture items.
func (s *ProjectStore) SeedNewProject(ctx context.Context, meta model.ProjectMeta) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if meta.CreatedAt == "" {
		meta.CreatedAt = now
	}
	if meta.UpdatedAt == "" {
		meta.UpdatedAt = now
	}
	if meta.WordCountMode == "" {
		meta.WordCountMode = textutil.WordCountMode1Word
	}
	if meta.BibisgoVersion == "" {
		meta.BibisgoVersion = "0.1.0"
	}
	if meta.Language == "" {
		meta.Language = "en-us"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO project_meta (
			id, project_uuid, name, author, language, bibisgo_version,
			word_count_mode, last_scenetime_tag, created_at, updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, meta.ProjectUUID, meta.Name, meta.Author, meta.Language, meta.BibisgoVersion,
		meta.WordCountMode, meta.LastSceneTime, meta.CreatedAt, meta.UpdatedAt)
	if err != nil {
		return err
	}

	for _, archType := range []string{"premise", "fabula", "setting"} {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO architecture (type, html, status, words, characters, updated_at)
			VALUES (?, '', 'todo', 0, 0, ?)
		`, archType, now); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetMeta reads the singleton project_meta row.
func (s *ProjectStore) GetMeta(ctx context.Context) (*model.ProjectMeta, error) {
	var m model.ProjectMeta
	err := s.db.QueryRowContext(ctx, `
		SELECT project_uuid, name, author, language, bibisgo_version,
		       word_count_mode, last_scenetime_tag, created_at, updated_at
		FROM project_meta WHERE id = 1
	`).Scan(&m.ProjectUUID, &m.Name, &m.Author, &m.Language, &m.BibisgoVersion,
		&m.WordCountMode, &m.LastSceneTime, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// TouchUpdated updates project_meta.updated_at (used to track changes for auto-backup).
func (s *ProjectStore) TouchUpdated(ctx context.Context, execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := execer.ExecContext(ctx, `UPDATE project_meta SET updated_at = ? WHERE id = 1`, now)
	return err
}

// UpsertSearchIndex replaces the FTS5 entry for a given entity/subkey.
func UpsertSearchIndex(ctx context.Context, execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, entityType string, entityID int64, subKey, title, rawHTML string) error {
	if _, err := execer.ExecContext(ctx,
		`DELETE FROM search_fts WHERE entity_type = ? AND entity_id = ? AND sub_key = ?`,
		entityType, entityID, subKey,
	); err != nil {
		return err
	}
	plain := textutil.StripHTMLToPlainText(rawHTML)
	if strings.TrimSpace(plain) == "" && strings.TrimSpace(title) == "" {
		return nil
	}
	_, err := execer.ExecContext(ctx,
		`INSERT INTO search_fts (entity_type, entity_id, sub_key, title, plain_text) VALUES (?, ?, ?, ?, ?)`,
		entityType, entityID, subKey, title, plain,
	)
	return err
}

// DeleteSearchIndex removes all FTS5 rows for an entity.
func DeleteSearchIndex(ctx context.Context, execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, entityType string, entityID int64) error {
	_, err := execer.ExecContext(ctx,
		`DELETE FROM search_fts WHERE entity_type = ? AND entity_id = ?`,
		entityType, entityID,
	)
	return err
}
