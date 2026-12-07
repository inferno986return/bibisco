package bibisco2

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"bibisgo/internal/config"
	"bibisgo/internal/db"
	"bibisgo/internal/model"
	"bibisgo/internal/platform"
	"bibisgo/internal/service"
	"bibisgo/internal/textutil"
)

// ImportReport summarizes the imported entities and any skipped SE-only items.
type ImportReport struct {
	ProjectID           string   `json:"projectId"`
	ProjectName         string   `json:"projectName"`
	ChaptersImported    int      `json:"chaptersImported"`
	ScenesImported      int      `json:"scenesImported"`
	MainCharsImported   int      `json:"mainCharsImported"`
	SecCharsImported    int      `json:"secCharsImported"`
	LocationsImported   int      `json:"locationsImported"`
	StrandsImported     int      `json:"strandsImported"`
	ImagesImported      int      `json:"imagesImported"`
	SkippedSECollections []string `json:"skippedSeCollections,omitempty"`
}

// LokiJS JSON structures matching original bibisco v2.x - v4.x project databases.
type lokiDB struct {
	Collections []lokiCollection `json:"collections"`
}

type lokiCollection struct {
	Name string            `json:"name"`
	Data []json.RawMessage `json:"data"`
}

type lokiProject struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Author            string   `json:"author"`
	Language          string   `json:"language"`
	BibiscoVersion    string   `json:"bibiscoVersion"`
	LastSceneTimeTag  string   `json:"lastScenetimeTag"`
	WordCountMode     string   `json:"wordCountMode"`
	ProjectDictionary []string `json:"projectdictionary"`
}

type lokiArch struct {
	Type   string `json:"type"`
	Text   string `json:"text"`
	Status string `json:"status"`
}

type lokiStrand struct {
	Loki        int64  `json:"$loki"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	Status      string `json:"status"`
}

type lokiChapterInfo struct {
	Text   string `json:"text"`
	Status string `json:"status"`
}

type lokiChapter struct {
	Loki     int64           `json:"$loki"`
	Title    string          `json:"title"`
	Position int             `json:"position"`
	Status   string          `json:"status"`
	Reason   lokiChapterInfo `json:"reason"`
	Notes    lokiChapterInfo `json:"notes"`
}

type lokiSceneRevision struct {
	Text            string   `json:"text"`
	LocationID      *int64   `json:"locationid"`
	POVID           string   `json:"povid"`
	POVCharacterID  string   `json:"povcharacterid"`
	SceneCharacters []string `json:"scenecharacters"`
	SceneStrands    []int64  `json:"scenestrands"`
	Time            string   `json:"time"`
	TimeGregorian   *bool    `json:"timegregorian"`
}

type lokiScene struct {
	Loki      int64               `json:"$loki"`
	ChapterID int64               `json:"chapterid"`
	Title     string              `json:"title"`
	Position  int                 `json:"position"`
	Status    string              `json:"status"`
	Revision  int                 `json:"revision"` // 0-based in LokiJS
	Revisions []lokiSceneRevision `json:"revisions"`
}

type lokiImage struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
}

type lokiInterviewQuestion struct {
	Text string `json:"text"`
}

type lokiInterviewSection struct {
	FreeText        string                  `json:"freetext"`
	FreeTextEnabled bool                    `json:"freetextenabled"`
	Status          string                  `json:"status"`
	Questions       []lokiInterviewQuestion `json:"questions"`
}

type lokiNarrativeSection struct {
	Text   string `json:"text"`
	Status string `json:"status"`
}

type lokiMainChar struct {
	Loki         int64                `json:"$loki"`
	Name         string               `json:"name"`
	Position     int                  `json:"position"`
	Status       string               `json:"status"`
	ProfileImage string               `json:"profileimage"`
	Images       []lokiImage          `json:"images"`
	PersonalData lokiInterviewSection `json:"personaldata"`
	Physionomy   lokiInterviewSection `json:"physionomy"`
	Behaviors    lokiInterviewSection `json:"behaviors"`
	Sociology    lokiInterviewSection `json:"sociology"`
	Psychology   lokiInterviewSection `json:"psychology"`
	Ideas        lokiInterviewSection `json:"ideas"`
	LifeBefore   lokiNarrativeSection `json:"lifebeforestorybeginning"`
	Conflict     lokiNarrativeSection `json:"conflict"`
	Evolution    lokiNarrativeSection `json:"evolutionduringthestory"`
}

type lokiSecChar struct {
	Loki         int64       `json:"$loki"`
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	Position     int         `json:"position"`
	Status       string      `json:"status"`
	ProfileImage string      `json:"profileimage"`
	Images       []lokiImage `json:"images"`
}

type lokiLocation struct {
	Loki         int64       `json:"$loki"`
	Location     string      `json:"location"`
	Nation       string      `json:"nation"`
	State        string      `json:"state"`
	City         string      `json:"city"`
	Description  string      `json:"description"`
	Position     int         `json:"position"`
	Status       string      `json:"status"`
	ProfileImage string      `json:"profileimage"`
	Images       []lokiImage `json:"images"`
}

// ImportArchive imports a legacy .bibisco2 ZIP archive (or native .bibisgo SQLite backup ZIP)
// into a new Bibis-go SQLite project.
func ImportArchive(ctx context.Context, mgr *service.Manager, archivePath string) (*ImportReport, error) {
	archivePath = platform.NormalizeUserPath(archivePath)
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, fmt.Errorf("open archive %s: %w", archivePath, err)
	}
	defer zr.Close()

	// Check if this is a native .bibisgo SQLite backup first
	for _, f := range zr.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".db") && !f.FileInfo().IsDir() {
			return importNativeSQLiteArchive(ctx, mgr, &zr.Reader, f)
		}
	}

	// Otherwise locate the LokiJS <uuid>.json file
	var jsonFile *zip.File
	imageFiles := make(map[string]*zip.File)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		norm := filepath.ToSlash(f.Name)
		if strings.HasSuffix(strings.ToLower(norm), ".json") && !strings.Contains(norm, "/images/") {
			jsonFile = f
		} else if strings.Contains(norm, "/images/") {
			base := filepath.Base(norm)
			if base != "" && !strings.HasPrefix(base, ".") {
				imageFiles[base] = f
			}
		}
	}
	if jsonFile == nil {
		return nil, errors.New("archive does not contain a valid bibisco .json or .db project database")
	}

	rc, err := jsonFile.Open()
	if err != nil {
		return nil, err
	}
	rawJSON, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		return nil, err
	}

	var ldb lokiDB
	if err := json.Unmarshal(rawJSON, &ldb); err != nil {
		return nil, fmt.Errorf("parse bibisco JSON: %w", err)
	}

	cols := make(map[string][]json.RawMessage, len(ldb.Collections))
	var skippedSE []string
	seCollections := map[string]bool{
		"parts": true, "objects": true, "groups": true, "notes": true,
		"customquestions": true, "mindmaps": true, "relationsnodes": true, "relationsedges": true,
	}
	for _, c := range ldb.Collections {
		cols[c.Name] = c.Data
		if (seCollections[c.Name] || strings.HasPrefix(c.Name, "relationsnodes_") || strings.HasPrefix(c.Name, "relationsedges_")) && len(c.Data) > 0 {
			skippedSE = append(skippedSE, c.Name)
		}
	}

	if len(cols["project"]) == 0 {
		return nil, errors.New("bibisco archive missing 'project' metadata collection")
	}
	var lp lokiProject
	if err := json.Unmarshal(cols["project"][0], &lp); err != nil {
		return nil, fmt.Errorf("parse project metadata: %w", err)
	}
	if strings.TrimSpace(lp.Name) == "" {
		lp.Name = "Imported Bibisco Project"
	}
	if lp.WordCountMode == "" {
		if strings.HasPrefix(lp.BibiscoVersion, "2.") {
			lp.WordCountMode = textutil.WordCountMode2Word
		} else {
			lp.WordCountMode = textutil.WordCountMode1Word
		}
	}

	root, err := mgr.ProjectsRoot(ctx)
	if err != nil || root == "" {
		return nil, errors.New("projects directory is not configured")
	}

	// Mint a fresh UUID if a project with the original ID already exists, else preserve original UUID if valid
	projectID := lp.ID
	if _, err := uuid.Parse(projectID); err != nil {
		projectID = uuid.NewString()
	}
	if _, err := os.Stat(filepath.Join(root, projectID)); err == nil {
		projectID = uuid.NewString()
	}

	projectDir := filepath.Join(root, projectID)
	ps, err := db.OpenProjectStore(projectDir, projectID)
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = ps.Close()
			_ = os.RemoveAll(projectDir)
		}
	}()

	now := time.Now().UTC().Format(time.RFC3339)
	if err = ps.SeedNewProject(ctx, model.ProjectMeta{
		ProjectUUID:    projectID,
		Name:           lp.Name,
		Author:         lp.Author,
		Language:       defaultIfEmpty(lp.Language, "en-us"),
		BibisgoVersion: config.AppVersion,
		WordCountMode:  lp.WordCountMode,
		LastSceneTime:  lp.LastSceneTimeTag,
		CreatedAt:      now,
		UpdatedAt:      now,
	}); err != nil {
		return nil, err
	}

	report := &ImportReport{
		ProjectID:            projectID,
		ProjectName:          lp.Name,
		SkippedSECollections: skippedSE,
	}

	// Copy images from archive into project's images/ folder
	for fname, zf := range imageFiles {
		if copyZipFile(zf, filepath.Join(ps.ImagesDir(), fname)) == nil {
			report.ImagesImported++
		}
	}

	tx, err := ps.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Project dictionary
	for _, w := range lp.ProjectDictionary {
		w = strings.TrimSpace(w)
		if w != "" {
			_, _ = tx.ExecContext(ctx, `INSERT OR IGNORE INTO project_dictionary (word, created_at) VALUES (?, ?)`, w, now)
		}
	}

	// 1. Architecture (premise, fabula, setting)
	for _, raw := range cols["architecture"] {
		var a lokiArch
		if json.Unmarshal(raw, &a) != nil {
			continue
		}
		if a.Type != "premise" && a.Type != "fabula" && a.Type != "setting" {
			continue
		}
		clean := textutil.SanitizeHTML(a.Text)
		cnt := textutil.Count(clean, lp.WordCountMode)
		_, _ = tx.ExecContext(ctx, `
			UPDATE architecture SET html = ?, status = ?, words = ?, characters = ?, updated_at = ? WHERE type = ?
		`, clean, normalizeStatus(a.Status), cnt.Words, cnt.Characters, now, a.Type)
		_ = db.UpsertSearchIndex(ctx, tx, "architecture", 0, a.Type, a.Type, clean)
	}

	// 2. Strands
	strandMap := make(map[int64]int64)
	var strands []lokiStrand
	for _, raw := range cols["strands"] {
		var st lokiStrand
		if json.Unmarshal(raw, &st) == nil {
			strands = append(strands, st)
		}
	}
	sort.Slice(strands, func(i, j int) bool { return strands[i].Position < strands[j].Position })
	for idx, st := range strands {
		clean := textutil.SanitizeHTML(st.Description)
		cnt := textutil.Count(clean, lp.WordCountMode)
		res, err := tx.ExecContext(ctx, `
			INSERT INTO strands (name, description, position, status, words, characters, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, defaultIfEmpty(st.Name, "Strand"), clean, idx+1, normalizeStatus(st.Status), cnt.Words, cnt.Characters, now)
		if err != nil {
			return nil, err
		}
		newID, _ := res.LastInsertId()
		strandMap[st.Loki] = newID
		_ = db.UpsertSearchIndex(ctx, tx, "strand", newID, "description", st.Name, clean)
		report.StrandsImported++
	}

	// 3. Locations
	locMap := make(map[int64]int64)
	var locs []lokiLocation
	for _, raw := range cols["locations"] {
		var l lokiLocation
		if json.Unmarshal(raw, &l) == nil {
			locs = append(locs, l)
		}
	}
	sort.Slice(locs, func(i, j int) bool { return locs[i].Position < locs[j].Position })
	for idx, l := range locs {
		clean := textutil.SanitizeHTML(l.Description)
		cnt := textutil.Count(clean, lp.WordCountMode)
		res, err := tx.ExecContext(ctx, `
			INSERT INTO locations (location, nation, state, city, description, profile_image, position, status, words, characters, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, defaultIfEmpty(l.Location, "Location"), l.Nation, l.State, l.City, clean, l.ProfileImage, idx+1, normalizeStatus(l.Status), cnt.Words, cnt.Characters, now)
		if err != nil {
			return nil, err
		}
		newID, _ := res.LastInsertId()
		locMap[l.Loki] = newID
		for iIdx, img := range l.Images {
			if img.Filename != "" {
				_, _ = tx.ExecContext(ctx, `
					INSERT OR IGNORE INTO entity_images (entity_type, entity_id, name, filename, position, created_at)
					VALUES ('location', ?, ?, ?, ?, ?)
				`, newID, defaultIfEmpty(img.Name, "Image"), img.Filename, iIdx+1, now)
			}
		}
		_ = db.UpsertSearchIndex(ctx, tx, "location", newID, "description", l.Location, clean)
		report.LocationsImported++
	}

	// 4. Main Characters
	mainCharMap := make(map[int64]int64)
	var mainChars []lokiMainChar
	for _, raw := range cols["maincharacters"] {
		var mc lokiMainChar
		if json.Unmarshal(raw, &mc) == nil {
			mainChars = append(mainChars, mc)
		}
	}
	sort.Slice(mainChars, func(i, j int) bool { return mainChars[i].Position < mainChars[j].Position })
	for idx, mc := range mainChars {
		lbClean := textutil.SanitizeHTML(mc.LifeBefore.Text)
		lbCnt := textutil.Count(lbClean, lp.WordCountMode)
		cfClean := textutil.SanitizeHTML(mc.Conflict.Text)
		cfCnt := textutil.Count(cfClean, lp.WordCountMode)
		evClean := textutil.SanitizeHTML(mc.Evolution.Text)
		evCnt := textutil.Count(evClean, lp.WordCountMode)

		res, err := tx.ExecContext(ctx, `
			INSERT INTO main_characters (
				name, profile_image, position, status,
				life_before_html, life_before_status, life_before_words, life_before_chars,
				conflict_html, conflict_status, conflict_words, conflict_chars,
				evolution_html, evolution_status, evolution_words, evolution_chars,
				updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, defaultIfEmpty(mc.Name, "Character"), mc.ProfileImage, idx+1, normalizeStatus(mc.Status),
			lbClean, normalizeStatus(mc.LifeBefore.Status), lbCnt.Words, lbCnt.Characters,
			cfClean, normalizeStatus(mc.Conflict.Status), cfCnt.Words, cfCnt.Characters,
			evClean, normalizeStatus(mc.Evolution.Status), evCnt.Words, evCnt.Characters, now)
		if err != nil {
			return nil, err
		}
		newID, _ := res.LastInsertId()
		mainCharMap[mc.Loki] = newID

		secData := map[string]lokiInterviewSection{
			"personaldata": mc.PersonalData,
			"physionomy":   mc.Physionomy,
			"behaviors":    mc.Behaviors,
			"sociology":    mc.Sociology,
			"psychology":   mc.Psychology,
			"ideas":        mc.Ideas,
		}
		totalWords := lbCnt.Words + cfCnt.Words + evCnt.Words
		totalChars := lbCnt.Characters + cfCnt.Characters + evCnt.Characters
		statuses := []string{normalizeStatus(mc.LifeBefore.Status), normalizeStatus(mc.Conflict.Status), normalizeStatus(mc.Evolution.Status)}

		for _, spec := range model.MainCharacterInterviewSections {
			sd := secData[spec.Key]
			ftClean := textutil.SanitizeHTML(sd.FreeText)
			ftCnt := textutil.Count(ftClean, lp.WordCountMode)
			ftInt := 0
			if sd.FreeTextEnabled {
				ftInt = 1
			}
			secStatus := normalizeStatus(sd.Status)
			statuses = append(statuses, secStatus)
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO character_interview_sections (character_id, section_key, freetext_enabled, freetext_html, freetext_words, freetext_chars, status)
				VALUES (?, ?, ?, ?, ?, ?, ?)
			`, newID, spec.Key, ftInt, ftClean, ftCnt.Words, ftCnt.Characters, secStatus)

			ansWords, ansChars := 0, 0
			for qi := 0; qi < spec.QuestionCount; qi++ {
				ansHTML := ""
				if qi < len(sd.Questions) {
					ansHTML = textutil.SanitizeHTML(sd.Questions[qi].Text)
				}
				acnt := textutil.Count(ansHTML, lp.WordCountMode)
				ansWords += acnt.Words
				ansChars += acnt.Characters
				_, _ = tx.ExecContext(ctx, `
					INSERT INTO character_interview_answers (character_id, section_key, question_index, answer_html, words, characters)
					VALUES (?, ?, ?, ?, ?, ?)
				`, newID, spec.Key, qi, ansHTML, acnt.Words, acnt.Characters)
				if ansHTML != "" {
					_ = db.UpsertSearchIndex(ctx, tx, "main_character", newID, fmt.Sprintf("%s:%d", spec.Key, qi), mc.Name, ansHTML)
				}
			}
			if sd.FreeTextEnabled {
				totalWords += ftCnt.Words
				totalChars += ftCnt.Characters
				if ftClean != "" {
					_ = db.UpsertSearchIndex(ctx, tx, "main_character", newID, spec.Key+":freetext", mc.Name, ftClean)
				}
			} else {
				totalWords += ansWords
				totalChars += ansChars
			}
		}
		_, _ = tx.ExecContext(ctx, `UPDATE main_characters SET status = ?, words = ?, characters = ? WHERE id = ?`,
			model.ComputeRollupStatus(statuses), totalWords, totalChars, newID)

		if lbClean != "" {
			_ = db.UpsertSearchIndex(ctx, tx, "main_character", newID, "lifebeforestorybeginning", mc.Name, lbClean)
		}
		if cfClean != "" {
			_ = db.UpsertSearchIndex(ctx, tx, "main_character", newID, "conflict", mc.Name, cfClean)
		}
		if evClean != "" {
			_ = db.UpsertSearchIndex(ctx, tx, "main_character", newID, "evolutionduringthestory", mc.Name, evClean)
		}

		for iIdx, img := range mc.Images {
			if img.Filename != "" {
				_, _ = tx.ExecContext(ctx, `
					INSERT OR IGNORE INTO entity_images (entity_type, entity_id, name, filename, position, created_at)
					VALUES ('main_character', ?, ?, ?, ?, ?)
				`, newID, defaultIfEmpty(img.Name, "Image"), img.Filename, iIdx+1, now)
			}
		}
		report.MainCharsImported++
	}

	// 5. Secondary Characters
	secCharMap := make(map[int64]int64)
	var secChars []lokiSecChar
	for _, raw := range cols["secondarycharacters"] {
		var sc lokiSecChar
		if json.Unmarshal(raw, &sc) == nil {
			secChars = append(secChars, sc)
		}
	}
	sort.Slice(secChars, func(i, j int) bool { return secChars[i].Position < secChars[j].Position })
	for idx, sc := range secChars {
		clean := textutil.SanitizeHTML(sc.Description)
		cnt := textutil.Count(clean, lp.WordCountMode)
		res, err := tx.ExecContext(ctx, `
			INSERT INTO secondary_characters (name, description, profile_image, position, status, words, characters, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, defaultIfEmpty(sc.Name, "Character"), clean, sc.ProfileImage, idx+1, normalizeStatus(sc.Status), cnt.Words, cnt.Characters, now)
		if err != nil {
			return nil, err
		}
		newID, _ := res.LastInsertId()
		secCharMap[sc.Loki] = newID
		for iIdx, img := range sc.Images {
			if img.Filename != "" {
				_, _ = tx.ExecContext(ctx, `
					INSERT OR IGNORE INTO entity_images (entity_type, entity_id, name, filename, position, created_at)
					VALUES ('secondary_character', ?, ?, ?, ?, ?)
				`, newID, defaultIfEmpty(img.Name, "Image"), img.Filename, iIdx+1, now)
			}
		}
		_ = db.UpsertSearchIndex(ctx, tx, "secondary_character", newID, "description", sc.Name, clean)
		report.SecCharsImported++
	}

	// 6. Chapters (CE regular chapters with position > 0)
	chapterMap := make(map[int64]int64)
	var chapters []lokiChapter
	for _, raw := range cols["chapters"] {
		var ch lokiChapter
		if json.Unmarshal(raw, &ch) == nil {
			if ch.Position <= 0 {
				report.SkippedSECollections = append(report.SkippedSECollections, fmt.Sprintf("chapter(pos=%d:%s)", ch.Position, ch.Title))
				continue
			}
			chapters = append(chapters, ch)
		}
	}
	sort.Slice(chapters, func(i, j int) bool { return chapters[i].Position < chapters[j].Position })
	for idx, ch := range chapters {
		rClean := textutil.SanitizeHTML(ch.Reason.Text)
		rCnt := textutil.Count(rClean, lp.WordCountMode)
		nClean := textutil.SanitizeHTML(ch.Notes.Text)
		nCnt := textutil.Count(nClean, lp.WordCountMode)
		res, err := tx.ExecContext(ctx, `
			INSERT INTO chapters (
				title, position, status, words, characters,
				reason_html, reason_status, reason_words, reason_characters, reason_updated_at,
				notes_html, notes_words, notes_characters, notes_updated_at, updated_at
			) VALUES (?, ?, ?, 0, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, defaultIfEmpty(ch.Title, fmt.Sprintf("Chapter %d", idx+1)), idx+1, normalizeStatus(ch.Status),
			rClean, normalizeStatus(ch.Reason.Status), rCnt.Words, rCnt.Characters, now,
			nClean, nCnt.Words, nCnt.Characters, now, now)
		if err != nil {
			return nil, err
		}
		newID, _ := res.LastInsertId()
		chapterMap[ch.Loki] = newID
		_ = db.UpsertSearchIndex(ctx, tx, "chapter", newID, "reason", ch.Title, rClean)
		_ = db.UpsertSearchIndex(ctx, tx, "chapter", newID, "notes", ch.Title, nClean)
		report.ChaptersImported++
	}

	// 7. Scenes & Revisions
	var scenes []lokiScene
	for _, raw := range cols["scenes"] {
		var sc lokiScene
		if json.Unmarshal(raw, &sc) == nil {
			scenes = append(scenes, sc)
		}
	}
	sort.Slice(scenes, func(i, j int) bool {
		if scenes[i].ChapterID != scenes[j].ChapterID {
			return scenes[i].ChapterID < scenes[j].ChapterID
		}
		return scenes[i].Position < scenes[j].Position
	})
	chapterScenePos := make(map[int64]int)
	chapterTotals := make(map[int64]struct {
		words, chars int
		statuses     []string
	})

	for _, sc := range scenes {
		newChID, ok := chapterMap[sc.ChapterID]
		if !ok {
			continue
		}
		chapterScenePos[newChID]++
		pos := chapterScenePos[newChID]

		if len(sc.Revisions) == 0 {
			sc.Revisions = []lokiSceneRevision{{Text: ""}}
		}
		activeIdx := sc.Revision
		if activeIdx < 0 || activeIdx >= len(sc.Revisions) {
			activeIdx = len(sc.Revisions) - 1
		}
		activeRevNo := activeIdx + 1
		sceneStatus := normalizeStatus(sc.Status)

		res, err := tx.ExecContext(ctx, `
			INSERT INTO scenes (chapter_id, title, position, active_revision_no, status, words, characters, updated_at)
			VALUES (?, ?, ?, ?, ?, 0, 0, ?)
		`, newChID, defaultIfEmpty(sc.Title, fmt.Sprintf("Scene %d", pos)), pos, activeRevNo, sceneStatus, now)
		if err != nil {
			return nil, err
		}
		newSceneID, _ := res.LastInsertId()

		var activeWords, activeChars int
		var activeHTML string
		for rIdx, rev := range sc.Revisions {
			clean := textutil.SanitizeHTML(rev.Text)
			cnt := textutil.Count(clean, lp.WordCountMode)
			var mappedLoc *int64
			if rev.LocationID != nil {
				if nid, ok := locMap[*rev.LocationID]; ok {
					mappedLoc = &nid
				}
			}
			povKind, povCharID := mapPrefixedCharID(rev.POVCharacterID, mainCharMap, secCharMap)
			tg := 1
			if rev.TimeGregorian != nil && !*rev.TimeGregorian {
				tg = 0
			}
			rres, err := tx.ExecContext(ctx, `
				INSERT INTO scene_revisions (
					scene_id, revision_no, html, words, characters,
					location_id, pov_type, pov_character_kind, pov_character_id,
					scene_time, time_gregorian, created_at, updated_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`, newSceneID, rIdx+1, clean, cnt.Words, cnt.Characters,
				mappedLoc, rev.POVID, povKind, povCharID, rev.Time, tg, now, now)
			if err != nil {
				return nil, err
			}
			newRevID, _ := rres.LastInsertId()

			for _, cid := range rev.SceneCharacters {
				k, nid := mapPrefixedCharID(cid, mainCharMap, secCharMap)
				if k != "" && nid != nil {
					_, _ = tx.ExecContext(ctx, `
						INSERT OR IGNORE INTO scene_revision_characters (revision_id, character_kind, character_id)
						VALUES (?, ?, ?)
					`, newRevID, k, *nid)
				}
			}
			for _, oldSID := range rev.SceneStrands {
				if newSID, ok := strandMap[oldSID]; ok {
					_, _ = tx.ExecContext(ctx, `
						INSERT OR IGNORE INTO scene_revision_strands (revision_id, strand_id) VALUES (?, ?)
					`, newRevID, newSID)
				}
			}
			if rIdx == activeIdx {
				activeWords, activeChars, activeHTML = cnt.Words, cnt.Characters, clean
			}
		}

		_, _ = tx.ExecContext(ctx, `UPDATE scenes SET words = ?, characters = ? WHERE id = ?`, activeWords, activeChars, newSceneID)
		_ = db.UpsertSearchIndex(ctx, tx, "scene", newSceneID, "text", sc.Title, activeHTML)

		ct := chapterTotals[newChID]
		ct.words += activeWords
		ct.chars += activeChars
		ct.statuses = append(ct.statuses, sceneStatus)
		chapterTotals[newChID] = ct
		report.ScenesImported++
	}

	// Rollup chapters
	for _, newChID := range chapterMap {
		var reasonStatus string
		_ = tx.QueryRowContext(ctx, `SELECT reason_status FROM chapters WHERE id = ?`, newChID).Scan(&reasonStatus)
		ct := chapterTotals[newChID]
		statuses := append([]string{reasonStatus}, ct.statuses...)
		_, _ = tx.ExecContext(ctx, `UPDATE chapters SET status = ?, words = ?, characters = ? WHERE id = ?`,
			model.ComputeRollupStatus(statuses), ct.words, ct.chars, newChID)
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	_ = ps.Close()

	// Register and open newly imported project
	projSvc := service.NewProjectService(mgr)
	if err = mgr.Global().UpsertProject(ctx, db.ProjectEntry{
		ID:         projectID,
		Name:       lp.Name,
		Path:       projectID,
		LastOpened: now,
	}); err != nil {
		return nil, err
	}
	cleanup = false
	_, _ = projSvc.Open(ctx, projectID)
	return report, nil
}

func importNativeSQLiteArchive(ctx context.Context, mgr *service.Manager, zr *zip.Reader, dbZipEntry *zip.File) (*ImportReport, error) {
	root, err := mgr.ProjectsRoot(ctx)
	if err != nil || root == "" {
		return nil, errors.New("projects directory is not configured")
	}
	newID := uuid.NewString()
	projectDir := filepath.Join(root, newID)
	imagesDir := filepath.Join(projectDir, "images")
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		return nil, err
	}
	destDB := filepath.Join(projectDir, newID+".db")
	if err := copyZipFile(dbZipEntry, destDB); err != nil {
		_ = os.RemoveAll(projectDir)
		return nil, err
	}
	imgCount := 0
	for _, f := range zr.File {
		norm := filepath.ToSlash(f.Name)
		if !f.FileInfo().IsDir() && strings.Contains(norm, "/images/") {
			if copyZipFile(f, filepath.Join(imagesDir, filepath.Base(norm))) == nil {
				imgCount++
			}
		}
	}

	ps, err := db.OpenProjectStore(projectDir, newID)
	if err != nil {
		_ = os.RemoveAll(projectDir)
		return nil, err
	}
	_, _ = ps.DB().ExecContext(ctx, `UPDATE project_meta SET project_uuid = ? WHERE id = 1`, newID)
	meta, err := ps.GetMeta(ctx)
	if err != nil {
		_ = ps.Close()
		_ = os.RemoveAll(projectDir)
		return nil, err
	}
	rep := &ImportReport{
		ProjectID:      newID,
		ProjectName:    meta.Name,
		ImagesImported: imgCount,
	}
	_ = ps.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM chapters`).Scan(&rep.ChaptersImported)
	_ = ps.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM scenes`).Scan(&rep.ScenesImported)
	_ = ps.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM main_characters`).Scan(&rep.MainCharsImported)
	_ = ps.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM secondary_characters`).Scan(&rep.SecCharsImported)
	_ = ps.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM locations`).Scan(&rep.LocationsImported)
	_ = ps.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM strands`).Scan(&rep.StrandsImported)
	_ = ps.Close()

	_ = mgr.Global().UpsertProject(ctx, db.ProjectEntry{ID: newID, Name: meta.Name, Path: newID, LastOpened: time.Now().UTC().Format(time.RFC3339)})
	_, _ = service.NewProjectService(mgr).Open(ctx, newID)
	return rep, nil
}

func mapPrefixedCharID(prefixed string, mainMap, secMap map[int64]int64) (string, *int64) {
	if strings.HasPrefix(prefixed, "m_") {
		if oldID, err := strconv.ParseInt(strings.TrimPrefix(prefixed, "m_"), 10, 64); err == nil {
			if nid, ok := mainMap[oldID]; ok {
				return "main", &nid
			}
		}
	} else if strings.HasPrefix(prefixed, "s_") {
		if oldID, err := strconv.ParseInt(strings.TrimPrefix(prefixed, "s_"), 10, 64); err == nil {
			if nid, ok := secMap[oldID]; ok {
				return "secondary", &nid
			}
		}
	}
	return "", nil
}

func normalizeStatus(s string) string {
	switch s {
	case model.StatusDone, model.StatusToComplete, model.StatusTodo:
		return s
	default:
		return model.StatusTodo
	}
}

func defaultIfEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return strings.TrimSpace(s)
}

func copyZipFile(zf *zip.File, dest string) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, rc)
	return err
}
