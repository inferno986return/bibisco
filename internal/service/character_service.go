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

type CharacterService struct {
	mgr *Manager
}

func NewCharacterService(mgr *Manager) *CharacterService {
	return &CharacterService{mgr: mgr}
}

// --- Main Characters ---

func (s *CharacterService) ListMain(ctx context.Context) ([]model.MainCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, name, profile_image, position, status, words, characters, updated_at
		FROM main_characters
		ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.MainCharacter
	for rows.Next() {
		var c model.MainCharacter
		if err := rows.Scan(&c.ID, &c.Name, &c.ProfileImage, &c.Position, &c.Status, &c.Words, &c.Characters, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *CharacterService) GetMain(ctx context.Context, id int64) (*model.MainCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var c model.MainCharacter
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, name, profile_image, position, status, words, characters,
		       life_before_html, life_before_status, life_before_words, life_before_chars,
		       conflict_html, conflict_status, conflict_words, conflict_chars,
		       evolution_html, evolution_status, evolution_words, evolution_chars,
		       updated_at
		FROM main_characters WHERE id = ?
	`, id).Scan(
		&c.ID, &c.Name, &c.ProfileImage, &c.Position, &c.Status, &c.Words, &c.Characters,
		&c.LifeBeforeHTML, &c.LifeBeforeStatus, &c.LifeBeforeWords, &c.LifeBeforeChars,
		&c.ConflictHTML, &c.ConflictStatus, &c.ConflictWords, &c.ConflictChars,
		&c.EvolutionHTML, &c.EvolutionStatus, &c.EvolutionWords, &c.EvolutionChars,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Load 6 interview sections + answers in canonical order
	secMap := make(map[string]model.InterviewSection)
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT section_key, freetext_enabled, freetext_html, freetext_words, freetext_chars, status
		FROM character_interview_sections WHERE character_id = ?
	`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sec model.InterviewSection
		var ft int
		sec.CharacterID = id
		if err := rows.Scan(&sec.SectionKey, &ft, &sec.FreeTextHTML, &sec.FreeTextWords, &sec.FreeTextChars, &sec.Status); err != nil {
			rows.Close()
			return nil, err
		}
		sec.FreeTextEnabled = ft == 1
		secMap[sec.SectionKey] = sec
	}
	rows.Close()

	arows, err := ps.DB().QueryContext(ctx, `
		SELECT section_key, question_index, answer_html, words, characters
		FROM character_interview_answers
		WHERE character_id = ?
		ORDER BY section_key ASC, question_index ASC
	`, id)
	if err != nil {
		return nil, err
	}
	ansMap := make(map[string][]model.InterviewAnswer)
	for arows.Next() {
		var a model.InterviewAnswer
		a.CharacterID = id
		if err := arows.Scan(&a.SectionKey, &a.QuestionIndex, &a.AnswerHTML, &a.Words, &a.Characters); err != nil {
			arows.Close()
			return nil, err
		}
		ansMap[a.SectionKey] = append(ansMap[a.SectionKey], a)
	}
	arows.Close()

	for _, spec := range model.MainCharacterInterviewSections {
		sec, ok := secMap[spec.Key]
		if !ok {
			sec = model.InterviewSection{CharacterID: id, SectionKey: spec.Key, Status: model.StatusTodo}
		}
		existing := make(map[int]model.InterviewAnswer, len(ansMap[spec.Key]))
		for _, a := range ansMap[spec.Key] {
			existing[a.QuestionIndex] = a
		}
		answers := make([]model.InterviewAnswer, spec.QuestionCount)
		for qi := 0; qi < spec.QuestionCount; qi++ {
			if a, found := existing[qi]; found {
				answers[qi] = a
			} else {
				answers[qi] = model.InterviewAnswer{CharacterID: id, SectionKey: spec.Key, QuestionIndex: qi}
			}
		}
		sec.Answers = answers
		c.Sections = append(c.Sections, sec)
	}

	c.Ocean = model.OceanProfile{
		Openness:          50,
		Conscientiousness: 50,
		Extraversion:      50,
		Agreeableness:     50,
		Neuroticism:       50,
	}
	var ocean model.OceanProfile
	oerr := ps.DB().QueryRowContext(ctx, `
		SELECT openness, conscientiousness, extraversion, agreeableness, neuroticism,
		       openness_note, conscientiousness_note, extraversion_note, agreeableness_note, neuroticism_note,
		       updated_at
		FROM character_ocean_profiles WHERE character_id = ?
	`, id).Scan(
		&ocean.Openness, &ocean.Conscientiousness, &ocean.Extraversion, &ocean.Agreeableness, &ocean.Neuroticism,
		&ocean.OpennessNote, &ocean.ConscientiousnessNote, &ocean.ExtraversionNote, &ocean.AgreeablenessNote, &ocean.NeuroticismNote,
		&ocean.UpdatedAt,
	)
	if oerr == nil {
		ocean.Configured = true
		c.Ocean = ocean
	}

	c.Images, _ = NewImageService(s.mgr).ListImages(ctx, "main_character", id)
	return &c, nil
}

func (s *CharacterService) CreateMain(ctx context.Context, name string) (*model.MainCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("character name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM main_characters`).Scan(&maxPos)

	res, err := tx.ExecContext(ctx, `
		INSERT INTO main_characters (name, position, status, updated_at)
		VALUES (?, ?, 'todo', ?)
	`, name, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	charID, _ := res.LastInsertId()

	for _, spec := range model.MainCharacterInterviewSections {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO character_interview_sections (character_id, section_key, freetext_enabled, status)
			VALUES (?, ?, 0, 'todo')
		`, charID, spec.Key); err != nil {
			return nil, err
		}
		for qi := 0; qi < spec.QuestionCount; qi++ {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO character_interview_answers (character_id, section_key, question_index, answer_html, words, characters)
				VALUES (?, ?, ?, '', 0, 0)
			`, charID, spec.Key, qi); err != nil {
				return nil, err
			}
		}
	}

	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetMain(ctx, charID)
}

func (s *CharacterService) RenameMain(ctx context.Context, id int64, name string) (*model.MainCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("character name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE main_characters SET name = ?, updated_at = ? WHERE id = ?`, name, now, id); err != nil {
		return nil, err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetMain(ctx, id)
}

// SaveMainNarrativeSection updates one of: lifebeforestorybeginning, conflict, evolutionduringthestory.
func (s *CharacterService) SaveMainNarrativeSection(ctx context.Context, id int64, section, rawHTML, status string) (*model.MainCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	if status == "" {
		status = model.StatusTodo
	}
	var htmlCol, statusCol, wordsCol, charsCol string
	switch section {
	case "lifebeforestorybeginning":
		htmlCol, statusCol, wordsCol, charsCol = "life_before_html", "life_before_status", "life_before_words", "life_before_chars"
	case "conflict":
		htmlCol, statusCol, wordsCol, charsCol = "conflict_html", "conflict_status", "conflict_words", "conflict_chars"
	case "evolutionduringthestory":
		htmlCol, statusCol, wordsCol, charsCol = "evolution_html", "evolution_status", "evolution_words", "evolution_chars"
	default:
		return nil, fmt.Errorf("unknown narrative section %q", section)
	}

	clean := textutil.SanitizeHTML(rawHTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var charName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM main_characters WHERE id = ?`, id).Scan(&charName); err != nil {
		return nil, err
	}

	q := fmt.Sprintf(`UPDATE main_characters SET %s = ?, %s = ?, %s = ?, %s = ?, updated_at = ? WHERE id = ?`,
		htmlCol, statusCol, wordsCol, charsCol)
	if _, err := tx.ExecContext(ctx, q, clean, status, counts.Words, counts.Characters, now, id); err != nil {
		return nil, err
	}
	if err := recomputeMainCharacterRollupTx(ctx, tx, id); err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "main_character", id, section, charName, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetMain(ctx, id)
}

// SaveMainInterviewAnswer saves a single interview question's answer HTML and optional section status.
func (s *CharacterService) SaveMainInterviewAnswer(ctx context.Context, charID int64, sectionKey string, questionIndex int, rawHTML, sectionStatus string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	clean := textutil.SanitizeHTML(rawHTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var charName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM main_characters WHERE id = ?`, charID).Scan(&charName); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO character_interview_answers (character_id, section_key, question_index, answer_html, words, characters)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(character_id, section_key, question_index) DO UPDATE
		SET answer_html = excluded.answer_html, words = excluded.words, characters = excluded.characters
	`, charID, sectionKey, questionIndex, clean, counts.Words, counts.Characters)
	if err != nil {
		return err
	}
	if sectionStatus != "" {
		_, err = tx.ExecContext(ctx, `
			UPDATE character_interview_sections SET status = ? WHERE character_id = ? AND section_key = ?
		`, sectionStatus, charID, sectionKey)
		if err != nil {
			return err
		}
	}
	_, _ = tx.ExecContext(ctx, `UPDATE main_characters SET updated_at = ? WHERE id = ?`, now, charID)
	if err := recomputeMainCharacterRollupTx(ctx, tx, charID); err != nil {
		return err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "main_character", charID, fmt.Sprintf("%s:%d", sectionKey, questionIndex), charName, clean)
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

// SaveMainInterviewFreeText saves the free-text mode content, toggle, and status for an interview section.
func (s *CharacterService) SaveMainInterviewFreeText(ctx context.Context, charID int64, sectionKey string, freeTextEnabled bool, rawHTML, status string) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	if status == "" {
		status = model.StatusTodo
	}
	clean := textutil.SanitizeHTML(rawHTML)
	counts := textutil.Count(clean, s.mgr.ActiveWordCountMode())
	now := time.Now().UTC().Format(time.RFC3339)
	ft := 0
	if freeTextEnabled {
		ft = 1
	}

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var charName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM main_characters WHERE id = ?`, charID).Scan(&charName); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE character_interview_sections
		SET freetext_enabled = ?, freetext_html = ?, freetext_words = ?, freetext_chars = ?, status = ?
		WHERE character_id = ? AND section_key = ?
	`, ft, clean, counts.Words, counts.Characters, status, charID, sectionKey)
	if err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE main_characters SET updated_at = ? WHERE id = ?`, now, charID)
	if err := recomputeMainCharacterRollupTx(ctx, tx, charID); err != nil {
		return err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "main_character", charID, sectionKey+":freetext", charName, clean)
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func clampOceanScore(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// SaveMainOcean persists the Big Five (OCEAN) personality scores and optional trait notes for a main character.
func (s *CharacterService) SaveMainOcean(ctx context.Context, charID int64, p model.OceanProfile) (*model.MainCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	p.Openness = clampOceanScore(p.Openness)
	p.Conscientiousness = clampOceanScore(p.Conscientiousness)
	p.Extraversion = clampOceanScore(p.Extraversion)
	p.Agreeableness = clampOceanScore(p.Agreeableness)
	p.Neuroticism = clampOceanScore(p.Neuroticism)
	p.OpennessNote = strings.TrimSpace(p.OpennessNote)
	p.ConscientiousnessNote = strings.TrimSpace(p.ConscientiousnessNote)
	p.ExtraversionNote = strings.TrimSpace(p.ExtraversionNote)
	p.AgreeablenessNote = strings.TrimSpace(p.AgreeablenessNote)
	p.NeuroticismNote = strings.TrimSpace(p.NeuroticismNote)
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var charName string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM main_characters WHERE id = ?`, charID).Scan(&charName); err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO character_ocean_profiles (
			character_id, openness, conscientiousness, extraversion, agreeableness, neuroticism,
			openness_note, conscientiousness_note, extraversion_note, agreeableness_note, neuroticism_note,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(character_id) DO UPDATE SET
			openness = excluded.openness,
			conscientiousness = excluded.conscientiousness,
			extraversion = excluded.extraversion,
			agreeableness = excluded.agreeableness,
			neuroticism = excluded.neuroticism,
			openness_note = excluded.openness_note,
			conscientiousness_note = excluded.conscientiousness_note,
			extraversion_note = excluded.extraversion_note,
			agreeableness_note = excluded.agreeableness_note,
			neuroticism_note = excluded.neuroticism_note,
			updated_at = excluded.updated_at
	`, charID, p.Openness, p.Conscientiousness, p.Extraversion, p.Agreeableness, p.Neuroticism,
		p.OpennessNote, p.ConscientiousnessNote, p.ExtraversionNote, p.AgreeablenessNote, p.NeuroticismNote, now)
	if err != nil {
		return nil, err
	}

	_, _ = tx.ExecContext(ctx, `UPDATE main_characters SET updated_at = ? WHERE id = ?`, now, charID)
	notesCombined := strings.Join([]string{
		p.OpennessNote, p.ConscientiousnessNote, p.ExtraversionNote, p.AgreeablenessNote, p.NeuroticismNote,
	}, " ")
	if strings.TrimSpace(notesCombined) != "" {
		_ = db.UpsertSearchIndex(ctx, tx, "main_character", charID, "ocean", charName, notesCombined)
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetMain(ctx, charID)
}

func (s *CharacterService) ToggleMainInterviewMode(ctx context.Context, charID int64, sectionKey string, freeTextEnabled bool) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	ft := 0
	if freeTextEnabled {
		ft = 1
	}
	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		UPDATE character_interview_sections SET freetext_enabled = ? WHERE character_id = ? AND section_key = ?
	`, ft, charID, sectionKey)
	if err != nil {
		return err
	}
	if err := recomputeMainCharacterRollupTx(ctx, tx, charID); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func (s *CharacterService) DeleteMain(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	// Collect image filenames to delete from disk after commit
	imgs, _ := NewImageService(s.mgr).ListImages(ctx, "main_character", id)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `DELETE FROM scene_revision_characters WHERE character_kind = 'main' AND character_id = ?`, id)
	_, _ = tx.ExecContext(ctx, `UPDATE scene_revisions SET pov_character_kind = '', pov_character_id = NULL WHERE pov_character_kind = 'main' AND pov_character_id = ?`, id)
	_, _ = tx.ExecContext(ctx, `DELETE FROM entity_images WHERE entity_type = 'main_character' AND entity_id = ?`, id)
	_ = db.DeleteSearchIndex(ctx, tx, "main_character", id)

	if _, err := tx.ExecContext(ctx, `DELETE FROM main_characters WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "main_characters", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return err
	}

	imgSvc := NewImageService(s.mgr)
	for _, img := range imgs {
		_ = imgSvc.DeleteImage(ctx, "main_character", id, img.Filename)
	}
	return nil
}

func (s *CharacterService) ReorderMain(ctx context.Context, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE main_characters SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}

func recomputeMainCharacterRollupTx(ctx context.Context, tx *sql.Tx, charID int64) error {
	var lbSt, cfSt, evSt string
	var lbW, lbC, cfW, cfC, evW, evC int
	err := tx.QueryRowContext(ctx, `
		SELECT life_before_status, life_before_words, life_before_chars,
		       conflict_status, conflict_words, conflict_chars,
		       evolution_status, evolution_words, evolution_chars
		FROM main_characters WHERE id = ?
	`, charID).Scan(&lbSt, &lbW, &lbC, &cfSt, &cfW, &cfC, &evSt, &evW, &evC)
	if err != nil {
		return err
	}

	statuses := []string{lbSt, cfSt, evSt}
	totalWords := lbW + cfW + evW
	totalChars := lbC + cfC + evC

	rows, err := tx.QueryContext(ctx, `
		SELECT section_key, freetext_enabled, freetext_words, freetext_chars, status
		FROM character_interview_sections WHERE character_id = ?
	`, charID)
	if err != nil {
		return err
	}
	type secRow struct {
		key string
		ft  int
		ftW int
		ftC int
		st  string
	}
	var secs []secRow
	for rows.Next() {
		var r secRow
		if err := rows.Scan(&r.key, &r.ft, &r.ftW, &r.ftC, &r.st); err != nil {
			rows.Close()
			return err
		}
		secs = append(secs, r)
	}
	rows.Close()

	for _, sec := range secs {
		statuses = append(statuses, sec.st)
		if sec.ft == 1 {
			totalWords += sec.ftW
			totalChars += sec.ftC
		} else {
			var aw, ac int
			_ = tx.QueryRowContext(ctx, `
				SELECT COALESCE(SUM(words),0), COALESCE(SUM(characters),0)
				FROM character_interview_answers WHERE character_id = ? AND section_key = ?
			`, charID, sec.key).Scan(&aw, &ac)
			totalWords += aw
			totalChars += ac
		}
	}

	overall := model.ComputeRollupStatus(statuses)
	_, err = tx.ExecContext(ctx, `
		UPDATE main_characters SET status = ?, words = ?, characters = ? WHERE id = ?
	`, overall, totalWords, totalChars, charID)
	return err
}

// --- Secondary Characters ---

func (s *CharacterService) ListSecondary(ctx context.Context) ([]model.SecondaryCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	rows, err := ps.DB().QueryContext(ctx, `
		SELECT id, name, description, profile_image, position, status, words, characters, updated_at
		FROM secondary_characters ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.SecondaryCharacter
	for rows.Next() {
		var c model.SecondaryCharacter
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.ProfileImage, &c.Position, &c.Status, &c.Words, &c.Characters, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *CharacterService) GetSecondary(ctx context.Context, id int64) (*model.SecondaryCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	var c model.SecondaryCharacter
	err = ps.DB().QueryRowContext(ctx, `
		SELECT id, name, description, profile_image, position, status, words, characters, updated_at
		FROM secondary_characters WHERE id = ?
	`, id).Scan(&c.ID, &c.Name, &c.Description, &c.ProfileImage, &c.Position, &c.Status, &c.Words, &c.Characters, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	c.Images, _ = NewImageService(s.mgr).ListImages(ctx, "secondary_character", id)
	return &c, nil
}

func (s *CharacterService) CreateSecondary(ctx context.Context, name string) (*model.SecondaryCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("character name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM secondary_characters`).Scan(&maxPos)
	res, err := tx.ExecContext(ctx, `
		INSERT INTO secondary_characters (name, description, position, status, words, characters, updated_at)
		VALUES (?, '', ?, 'todo', 0, 0, ?)
	`, name, maxPos+1, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_ = db.UpsertSearchIndex(ctx, tx, "secondary_character", id, "description", name, "")
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetSecondary(ctx, id)
}

func (s *CharacterService) UpdateSecondary(ctx context.Context, id int64, name, rawHTML, status string) (*model.SecondaryCharacter, error) {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("character name is required")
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
		UPDATE secondary_characters
		SET name = ?, description = ?, status = ?, words = ?, characters = ?, updated_at = ?
		WHERE id = ?
	`, name, clean, status, counts.Words, counts.Characters, now, id)
	if err != nil {
		return nil, err
	}
	_ = db.UpsertSearchIndex(ctx, tx, "secondary_character", id, "description", name, clean)
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetSecondary(ctx, id)
}

func (s *CharacterService) DeleteSecondary(ctx context.Context, id int64) error {
	ps, err := s.mgr.ActiveProject()
	if err != nil {
		return err
	}
	imgs, _ := NewImageService(s.mgr).ListImages(ctx, "secondary_character", id)

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, _ = tx.ExecContext(ctx, `DELETE FROM scene_revision_characters WHERE character_kind = 'secondary' AND character_id = ?`, id)
	_, _ = tx.ExecContext(ctx, `UPDATE scene_revisions SET pov_character_kind = '', pov_character_id = NULL WHERE pov_character_kind = 'secondary' AND pov_character_id = ?`, id)
	_, _ = tx.ExecContext(ctx, `DELETE FROM entity_images WHERE entity_type = 'secondary_character' AND entity_id = ?`, id)
	_ = db.DeleteSearchIndex(ctx, tx, "secondary_character", id)

	if _, err := tx.ExecContext(ctx, `DELETE FROM secondary_characters WHERE id = ?`, id); err != nil {
		return err
	}
	if err := resequencePositionsTx(ctx, tx, "secondary_characters", ""); err != nil {
		return err
	}
	_ = ps.TouchUpdated(ctx, tx)
	if err := tx.Commit(); err != nil {
		return err
	}

	imgSvc := NewImageService(s.mgr)
	for _, img := range imgs {
		_ = imgSvc.DeleteImage(ctx, "secondary_character", id, img.Filename)
	}
	return nil
}

func (s *CharacterService) ReorderSecondary(ctx context.Context, orderedIDs []int64) error {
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
		if _, err := tx.ExecContext(ctx, `UPDATE secondary_characters SET position = ? WHERE id = ?`, i+1, id); err != nil {
			return err
		}
	}
	_ = ps.TouchUpdated(ctx, tx)
	return tx.Commit()
}
