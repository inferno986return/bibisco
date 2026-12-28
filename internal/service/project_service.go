package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

// ProjectService handles project creation, opening, syncing, deletion, and summary queries.
type ProjectService struct {
	mgr *Manager
}

func NewProjectService(mgr *Manager) *ProjectService {
	return &ProjectService{mgr: mgr}
}

func (s *ProjectService) ListProjects(ctx context.Context) ([]db.ProjectEntry, error) {
	return s.mgr.Global().ListProjects(ctx)
}

// SyncDirectory reconciles the filesystem projectsDirectory with bibisgo.db's projects table.
func (s *ProjectService) SyncDirectory(ctx context.Context) error {
	root, err := s.mgr.ProjectsRoot(ctx)
	if err != nil || root == "" {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	found := make(map[string]bool)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		if id == "backup" || id == "backup.1" {
			continue
		}
		dbFile := filepath.Join(root, id, id+".db")
		if _, err := os.Stat(dbFile); err != nil {
			continue
		}
		ps, err := db.OpenProjectStore(filepath.Join(root, id), id)
		if err != nil {
			s.mgr.Logger().Warn("skip unreadable project db during sync", "id", id, "err", err)
			continue
		}
		meta, err := ps.GetMeta(ctx)
		_ = ps.Close()
		if err != nil || meta.ProjectUUID != id {
			continue
		}
		found[id] = true
		_ = s.mgr.Global().UpsertProject(ctx, db.ProjectEntry{
			ID:   id,
			Name: meta.Name,
			Path: id,
		})
	}

	existing, err := s.mgr.Global().ListProjects(ctx)
	if err != nil {
		return err
	}
	for _, p := range existing {
		if !found[p.ID] {
			_ = s.mgr.Global().DeleteProject(ctx, p.ID)
		}
	}
	return nil
}

// Create creates a brand-new SQLite project, registers it globally, and opens it as active.
func (s *ProjectService) Create(ctx context.Context, name, author, language string) (*model.ProjectMeta, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("project title is required")
	}
	if language == "" {
		language = "en-us"
	}
	root, err := s.mgr.ProjectsRoot(ctx)
	if err != nil || root == "" {
		return nil, errors.New("projects directory is not configured")
	}

	projectID := uuid.NewString()
	projectDir := filepath.Join(root, projectID)

	ps, err := db.OpenProjectStore(projectDir, projectID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	meta := model.ProjectMeta{
		ProjectUUID:    projectID,
		Name:           name,
		Author:         strings.TrimSpace(author),
		Language:       language,
		BibisgoVersion: config.AppVersion,
		WordCountMode:  textutil.WordCountMode1Word,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := ps.SeedNewProject(ctx, meta); err != nil {
		_ = ps.Close()
		_ = os.RemoveAll(projectDir)
		return nil, err
	}

	if err := s.mgr.Global().UpsertProject(ctx, db.ProjectEntry{
		ID:         projectID,
		Name:       name,
		Path:       projectID,
		LastOpened: now,
	}); err != nil {
		_ = ps.Close()
		return nil, err
	}

	s.mgr.setActiveProject(ps, meta.WordCountMode)
	s.mgr.Logger().Info("created project", "id", projectID, "name", name)
	return &meta, nil
}

// Open opens an existing project by UUID and sets it as the active project.
func (s *ProjectService) Open(ctx context.Context, projectID string) (*model.ProjectMeta, error) {
	if err := validateProjectID(projectID); err != nil {
		return nil, err
	}
	root, err := s.mgr.ProjectsRoot(ctx)
	if err != nil || root == "" {
		return nil, errors.New("projects directory is not configured")
	}
	projectDir := filepath.Join(root, projectID)
	dbFile := filepath.Join(projectDir, projectID+".db")
	if _, err := os.Stat(dbFile); err != nil {
		return nil, fmt.Errorf("project %s not found: %w", projectID, err)
	}

	ps, err := db.OpenProjectStore(projectDir, projectID)
	if err != nil {
		return nil, err
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		_ = ps.Close()
		return nil, err
	}

	s.mgr.setActiveProject(ps, meta.WordCountMode)
	_ = s.mgr.Global().UpsertProject(ctx, db.ProjectEntry{
		ID:   projectID,
		Name: meta.Name,
		Path: projectID,
	})
	_ = s.mgr.Global().TouchProjectOpened(ctx, projectID)
	s.mgr.Logger().Info("opened project", "id", projectID, "name", meta.Name)
	return meta, nil
}

// Delete deletes a project from both bibisgo.db and disk.
func (s *ProjectService) Delete(ctx context.Context, projectID string) error {
	if err := validateProjectID(projectID); err != nil {
		return err
	}
	if s.mgr.ActiveProjectID() == projectID {
		_ = s.mgr.CloseActiveProject()
	}
	root, err := s.mgr.ProjectsRoot(ctx)
	if err != nil {
		return err
	}
	if root != "" {
		cleanRoot := filepath.Clean(root)
		targetDir := filepath.Join(cleanRoot, projectID)
		if filepath.Dir(targetDir) != cleanRoot {
			return fmt.Errorf("invalid project id %q", projectID)
		}
		if err := os.RemoveAll(targetDir); err != nil {
			return err
		}
	}
	return s.mgr.Global().DeleteProject(ctx, projectID)
}

func validateProjectID(projectID string) error {
	if projectID == "" || projectID == "." || projectID == ".." ||
		strings.ContainsAny(projectID, `/\`) || filepath.Base(projectID) != projectID {
		return fmt.Errorf("invalid project id %q", projectID)
	}
	return nil
}

func (s *ProjectService) UpdateMeta(ctx context.Context, name, author, language string) (*model.ProjectMeta, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("project name cannot be empty")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = ps.DB().ExecContext(ctx, `
		UPDATE project_meta
		SET name = ?, author = ?, language = CASE WHEN ? != '' THEN ? ELSE language END, updated_at = ?
		WHERE id = 1
	`, name, strings.TrimSpace(author), language, language, now)
	if err != nil {
		return nil, err
	}
	_ = s.mgr.Global().UpdateProjectName(ctx, ps.UUID(), name)
	return ps.GetMeta(ctx)
}

func (s *ProjectService) GetSummary(ctx context.Context) (*model.ProjectSummary, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		return nil, err
	}
	sum := &model.ProjectSummary{Meta: *meta}
	q := ps.DB()
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM sections`).Scan(&sum.SectionsCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(words),0), COALESCE(SUM(characters),0) FROM chapters`).
		Scan(&sum.ChaptersCount, &sum.TotalWords, &sum.TotalCharacters)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM scenes`).Scan(&sum.ScenesCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM main_characters`).Scan(&sum.MainCharactersCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM secondary_characters`).Scan(&sum.SecondaryCharsCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations`).Scan(&sum.LocationsCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM foods`).Scan(&sum.FoodsCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM strands`).Scan(&sum.StrandsCount)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM architecture WHERE status = 'done'`).Scan(&sum.ArchitectureComplete)
	return sum, nil
}

// GetProjectDictionary returns all custom spellcheck words for the active project.
func (s *ProjectService) GetProjectDictionary(ctx context.Context) ([]string, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `SELECT word FROM project_dictionary ORDER BY LOWER(word) ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var words []string
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			return nil, err
		}
		words = append(words, w)
	}
	return words, rows.Err()
}

// AddProjectDictionaryWord adds a custom word to the active project's SQLite dictionary.
func (s *ProjectService) AddProjectDictionaryWord(ctx context.Context, word string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	word = strings.TrimSpace(word)
	if word == "" {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = ps.DB().ExecContext(ctx, `INSERT OR IGNORE INTO project_dictionary (word, created_at) VALUES (?, ?)`, word, now)
	return err
}

// RemoveProjectDictionaryWord removes a custom word from the active project's dictionary.
func (s *ProjectService) RemoveProjectDictionaryWord(ctx context.Context, word string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	_, err = ps.DB().ExecContext(ctx, `DELETE FROM project_dictionary WHERE word = ?`, strings.TrimSpace(word))
	return err
}

// ScanNullInt64 converts a sql.NullInt64 into *int64.
func scanNullInt64(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}
