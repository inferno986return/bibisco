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

type LocationService struct {
	mgr *Manager
}

func NewLocationService(mgr *Manager) *LocationService {
	return &LocationService{mgr: mgr}
}

func (s *LocationService) List(ctx context.Context) ([]model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, location, nation, state, city, description, profile_image, position, status, words, characters, updated_at
		FROM locations ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Location
	for rows.Next() {
		var l model.Location
		if err := rows.Scan(&l.ID, &l.Location, &l.Nation, &l.State, &l.City, &l.Description, &l.ProfileImage, &l.Position, &l.Status, &l.Words, &l.Characters, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *LocationService) Get(ctx context.Context, id int64) (*model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var l model.Location
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, location, nation, state, city, description, profile_image, position, status, words, characters, updated_at
		FROM locations WHERE id = ?
	`, id).Scan(&l.ID, &l.Location, &l.Nation, &l.State, &l.City, &l.Description, &l.ProfileImage, &l.Position, &l.Status, &l.Words, &l.Characters, &l.UpdatedAt)
	if err != nil {
		return nil, err
	}
	l.Images, _ = NewImageService(s.mgr).ListImages(ctx, "location", id)
	return &l, nil
}

func (s *LocationService) Create(ctx context.Context, location, nation, state, city string) (*model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	location = strings.TrimSpace(location)
	if location == "" {
		return nil, errors.New("location name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM locations`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO locations (location, nation, state, city, description, position, status, words, characters, updated_at)
		VALUES (?, ?, ?, ?, '', ?, 'todo', 0, 0, ?)
	`, location, strings.TrimSpace(nation), strings.TrimSpace(state), strings.TrimSpace(city), maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = db.UpsertSearchIndex(ctx, tx, "location", id, "description", location, "")
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *LocationService) Update(ctx context.Context, id int64, location, nation, state, city, rawHTML, status string) (*model.Location, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	location = strings.TrimSpace(location)
	if location == "" {
		return nil, errors.New("location name is required")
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
		UPDATE locations
		SET location = ?, nation = ?, state = ?, city = ?, description = ?, status = ?, words = ?, characters = ?, updated_at = ?
		WHERE id = ?
	`, location, strings.TrimSpace(nation), strings.TrimSpace(state), strings.TrimSpace(city),
		clean, status, counts.Words, counts.Characters, now, id)
	if err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "location", id, "description", location, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *LocationService) Delete(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	imgs, _ := NewImageService(s.mgr).ListImages(ctx, "location", id)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `DELETE FROM entity_images WHERE entity_type = 'location' AND entity_id = ?`, id)
	_ = db.DeleteSearchIndex(ctx, tx, "location", id)
	if _, err := tx.ExecContext(ctx, `DELETE FROM locations WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "locations", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return err
	}

	imgSvc := NewImageService(s.mgr)
	for _, img := range imgs {
		_ = imgSvc.DeleteImage(ctx, "location", id, img.Filename)
	}
	return nil
}

func (s *LocationService) Reorder(ctx context.Context, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE locations SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

// DistinctGeoValues returns sorted unique nations, states, and cities for form autocomplete.
func (s *LocationService) DistinctGeoValues(ctx context.Context) (nations, states, cities []string, err error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, nil, nil, err
	}
	fetch := func(col string) ([]string, error) {
		rows, err := ps.DB().QueryContext(ctx, "SELECT DISTINCT "+col+" FROM locations WHERE "+col+" != '' ORDER BY LOWER("+col+") ASC")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var res []string
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				return nil, err
			}
			res = append(res, v)
		}
		return res, rows.Err()
	}
	if nations, err = fetch("nation"); err != nil {
		return
	}
	if states, err = fetch("state"); err != nil {
		return
	}
	cities, err = fetch("city")
	return
}
