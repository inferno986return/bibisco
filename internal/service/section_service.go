package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"bibisgo/internal/db"
	"bibisgo/internal/model"
)

type SectionService struct {
	mgr *Manager
}

func NewSectionService(mgr *Manager) *SectionService {
	return &SectionService{mgr: mgr}
}

func (s *SectionService) List(ctx context.Context, includeChapters bool) ([]model.Section, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, title, subtitle, description, position, updated_at
		FROM sections
		ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sections []model.Section
	for rows.Next() {
		var sec model.Section
		if err := rows.Scan(&sec.ID, &sec.Title, &sec.Subtitle, &sec.Description, &sec.Position, &sec.UpdatedAt); err != nil {
			return nil, err
		}
		sections = append(sections, sec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if includeChapters && len(sections) > 0 {
		chapters, err := NewChapterService(s.mgr).List(ctx, false)
		if err != nil {
			return nil, err
		}
		bySec := make(map[int64][]model.Chapter)
		for _, ch := range chapters {
			if ch.SectionID != nil {
				bySec[*ch.SectionID] = append(bySec[*ch.SectionID], ch)
			}
		}
		for i := range sections {
			chs := bySec[sections[i].ID]
			sections[i].Chapters = chs
			for _, c := range chs {
				sections[i].TotalWords += c.Words
				sections[i].TotalCharacters += c.Characters
			}
		}
	}
	return sections, nil
}

func (s *SectionService) Get(ctx context.Context, id int64, includeChapters bool) (*model.Section, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var sec model.Section
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, title, subtitle, description, position, updated_at
		FROM sections WHERE id = ?
	`, id).Scan(&sec.ID, &sec.Title, &sec.Subtitle, &sec.Description, &sec.Position, &sec.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if includeChapters {
		chapters, err := NewChapterService(s.mgr).List(ctx, false)
		if err != nil {
			return nil, err
		}
		for _, ch := range chapters {
			if ch.SectionID != nil && *ch.SectionID == sec.ID {
				sec.Chapters = append(sec.Chapters, ch)
				sec.TotalWords += ch.Words
				sec.TotalCharacters += ch.Characters
			}
		}
	}
	return &sec, nil
}

func (s *SectionService) Create(ctx context.Context, title, subtitle, description string) (*model.Section, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("section title is required")
	}
	subtitle = strings.TrimSpace(subtitle)
	description = strings.TrimSpace(description)
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM sections`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO sections (title, subtitle, description, position, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`, title, subtitle, description, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = db.UpsertSearchIndex(ctx, tx, "section", id, "main", title, strings.TrimSpace(subtitle+" "+description))
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, false)
}

func (s *SectionService) Update(ctx context.Context, id int64, title, subtitle, description string) (*model.Section, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("section title is required")
	}
	subtitle = strings.TrimSpace(subtitle)
	description = strings.TrimSpace(description)
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE sections SET title = ?, subtitle = ?, description = ?, updated_at = ?
		WHERE id = ?
	`, title, subtitle, description, now, id); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "section", id, "main", title, strings.TrimSpace(subtitle+" "+description))
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, false)
}

func (s *SectionService) Delete(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_ = db.DeleteSearchIndex(ctx, tx, "section", id)
	if _, err := tx.ExecContext(ctx, `DELETE FROM sections WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "sections", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func (s *SectionService) Reorder(ctx context.Context, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE sections SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}
