package service

import (
	"context"
	"fmt"
	"time"

	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

type ArchitectureService struct {
	mgr *Manager
}

func NewArchitectureService(mgr *Manager) *ArchitectureService {
	return &ArchitectureService{mgr: mgr}
}

func (s *ArchitectureService) List(ctx context.Context) ([]model.ArchitectureItem, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT type, html, status, words, characters, updated_at
		FROM architecture
		ORDER BY CASE type WHEN 'premise' THEN 1 WHEN 'fabula' THEN 2 WHEN 'setting' THEN 3 ELSE 4 END
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ArchitectureItem
	for rows.Next() {
		var it model.ArchitectureItem
		if err := rows.Scan(&it.Type, &it.HTML, &it.Status, &it.Words, &it.Characters, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *ArchitectureService) Get(ctx context.Context, archType string) (*model.ArchitectureItem, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var it model.ArchitectureItem
	err = ps.DB().QueryRowContext(ctx, `
		SELECT type, html, status, words, characters, updated_at
		FROM architecture WHERE type = ?
	`, archType).Scan(&it.Type, &it.HTML, &it.Status, &it.Words, &it.Characters, &it.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func (s *ArchitectureService) Save(ctx context.Context, archType, rawHTML, status string) (*model.ArchitectureItem, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	if status == "" {
		status = model.StatusTodo
	}
	clean := textutil.SanitizeHTML(rawHTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE architecture
		SET html = ?, status = ?, words = ?, characters = ?, updated_at = ?
		WHERE type = ?
	`, clean, status, counts.Words, counts.Characters, now, archType)
	if err != nil {
		return nil, err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, fmt.Errorf("architecture item %q: %w", archType, ErrNotFound)
	}
	if err := db.UpsertSearchIndex(ctx, tx, "architecture", 0, archType, archType, clean); err != nil {
		return nil, err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &model.ArchitectureItem{
		Type:       archType,
		HTML:       clean,
		Status:     status,
		Words:      counts.Words,
		Characters: counts.Characters,
		UpdatedAt:  now,
	}, nil
}
