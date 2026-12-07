package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

type StrandService struct {
	mgr *Manager
}

func NewStrandService(mgr *Manager) *StrandService {
	return &StrandService{mgr: mgr}
}

func (s *StrandService) List(ctx context.Context) ([]model.Strand, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, name, description, position, status, words, characters, updated_at
		FROM strands ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Strand
	for rows.Next() {
		var st model.Strand
		if err := rows.Scan(&st.ID, &st.Name, &st.Description, &st.Position, &st.Status, &st.Words, &st.Characters, &st.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *StrandService) Get(ctx context.Context, id int64) (*model.Strand, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var st model.Strand
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, name, description, position, status, words, characters, updated_at
		FROM strands WHERE id = ?
	`, id).Scan(&st.ID, &st.Name, &st.Description, &st.Position, &st.Status, &st.Words, &st.Characters, &st.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *StrandService) Create(ctx context.Context, name string) (*model.Strand, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("strand name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM strands`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO strands (name, description, position, status, words, characters, updated_at)
		VALUES (?, '', ?, 'todo', 0, 0, ?)
	`, name, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = db.UpsertSearchIndex(ctx, tx, "strand", id, "description", name, "")
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &model.Strand{
		ID:        id,
		Name:      name,
		Position:  maxPos + 1,
		Status:    model.StatusTodo,
		UpdatedAt: now,
	}, nil
}

func (s *StrandService) Update(ctx context.Context, id int64, name, rawHTML, status string) (*model.Strand, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("strand name is required")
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

	_, err = tx.ExecContext(ctx, `
		UPDATE strands
		SET name = ?, description = ?, status = ?, words = ?, characters = ?, updated_at = ?
		WHERE id = ?
	`, name, clean, status, counts.Words, counts.Characters, now, id)
	if err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "strand", id, "description", name, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *StrandService) Delete(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM strands WHERE id = ?`, id); err != nil {
		return err
	}
	_ = db.DeleteSearchIndex(ctx, tx, "strand", id)
	if err := resequencePositionsTx(ctx, tx, "strands", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func (s *StrandService) Reorder(ctx context.Context, orderedIDs []int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE strands SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}
