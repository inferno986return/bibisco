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

type SceneService struct {
	mgr *Manager
}

func NewSceneService(mgr *Manager) *SceneService {
	return &SceneService{mgr: mgr}
}

func (s *SceneService) ListByChapter(ctx context.Context, chapterID int64) ([]model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, chapter_id, title, position, active_revision_no, status, words, characters, updated_at
		FROM scenes WHERE chapter_id = ?
		ORDER BY position ASC, id ASC
	`, chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Scene
	for rows.Next() {
		var sc model.Scene
		if err := rows.Scan(&sc.ID, &sc.ChapterID, &sc.Title, &sc.Position, &sc.ActiveRevisionNo, &sc.Status, &sc.Words, &sc.Characters, &sc.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

func (s *SceneService) Get(ctx context.Context, sceneID int64) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var sc model.Scene
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, chapter_id, title, position, active_revision_no, status, words, characters, updated_at
		FROM scenes WHERE id = ?
	`, sceneID).Scan(&sc.ID, &sc.ChapterID, &sc.Title, &sc.Position, &sc.ActiveRevisionNo, &sc.Status, &sc.Words, &sc.Characters, &sc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	revs, err := s.listRevisions(ctx, ps.DB(), sceneID)
	if err != nil {
		return nil, err
	}
	sc.Revisions = revs
	for i := range sc.Revisions {
		if sc.Revisions[i].RevisionNo == sc.ActiveRevisionNo {
			revCopy := sc.Revisions[i]
			sc.ActiveRevision = &revCopy
			break
		}
	}
	if sc.ActiveRevision == nil && len(sc.Revisions) > 0 {
		revCopy := sc.Revisions[len(sc.Revisions)-1]
		sc.ActiveRevision = &revCopy
	}
	return &sc, nil
}

func (s *SceneService) listRevisions(ctx context.Context, q *sql.DB, sceneID int64) ([]model.SceneRevision, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT id, scene_id, revision_no, html, words, characters,
		       location_id, pov_type, pov_character_kind, pov_character_id,
		       scene_time, time_gregorian, created_at, updated_at
		FROM scene_revisions
		WHERE scene_id = ?
		ORDER BY revision_no ASC
	`, sceneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var revs []model.SceneRevision
	for rows.Next() {
		var r model.SceneRevision
		var locID, povCharID sql.NullInt64
		var timeGreg int
		if err := rows.Scan(
			&r.ID, &r.SceneID, &r.RevisionNo, &r.HTML, &r.Words, &r.Characters,
			&locID, &r.POVType, &r.POVCharacterKind, &povCharID,
			&r.SceneTime, &timeGreg, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		r.LocationID = scanNullInt64(locID)
		r.POVCharacterID = scanNullInt64(povCharID)
		r.TimeGregorian = timeGreg == 1
		revs = append(revs, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Hydrate tags for each revision
	for i := range revs {
		rev := &revs[i]
		if rev.LocationID != nil {
			_ = q.QueryRowContext(ctx, `SELECT location FROM locations WHERE id = ?`, *rev.LocationID).Scan(&rev.LocationName)
		}
		if rev.POVCharacterID != nil && rev.POVCharacterKind != "" {
			tbl := "main_characters"
			if rev.POVCharacterKind == "secondary" {
				tbl = "secondary_characters"
			}
			_ = q.QueryRowContext(ctx, fmt.Sprintf(`SELECT name FROM %s WHERE id = ?`, tbl), *rev.POVCharacterID).Scan(&rev.POVCharacterName)
		}

		crows, err := q.QueryContext(ctx, `SELECT character_kind, character_id FROM scene_revision_characters WHERE revision_id = ?`, rev.ID)
		if err == nil {
			for crows.Next() {
				var ref model.CharacterRef
				if crows.Scan(&ref.Kind, &ref.ID) == nil {
					rev.CharacterRefs = append(rev.CharacterRefs, ref)
				}
			}
			crows.Close()
		}

		srows, err := q.QueryContext(ctx, `SELECT strand_id FROM scene_revision_strands WHERE revision_id = ?`, rev.ID)
		if err == nil {
			for srows.Next() {
				var sid int64
				if srows.Scan(&sid) == nil {
					rev.StrandIDs = append(rev.StrandIDs, sid)
				}
			}
			srows.Close()
		}
	}
	return revs, nil
}

func (s *SceneService) Create(ctx context.Context, chapterID int64, title string) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("scene title is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM scenes WHERE chapter_id = ?`, chapterID).Scan(&maxPos)

	res, err := tx.ExecContext(ctx, `
		INSERT INTO scenes (chapter_id, title, position, active_revision_no, status, words, characters, updated_at)
		VALUES (?, ?, ?, 1, 'todo', 0, 0, ?)
	`, chapterID, title, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	sceneID, _ := res.LastInsertId()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO scene_revisions (scene_id, revision_no, html, words, characters, time_gregorian, created_at, updated_at)
		VALUES (?, 1, '', 0, 0, 1, ?, ?)
	`, sceneID, now, now)
	if err != nil {
		return nil, err
	}

	if err := recomputeChapterRollupTx(ctx, tx, chapterID); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "scene", sceneID, "text", title, "")
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

func (s *SceneService) Rename(ctx context.Context, sceneID int64, title string) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("scene title is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE scenes SET title = ?, updated_at = ? WHERE id = ?`, title, now, sceneID); err != nil {
		return nil, err
	}
	var activeHTML string
	_ = tx.QueryRowContext(ctx, `
		SELECT sr.html FROM scene_revisions sr
		JOIN scenes s ON s.id = sr.scene_id AND s.active_revision_no = sr.revision_no
		WHERE s.id = ?
	`, sceneID).Scan(&activeHTML)
	_ = db.UpsertSearchIndex(ctx, tx, "scene", sceneID, "text", title, activeHTML)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

// SaveActiveContent sanitizes HTML, recomputes counts, updates active revision + scene + chapter rollup + FTS5.
func (s *SceneService) SaveActiveContent(ctx context.Context, sceneID int64, rawHTML, status string) (*model.Scene, error) {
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

	var chapterID int64
	var activeRev int
	var title string
	if err := tx.QueryRowContext(ctx, `SELECT chapter_id, active_revision_no, title FROM scenes WHERE id = ?`, sceneID).
		Scan(&chapterID, &activeRev, &title); err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE scene_revisions
		SET html = ?, words = ?, characters = ?, updated_at = ?
		WHERE scene_id = ? AND revision_no = ?
	`, clean, counts.Words, counts.Characters, now, sceneID, activeRev)
	if err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE scenes
		SET status = ?, words = ?, characters = ?, updated_at = ?
		WHERE id = ?
	`, status, counts.Words, counts.Characters, now, sceneID)
	if err != nil {
		return nil, err
	}

	if err := recomputeChapterRollupTx(ctx, tx, chapterID); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "scene", sceneID, "text", title, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

// CreateRevision clones the active revision (HTML + tags) into a new revision and makes it active.
func (s *SceneService) CreateRevision(ctx context.Context, sceneID int64) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var curRevNo int
	if err := tx.QueryRowContext(ctx, `SELECT active_revision_no FROM scenes WHERE id = ?`, sceneID).Scan(&curRevNo); err != nil {
		return nil, err
	}
	var maxRevNo int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(revision_no), 0) FROM scene_revisions WHERE scene_id = ?`, sceneID).Scan(&maxRevNo)
	newRevNo := maxRevNo + 1

	var curID int64
	var htmlStr, povType, povKind, sceneTime string
	var words, chars, timeGreg int
	var locID, povCharID sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		SELECT id, html, words, characters, location_id, pov_type, pov_character_kind, pov_character_id, scene_time, time_gregorian
		FROM scene_revisions WHERE scene_id = ? AND revision_no = ?
	`, sceneID, curRevNo).Scan(&curID, &htmlStr, &words, &chars, &locID, &povType, &povKind, &povCharID, &sceneTime, &timeGreg)
	if err != nil {
		return nil, err
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO scene_revisions (
			scene_id, revision_no, html, words, characters,
			location_id, pov_type, pov_character_kind, pov_character_id,
			scene_time, time_gregorian, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, sceneID, newRevNo, htmlStr, words, chars, locID, povType, povKind, povCharID, sceneTime, timeGreg, now, now)
	if err != nil {
		return nil, err
	}
	newRevID, _ := res.LastInsertId()

	_, _ = tx.ExecContext(ctx, `
		INSERT INTO scene_revision_characters (revision_id, character_kind, character_id)
		SELECT ?, character_kind, character_id FROM scene_revision_characters WHERE revision_id = ?
	`, newRevID, curID)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO scene_revision_strands (revision_id, strand_id)
		SELECT ?, strand_id FROM scene_revision_strands WHERE revision_id = ?
	`, newRevID, curID)

	_, err = tx.ExecContext(ctx, `UPDATE scenes SET active_revision_no = ?, updated_at = ? WHERE id = ?`, newRevNo, now, sceneID)
	if err != nil {
		return nil, err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

// SwitchRevision switches the active revision of a scene and synchronizes scene/chapter totals and FTS5.
func (s *SceneService) SwitchRevision(ctx context.Context, sceneID int64, revisionNo int) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var chapterID int64
	var title string
	if err := tx.QueryRowContext(ctx, `SELECT chapter_id, title FROM scenes WHERE id = ?`, sceneID).Scan(&chapterID, &title); err != nil {
		return nil, err
	}

	var htmlStr string
	var words, chars int
	if err := tx.QueryRowContext(ctx, `SELECT html, words, characters FROM scene_revisions WHERE scene_id = ? AND revision_no = ?`, sceneID, revisionNo).
		Scan(&htmlStr, &words, &chars); err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE scenes SET active_revision_no = ?, words = ?, characters = ?, updated_at = ? WHERE id = ?
	`, revisionNo, words, chars, now, sceneID)
	if err != nil {
		return nil, err
	}
	if err := recomputeChapterRollupTx(ctx, tx, chapterID); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "scene", sceneID, "text", title, htmlStr)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

// DeleteActiveRevision deletes the current revision (requires at least 2 revisions) and activates the latest remaining one.
func (s *SceneService) DeleteActiveRevision(ctx context.Context, sceneID int64) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var revCount int
	_ = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scene_revisions WHERE scene_id = ?`, sceneID).Scan(&revCount)
	if revCount <= 1 {
		return nil, errors.New("cannot delete the only revision of a scene")
	}

	var chapterID int64
	var curRevNo int
	var title string
	if err := tx.QueryRowContext(ctx, `SELECT chapter_id, active_revision_no, title FROM scenes WHERE id = ?`, sceneID).
		Scan(&chapterID, &curRevNo, &title); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM scene_revisions WHERE scene_id = ? AND revision_no = ?`, sceneID, curRevNo); err != nil {
		return nil, err
	}

	var nextRevNo, words, chars int
	var htmlStr string
	if err := tx.QueryRowContext(ctx, `
		SELECT revision_no, html, words, characters
		FROM scene_revisions WHERE scene_id = ? ORDER BY revision_no DESC LIMIT 1
	`, sceneID).Scan(&nextRevNo, &htmlStr, &words, &chars); err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err = tx.ExecContext(ctx, `
		UPDATE scenes SET active_revision_no = ?, words = ?, characters = ?, updated_at = ? WHERE id = ?
	`, nextRevNo, words, chars, now, sceneID)
	if err != nil {
		return nil, err
	}
	if err := recomputeChapterRollupTx(ctx, tx, chapterID); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "scene", sceneID, "text", title, htmlStr)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

// SceneTagsInput carries scene metadata updates for the active revision.
type SceneTagsInput struct {
	LocationID       *int64
	POVType          string
	POVCharacterKind string
	POVCharacterID   *int64
	SceneTime        string
	TimeGregorian    bool
	CharacterRefs    []model.CharacterRef
	StrandIDs        []int64
}

func (s *SceneService) UpdateActiveTags(ctx context.Context, sceneID int64, in SceneTagsInput) (*model.Scene, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var revID int64
	err = tx.QueryRowContext(ctx, `
		SELECT sr.id FROM scene_revisions sr
		JOIN scenes s ON s.id = sr.scene_id AND s.active_revision_no = sr.revision_no
		WHERE s.id = ?
	`, sceneID).Scan(&revID)
	if err != nil {
		return nil, err
	}

	if !model.POVRequiresCharacter(in.POVType) {
		in.POVCharacterKind = ""
		in.POVCharacterID = nil
	}
	timeGreg := 0
	if in.TimeGregorian {
		timeGreg = 1
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE scene_revisions
		SET location_id = ?, pov_type = ?, pov_character_kind = ?, pov_character_id = ?,
		    scene_time = ?, time_gregorian = ?, updated_at = ?
		WHERE id = ?
	`, in.LocationID, in.POVType, in.POVCharacterKind, in.POVCharacterID,
		strings.TrimSpace(in.SceneTime), timeGreg, now, revID)
	if err != nil {
		return nil, err
	}

	_, _ = tx.ExecContext(ctx, `DELETE FROM scene_revision_characters WHERE revision_id = ?`, revID)
	for _, ref := range in.CharacterRefs {
		if ref.Kind != "main" && ref.Kind != "secondary" {
			continue
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO scene_revision_characters (revision_id, character_kind, character_id)
			VALUES (?, ?, ?)
		`, revID, ref.Kind, ref.ID)
	}

	_, _ = tx.ExecContext(ctx, `DELETE FROM scene_revision_strands WHERE revision_id = ?`, revID)
	for _, sid := range in.StrandIDs {
		_, _ = tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO scene_revision_strands (revision_id, strand_id)
			VALUES (?, ?)
		`, revID, sid)
	}

	if in.TimeGregorian && strings.TrimSpace(in.SceneTime) != "" {
		_, _ = tx.ExecContext(ctx, `UPDATE project_meta SET last_scenetime_tag = ? WHERE id = 1`, strings.TrimSpace(in.SceneTime))
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, sceneID)
}

func (s *SceneService) Delete(ctx context.Context, sceneID int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var chapterID int64
	if err := tx.QueryRowContext(ctx, `SELECT chapter_id FROM scenes WHERE id = ?`, sceneID).Scan(&chapterID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM scenes WHERE id = ?`, sceneID); err != nil {
		return err
	}
	_ = db.DeleteSearchIndex(ctx, tx, "scene", sceneID)
	if err := resequencePositionsTx(ctx, tx, "scenes", fmt.Sprintf("WHERE chapter_id = %d", chapterID)); err != nil {
		return err
	}
	if err := recomputeChapterRollupTx(ctx, tx, chapterID); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func (s *SceneService) Reorder(ctx context.Context, chapterID int64, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE scenes SET position = ? WHERE id = ? AND chapter_id = ?`, i+1, id, chapterID); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}
