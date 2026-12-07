package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/textutil"
)

type ChapterService struct {
	mgr *Manager
}

func NewChapterService(mgr *Manager) *ChapterService {
	return &ChapterService{mgr: mgr}
}

func (s *ChapterService) List(ctx context.Context, includeScenes bool) ([]model.Chapter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, title, position, status, words, characters,
		       reason_html, reason_status, reason_words, reason_characters, reason_updated_at,
		       notes_html, notes_words, notes_characters, notes_updated_at, updated_at
		FROM chapters
		ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chapters []model.Chapter
	for rows.Next() {
		var c model.Chapter
		if err := rows.Scan(
			&c.ID, &c.Title, &c.Position, &c.Status, &c.Words, &c.Characters,
			&c.ReasonHTML, &c.ReasonStatus, &c.ReasonWords, &c.ReasonCharacters, &c.ReasonUpdatedAt,
			&c.NotesHTML, &c.NotesWords, &c.NotesCharacters, &c.NotesUpdatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		chapters = append(chapters, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if includeScenes {
		sceneSvc := NewSceneService(s.mgr)
		for i := range chapters {
			scenes, err := sceneSvc.ListByChapter(ctx, chapters[i].ID)
			if err != nil {
				return nil, err
			}
			chapters[i].Scenes = scenes
		}
	}
	return chapters, nil
}

func (s *ChapterService) Get(ctx context.Context, id int64, includeScenes bool) (*model.Chapter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var c model.Chapter
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, title, position, status, words, characters,
		       reason_html, reason_status, reason_words, reason_characters, reason_updated_at,
		       notes_html, notes_words, notes_characters, notes_updated_at, updated_at
		FROM chapters WHERE id = ?
	`, id).Scan(
		&c.ID, &c.Title, &c.Position, &c.Status, &c.Words, &c.Characters,
		&c.ReasonHTML, &c.ReasonStatus, &c.ReasonWords, &c.ReasonCharacters, &c.ReasonUpdatedAt,
		&c.NotesHTML, &c.NotesWords, &c.NotesCharacters, &c.NotesUpdatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if includeScenes {
		scenes, err := NewSceneService(s.mgr).ListByChapter(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		c.Scenes = scenes
	}
	return &c, nil
}

func (s *ChapterService) Create(ctx context.Context, title string) (*model.Chapter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("chapter title is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM chapters`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO chapters (title, position, status, words, characters, reason_status, updated_at)
		VALUES (?, ?, 'todo', 0, 0, 'todo', ?)
	`, title, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, false)
}

func (s *ChapterService) Rename(ctx context.Context, id int64, title string) (*model.Chapter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("chapter title is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE chapters SET title = ?, updated_at = ? WHERE id = ?`, title, now, id); err != nil {
		return nil, err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, false)
}

func (s *ChapterService) SaveReason(ctx context.Context, id int64, rawHTML, status string) (*model.Chapter, error) {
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

	var title string
	if err := tx.QueryRowContext(ctx, `SELECT title FROM chapters WHERE id = ?`, id).Scan(&title); err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE chapters
		SET reason_html = ?, reason_status = ?, reason_words = ?, reason_characters = ?, reason_updated_at = ?, updated_at = ?
		WHERE id = ?
	`, clean, status, counts.Words, counts.Characters, now, now, id)
	if err != nil {
		return nil, err
	}
	if err := recomputeChapterRollupTx(ctx, tx, id); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "chapter", id, "reason", title, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, false)
}

func (s *ChapterService) SaveNotes(ctx context.Context, id int64, rawHTML string) (*model.Chapter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	clean := textutil.SanitizeHTML(rawHTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var title string
	if err := tx.QueryRowContext(ctx, `SELECT title FROM chapters WHERE id = ?`, id).Scan(&title); err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE chapters
		SET notes_html = ?, notes_words = ?, notes_characters = ?, notes_updated_at = ?, updated_at = ?
		WHERE id = ?
	`, clean, counts.Words, counts.Characters, now, now, id)
	if err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "chapter", id, "notes", title, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, false)
}

func (s *ChapterService) Delete(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Clean up FTS entries for child scenes before CASCADE delete
	rows, err := tx.QueryContext(ctx, `SELECT id FROM scenes WHERE chapter_id = ?`, id)
	if err == nil {
		var sceneIDs []int64
		for rows.Next() {
			var sid int64
			if rows.Scan(&sid) == nil {
				sceneIDs = append(sceneIDs, sid)
			}
		}
		rows.Close()
		for _, sid := range sceneIDs {
			_ = db.DeleteSearchIndex(ctx, tx, "scene", sid)
		}
	}
	_ = db.DeleteSearchIndex(ctx, tx, "chapter", id)

	if _, err := tx.ExecContext(ctx, `DELETE FROM chapters WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "chapters", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func (s *ChapterService) Reorder(ctx context.Context, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE chapters SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

// recomputeChapterRollupTx recalculates chapter words, characters, and status from reason + child scenes.
func recomputeChapterRollupTx(ctx context.Context, tx *sql.Tx, chapterID int64) error {
	var reasonStatus string
	if err := tx.QueryRowContext(ctx, `SELECT reason_status FROM chapters WHERE id = ?`, chapterID).Scan(&reasonStatus); err != nil {
		return err
	}
	statuses := []string{reasonStatus}

	rows, err := tx.QueryContext(ctx, `SELECT status, words, characters FROM scenes WHERE chapter_id = ?`, chapterID)
	if err != nil {
		return err
	}
	totalWords := 0
	totalChars := 0
	for rows.Next() {
		var st string
		var w, ch int
		if err := rows.Scan(&st, &w, &ch); err != nil {
			rows.Close()
			return err
		}
		statuses = append(statuses, st)
		totalWords += w
		totalChars += ch
	}
	rows.Close()

	chapterStatus := model.ComputeRollupStatus(statuses)
	_, err = tx.ExecContext(ctx, `
		UPDATE chapters SET status = ?, words = ?, characters = ? WHERE id = ?
	`, chapterStatus, totalWords, totalChars, chapterID)
	return err
}

func resequencePositionsTx(ctx context.Context, tx *sql.Tx, table, whereClause string) error {
	q := fmt.Sprintf(`SELECT id FROM %s %s ORDER BY position ASC, id ASC`, table, whereClause)
	rows, err := tx.QueryContext(ctx, q)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()

	upd := fmt.Sprintf(`UPDATE %s SET position = ? WHERE id = ?`, table)
	for i, id := range ids {
		if _, err := tx.ExecContext(ctx, upd, i+1, id); err != nil {
			return err
		}
	}
	return nil
}
