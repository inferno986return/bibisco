package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"time"

	"bibisgo/internal/config"
)

//go:embed migrations/global/*.sql migrations/project/*.sql
var migrationsFS embed.FS

// ProjectEntry represents a registered project in bibisgo.db.
type ProjectEntry struct {
	ID         string
	Name       string
	Path       string
	LastOpened string
}

// GlobalStore wraps bibisgo.db for application preferences and the project registry.
type GlobalStore struct {
	db *sql.DB
}

func OpenGlobalStore(dbPath string) (*GlobalStore, error) {
	conn, err := OpenSQLite(dbPath)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := RunMigrations(ctx, conn, migrationsFS, "migrations/global"); err != nil {
		_ = conn.Close()
		return nil, err
	}
	s := &GlobalStore{db: conn}
	if err := s.EnsureDefaults(ctx, config.DefaultProperties()); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

func (s *GlobalStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *GlobalStore) DB() *sql.DB {
	return s.db
}

func (s *GlobalStore) EnsureDefaults(ctx context.Context, defaults map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO properties (name, value, updated_at) VALUES (?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for k, v := range defaults {
		if _, err := stmt.ExecContext(ctx, k, v, now); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *GlobalStore) GetProperty(ctx context.Context, name string) (string, error) {
	var val string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM properties WHERE name = ?`, name).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return val, err
}

func (s *GlobalStore) SetProperty(ctx context.Context, name, value string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO properties (name, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`, name, value, now)
	return err
}

func (s *GlobalStore) SetProperties(ctx context.Context, props map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO properties (name, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for k, v := range props {
		if _, err := stmt.ExecContext(ctx, k, v, now); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *GlobalStore) GetAllProperties(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, value FROM properties`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		res[k] = v
	}
	return res, rows.Err()
}

func (s *GlobalStore) ListProjects(ctx context.Context) ([]ProjectEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, path, last_opened
		FROM projects
		ORDER BY CASE WHEN last_opened = '' THEN 1 ELSE 0 END, last_opened DESC, LOWER(name) ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProjectEntry
	for rows.Next() {
		var p ProjectEntry
		if err := rows.Scan(&p.ID, &p.Name, &p.Path, &p.LastOpened); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *GlobalStore) UpsertProject(ctx context.Context, p ProjectEntry) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO projects (id, name, path, last_opened) VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name = excluded.name, path = excluded.path
	`, p.ID, p.Name, p.Path, p.LastOpened)
	return err
}

func (s *GlobalStore) TouchProjectOpened(ctx context.Context, id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `UPDATE projects SET last_opened = ? WHERE id = ?`, now, id)
	return err
}

func (s *GlobalStore) UpdateProjectName(ctx context.Context, id, name string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE projects SET name = ? WHERE id = ?`, name, id)
	return err
}

func (s *GlobalStore) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	return err
}

func (s *GlobalStore) GetProject(ctx context.Context, id string) (*ProjectEntry, error) {
	var p ProjectEntry
	err := s.db.QueryRowContext(ctx, `SELECT id, name, path, last_opened FROM projects WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Path, &p.LastOpened)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get project %s: %w", id, err)
	}
	return &p, nil
}
