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

type FoodService struct {
	mgr *Manager
}

func NewFoodService(mgr *Manager) *FoodService {
	return &FoodService{mgr: mgr}
}

type FoodInput struct {
	Name              string
	Category          string
	Origin            string
	SensoryNotes      string
	StorySignificance string
	RecipeNotes       string
	HTML              string
	Status            string
}

func (s *FoodService) List(ctx context.Context) ([]model.Food, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, name, category, origin, sensory_notes, story_significance, recipe_notes,
		       description, position, status, words, characters, updated_at
		FROM foods
		ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Food
	for rows.Next() {
		var f model.Food
		if err := rows.Scan(
			&f.ID, &f.Name, &f.Category, &f.Origin, &f.SensoryNotes, &f.StorySignificance, &f.RecipeNotes,
			&f.Description, &f.Position, &f.Status, &f.Words, &f.Characters, &f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *FoodService) Get(ctx context.Context, id int64) (*model.Food, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var f model.Food
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, name, category, origin, sensory_notes, story_significance, recipe_notes,
		       description, position, status, words, characters, updated_at
		FROM foods WHERE id = ?
	`, id).Scan(
		&f.ID, &f.Name, &f.Category, &f.Origin, &f.SensoryNotes, &f.StorySignificance, &f.RecipeNotes,
		&f.Description, &f.Position, &f.Status, &f.Words, &f.Characters, &f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *FoodService) Create(ctx context.Context, name, category, origin string) (*model.Food, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("food name is required")
	}
	category = strings.TrimSpace(category)
	origin = strings.TrimSpace(origin)
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM foods`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO foods (
			name, category, origin, sensory_notes, story_significance, recipe_notes,
			description, position, status, words, characters, updated_at
		) VALUES (?, ?, ?, '', '', '', '', ?, 'todo', 0, 0, ?)
	`, name, category, origin, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = db.UpsertSearchIndex(ctx, tx, "food", id, "description", name, strings.Join([]string{category, origin}, " "))
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *FoodService) Update(ctx context.Context, id int64, in FoodInput) (*model.Food, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return nil, errors.New("food name is required")
	}
	if in.Status == "" {
		in.Status = model.StatusTodo
	}
	clean := textutil.SanitizeHTML(in.HTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		UPDATE foods
		SET name = ?, category = ?, origin = ?, sensory_notes = ?, story_significance = ?,
		    recipe_notes = ?, description = ?, status = ?, words = ?, characters = ?, updated_at = ?
		WHERE id = ?
	`, in.Name, strings.TrimSpace(in.Category), strings.TrimSpace(in.Origin),
		strings.TrimSpace(in.SensoryNotes), strings.TrimSpace(in.StorySignificance),
		strings.TrimSpace(in.RecipeNotes), clean, in.Status, counts.Words, counts.Characters, now, id)
	if err != nil {
		return nil, err
	}
	combined := strings.Join([]string{
		clean, in.Category, in.Origin, in.SensoryNotes, in.StorySignificance, in.RecipeNotes,
	}, " ")
	_ = db.UpsertSearchIndex(ctx, tx, "food", id, "description", in.Name, combined)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *FoodService) Delete(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_ = db.DeleteSearchIndex(ctx, tx, "food", id)
	if _, err := tx.ExecContext(ctx, `DELETE FROM foods WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "foods", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func (s *FoodService) Reorder(ctx context.Context, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE foods SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}
